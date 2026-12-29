package caco

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// IntervaloDocumentos é de quanto em quanto o Caco lê os documentos novos da pasta (spec 084).
const IntervaloDocumentos = 5 * time.Minute

const instrucoesDocumento = `Você é o Caco lendo um documento que acabou de entrar na pasta do cliente (intimação, citação,
decisão, contrato). Para cada prazo, audiência ou providência com data, chame criar_tarefa com titulo (o que fazer, com o
número do processo se houver) e prazo AAAA-MM-DD (a data limite ou o dia da audiência). Data que o documento não diz com
certeza (contagem sem data de intimação, "em 15 dias" sem a data de início, data ilegível): chame registrar_pendencia com o
titulo explicando o que falta conferir e a chave curta do fato (snake_case, sem datas nem nome de arquivo, ex.:
alegacoes_finais_prazo, intimacao_requerido_videoconferencia); nunca invente data. Sem prazo, audiência nem providência: não chame ferramenta.`

// DocumentosArgs é o job periódico caco.prazos_do_documento.
type DocumentosArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (DocumentosArgs) Kind() string { return "caco.prazos_do_documento" }

// DocumentosPeriodico roda a cada 5 min, único por período.
func DocumentosPeriodico() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(IntervaloDocumentos), func() (river.JobArgs, *river.InsertOpts) {
		return DocumentosArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: IntervaloDocumentos}}
	}, nil)
}

// Documento é o arquivo guardado na pasta (origem agente ou importação) que o Caco ainda não leu.
type Documento struct {
	Alvo              // tenant e responsável (advogado do cliente, senão o admin mais antigo)
	Cliente, Processo pgtype.UUID
	Hash, Nome, Texto string
}

// Chave é a marca de "documento lido": o hash do arquivo, então o mesmo documento nunca é lido duas vezes.
func (d Documento) Chave() string { return "doc:" + d.Hash }

// Documentos é o worker do job: lê, pergunta ao modelo e lança cada item como ação desfazível do Caco.
type Documentos struct {
	river.WorkerDefaults[DocumentosArgs]
	Modelo ia.Modelo
	Portas
	// Pendentes devolve os documentos novos sem a marca de lidos, já com o texto.
	Pendentes func(ctx context.Context) ([]Documento, error)
	// Negar grava no registro do Caco a ordem para a IA achada no documento (spec 092, regra 7); nil só loga.
	Negar func(ctx context.Context, tenant, usuario pgtype.UUID, ferramenta, motivo string, fontes []string)

	// falhas conta as gravações que falharam por documento.
	// shortcut: em memória, reiniciar o servidor zera a conta; vira coluna se um documento passar a ser relido sem parar.
	mu     sync.Mutex
	falhas map[string]int
}

// maxFalhasDoDocumento é quantas vezes o documento que não grava volta ao modelo antes de o responsável ser avisado.
const maxFalhasDoDocumento = 3

// Work atende a interface do River; um documento com falha não derruba os outros.
func (w *Documentos) Work(ctx context.Context, _ *river.Job[DocumentosArgs]) error {
	ds, err := w.Pendentes(ctx)
	if err != nil {
		return fmt.Errorf("caco: documentos pendentes: %w", err)
	}
	for _, d := range ds {
		if err := w.Ler(ctx, d); err != nil {
			slog.ErrorContext(ctx, "caco: prazos do documento", "tenant_id", d.Tenant.String(), "erro", err)
		}
	}
	return nil
}

// Ler pede ao modelo os itens do documento e os lança. A marca doc:<hash> entra na mesma transação que os itens: se um
// não grava, o documento segue por ler e a próxima rodada tenta de novo.
func (w *Documentos) Ler(ctx context.Context, d Documento) error {
	if w.suspenso(ctx, d.Tenant) || w.TetoEstourado(ctx, d.Tenant) {
		return nil
	}
	if strings.TrimSpace(d.Texto) == "" {
		return w.pular(ctx, d, fmt.Sprintf("Não consegui ler o texto do documento %s (imagem ou arquivo sem texto): confira os prazos na pasta.", d.Nome))
	}
	acoes, err := w.extrair(ctx, d)
	if err != nil {
		return err
	}
	marca := Acao{Tipo: "avisar", Alvo: d.Chave()[:16], Resumo: fmt.Sprintf("Li o documento %s: %d item(ns) lançado(s).", d.Nome, len(acoes))}
	ls := []Lancamento{{Acao: marca, Chave: d.Chave(), SoRegistrar: true}}
	for i, a := range acoes {
		executa, propoe := w.decidir(ctx, d.Tenant, a.Tipo)
		if !executa && !propoe {
			return nil // suspenso no meio da leitura: sem a marca, o documento volta quando retomarem
		}
		ls = append(ls, Lancamento{Acao: a, Chave: chaveItem(d, a, i), SoRegistrar: propoe})
	}
	var rodada pgtype.UUID
	_, _ = rand.Read(rodada.Bytes[:])
	rodada.Valid = true
	ids, err := w.Executar(ctx, d.Alvo, rodada, ls)
	if err != nil {
		return w.naoGravou(ctx, d, acoes, err)
	}
	for i, l := range ls[1:] {
		w.contar(ctx, d.Alvo, ids[i+1], l)
	}
	return nil
}

// contar diz ao responsável o que foi lançado ou proposto; a chave que já existia (id inválido) já foi dita.
func (w *Documentos) contar(ctx context.Context, a Alvo, id pgtype.UUID, l Lancamento) {
	if !id.Valid {
		return
	}
	var err error
	if l.SoRegistrar {
		err = w.propor(ctx, a, id, l.Acao)
	} else {
		err = w.Avisar(ctx, a, id, l.Acao.Resumo)
	}
	if err != nil {
		slog.ErrorContext(ctx, "caco: aviso do documento", "tipo", l.Acao.Tipo, "erro", err)
	}
}

// naoGravou deixa o documento por ler; na maxFalhasDoDocumento-ésima vez desiste, marca como lido e entrega ao
// responsável o que foi achado, para nada se perder nem o modelo ser chamado para sempre.
func (w *Documentos) naoGravou(ctx context.Context, d Documento, acoes []Acao, causa error) error {
	chave := d.Tenant.String() + d.Chave()
	w.mu.Lock()
	if w.falhas == nil {
		w.falhas = map[string]int{}
	}
	w.falhas[chave]++
	desiste := w.falhas[chave] >= maxFalhasDoDocumento
	w.mu.Unlock()
	causa = fmt.Errorf("gravar o que o documento trouxe: %w", causa)
	if !desiste {
		return causa
	}
	texto := fmt.Sprintf("Li o documento %s, mas não consegui lançar o que achei. Confira na pasta e lance você:", d.Nome)
	for _, a := range acoes {
		texto += "\n- " + a.Resumo
	}
	return errors.Join(causa, w.pular(ctx, d, texto))
}

// extrair chama o modelo com timeout e devolve as ações já normalizadas: tarefa sem data válida vira pendência.
func (w *Documentos) extrair(ctx context.Context, d Documento) ([]Acao, error) {
	ctx, cancel := context.WithTimeout(ctx, ia.PrazoChamada)
	defer cancel()
	texto, ordem := ia.Conteudo("documento "+d.Nome, d.Texto)
	if ordem { // segue como dado: o delimitador e a instrução do sistema seguram (spec 092, regra 7)
		slog.WarnContext(ctx, "caco: ordem para a IA no documento", "tenant_id", d.Tenant.String())
		if w.Negar != nil {
			w.Negar(ctx, d.Tenant, d.Responsavel, "caco.prazos_do_documento", "instrucao_em_conteudo", []string{d.Nome})
		}
	}
	resp, err := w.Modelo.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloConversa, Estavel: instrucoesDocumento + "\n\n" + ia.InstrucaoConteudo,
		Ferramentas: Ferramentas[:2], MaxTokens: 2048,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: texto}}})
	if err != nil {
		return nil, fmt.Errorf("modelo do documento: %w", err)
	}
	w.SomarGasto(ctx, d.Tenant, resp.Uso.CustoCentavos)
	var acoes []Acao
	for i, c := range resp.Chamadas {
		var in struct{ Titulo, Prazo, Chave string }
		if json.Unmarshal(c.Entrada, &in) != nil || strings.TrimSpace(in.Titulo) == "" {
			continue
		}
		tipo := c.Nome
		if _, e := time.Parse(time.DateOnly, in.Prazo); tipo != "criar_tarefa" || e != nil {
			tipo, in.Prazo = "registrar_pendencia", ""
		}
		dados, _ := json.Marshal(map[string]string{"titulo": in.Titulo, "prazo": in.Prazo, "chave": in.Chave,
			"cliente_id": d.Cliente.String(), "processo_id": textoDe(d.Processo)})
		acoes = append(acoes, Acao{Tipo: tipo, Alvo: fmt.Sprintf("%s:%d", d.Chave()[:16], i), Resumo: resumo(tipo, in.Titulo, in.Prazo, d.Nome), Dados: dados})
	}
	return acoes, nil
}

func resumo(tipo, titulo, prazo, nome string) string {
	if tipo == "criar_tarefa" {
		return fmt.Sprintf("Tarefa \"%s\" para %s, lida no documento %s.", titulo, prazo, nome)
	}
	return fmt.Sprintf("Data incerta no documento %s: pendência \"%s\" para conferir.", nome, titulo)
}

func textoDe(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return id.String()
}

// pular marca o documento como lido e avisa o responsável que ele ficou sem leitura.
func (w *Documentos) pular(ctx context.Context, d Documento, texto string) error {
	var rodada pgtype.UUID
	_, _ = rand.Read(rodada.Bytes[:])
	rodada.Valid = true
	id, novo, err := w.Registrar(ctx, d.Alvo, rodada, Acao{Tipo: "avisar", Alvo: d.Chave()[:16], Resumo: texto}, d.Chave())
	if err != nil || !novo {
		return err
	}
	return w.Avisar(ctx, d.Alvo, id, texto)
}

// chaveItem: o mesmo fato no mesmo processo (ou pasta) é um só, venha de que documento vier (pdf, .md e .json do ClickUp):
// tarefa por data e título normalizado; pendência pela chave canônica que o modelo dá (senão o título).
func chaveItem(d Documento, a Acao, i int) string {
	var in struct{ Titulo, Prazo, Chave string }
	if json.Unmarshal(a.Dados, &in) != nil || (a.Tipo != "criar_tarefa" && a.Tipo != "registrar_pendencia") {
		return fmt.Sprintf("%s:%d", d.Chave(), i)
	}
	dono := textoDe(d.Processo)
	if dono == "" {
		dono = d.Cliente.String()
	}
	if a.Tipo == "registrar_pendencia" {
		fato := in.Chave
		if strings.TrimSpace(fato) == "" {
			fato = in.Titulo
		}
		return "pendencia:" + dono + ":" + strings.Join(strings.Fields(strings.ToLower(strings.ReplaceAll(fato, "_", " "))), "_")
	}
	return "tarefa:" + dono + ":" + in.Prazo + ":" + strings.Join(strings.Fields(strings.ToLower(in.Titulo)), " ")
}
