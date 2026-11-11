package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Tetos do que o modelo devolve, para a ficha não receber texto sem fim.
const maxResumo, maxCompromissos, maxCompromisso, maxNome = 2000, 10, 200, 80

// formatoFechamento fica no fim do sistema estável: o formato da saída não depende do escritório.
const formatoFechamento = `
Responda só com um JSON, sem texto antes ou depois, neste formato:
{"resumo": "...", "compromissos": ["..."], "nomeDoContato": ""}
nomeDoContato fica vazio se o cliente não disse o próprio nome.`

const pedidoDeCorrecao = "A resposta não era um JSON válido no formato pedido. Responda só com o JSON."

// FechamentoArgs pede o fechamento de uma conversa depois do turno (spec 018, cenário 22).
type FechamentoArgs struct {
	TenantID   string `json:"tenant_id"`
	ConversaID string `json:"conversa_id"`
}

// Kind é o nome do job na fila.
func (FechamentoArgs) Kind() string { return "agente.fechamento" }

// InsertOpts limita as tentativas: cada uma chama o modelo e custa.
func (FechamentoArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 5} }

// Fechador é o worker do papel Operador: lê a conversa e grava resumo, compromissos e o nome do contato.
// Não tem ferramenta de envio: quem fala com o cliente é só o turno (cenário 21).
type Fechador struct {
	river.WorkerDefaults[FechamentoArgs]
	pool    *pgxpool.Pool
	modelo  ia.Modelo
	consumo consumo
}

// NewFechador recebe o pool e o modelo de fora porque o main é o dono do ciclo de vida deles; o teto padrão é o do
// turno (spec 023): o fechamento soma no mesmo gasto do mês.
func NewFechador(pool *pgxpool.Pool, modelo ia.Modelo, tetoPadraoDolares float64) *Fechador {
	return &Fechador{pool: pool, modelo: modelo, consumo: novoConsumo(pool, tetoPadraoDolares)}
}

// Timeout cobre duas chamadas ao modelo (a 2ª é a correção), cada uma com o teto de 120 s do pacote ia.
func (*Fechador) Timeout(*river.Job[FechamentoArgs]) time.Duration { return 5 * time.Minute }

// fechamento é o que o modelo devolve.
type fechamento struct {
	Resumo        string   `json:"resumo"`
	Compromissos  []string `json:"compromissos"`
	NomeDoContato string   `json:"nomeDoContato"`
}

// Work só roda com o Operador ligado; a chamada ao modelo fica fora da transação.
func (f *Fechador) Work(ctx context.Context, job *river.Job[FechamentoArgs]) error {
	var tenant, conv pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || conv.Scan(job.Args.ConversaID) != nil {
		return river.JobCancel(errors.New("ids do job inválidos"))
	}
	papel, pode, err := f.podeFechar(ctx, tenant)
	if err != nil || !pode {
		return err
	}
	c, err := conversa.ContextoDoAgente(ctx, f.pool, tenant, conv)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return river.JobCancel(err)
	}
	if err != nil {
		return f.falhou(ctx, tenant, conv, ultimaTentativa(job.JobRow), fmt.Errorf("contexto do fechamento: %w", err))
	}
	fe, uso, err := f.perguntar(ctx, pedidoDoFechamento(papel.Instrucoes, c))
	f.consumo.somar(ctx, tenant, uso.CustoCentavos)
	if err == nil {
		err = f.gravar(ctx, tenant, conv, c.ContatoID, fe)
	}
	if err != nil {
		return f.falhou(ctx, tenant, conv, ultimaTentativa(job.JobRow), err)
	}
	slog.InfoContext(ctx, "agente.fechamento.concluido", "tenant_id", job.Args.TenantID, "conversa_id", job.Args.ConversaID,
		"modelo", uso.Modelo, "tokens_entrada", uso.Entrada, "tokens_saida", uso.Saida, "custo_centavos", uso.CustoCentavos)
	return nil
}

// podeFechar: só com o Operador ligado e fora do teto do mês, quando o resumo espera (spec 023, cenário 8).
func (f *Fechador) podeFechar(ctx context.Context, tenant pgtype.UUID) (db.LerPapelParaTurnoRow, bool, error) {
	papel, err := db.New(f.pool).LerPapelParaTurno(ctx, db.LerPapelParaTurnoParams{TenantID: tenant, Papel: PapelOperador})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !papel.Ligado) {
		return papel, false, nil
	}
	if err != nil {
		return papel, false, fmt.Errorf("ler papel operador: %w", err)
	}
	if f.consumo.bloqueado(ctx, tenant) {
		slog.InfoContext(ctx, "agente: fechamento parado", "motivo", "limite_do_mes")
		return papel, false, nil
	}
	return papel, true, nil
}

// falhou cancela o que não adianta repetir e, aí ou na última tentativa, abre aviso crítico (spec 051); sem aviso, repete.
func (f *Fechador) falhou(ctx context.Context, tenant, conv pgtype.UUID, ultima bool, err error) error {
	definitiva := errors.Is(err, ia.ErrChaveRecusada) || errors.Is(err, ia.ErrRecusado) || errors.Is(err, errJSONInvalido)
	if !definitiva && !ultima {
		return err
	}
	if e := aviso.Abrir(ctx, f.pool, avisoDoFechamento(tenant, conv, err, definitiva)); e != nil {
		return errors.Join(err, fmt.Errorf("aviso do fechamento: %w", e))
	}
	if definitiva {
		return river.JobCancel(err)
	}
	return err
}

// avisoDoFechamento: chave recusada é do escritório inteiro (o mesmo aviso do Leitor); o resto é da conversa.
func avisoDoFechamento(tenant, conv pgtype.UUID, err error, definitiva bool) aviso.Novo {
	n := aviso.Novo{TenantID: tenant, Tipo: aviso.AgenteFalhou, Gravidade: aviso.Critico, RefTipo: "conversa", RefID: conv,
		Titulo: "Resumo da conversa não foi gerado", Corpo: "O agente não escreveu o resumo nem os compromissos. Confira a conversa."}
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		n.RefTipo, n.RefID, n.Titulo = "", pgtype.UUID{}, aviso.TituloChaveIARecusada
		n.Corpo = "O fechamento das conversas parou: resumo e compromissos ficam sem atualizar até a chave ser trocada."
	case !definitiva:
		n.Titulo, n.Corpo = "O fechamento da conversa não terminou", "As 5 tentativas falharam; o resumo não foi gravado."
	}
	return n
}

var errJSONInvalido = errors.New("fechamento: o modelo não devolveu o JSON pedido")

// perguntar chama o modelo e, se o JSON vier inválido, pede uma correção (uma vez só).
func (f *Fechador) perguntar(ctx context.Context, p ia.Pedido) (fechamento, ia.Uso, error) {
	var total ia.Uso
	for tentativa := range 2 {
		r, err := f.modelo.Conversar(ctx, p)
		// A chamada que falhou também gastou (spec 023, cenário 1).
		total = somar(total, r.Uso)
		if err != nil {
			return fechamento{}, total, fmt.Errorf("chamar modelo: %w", err)
		}
		if fe, ok := lerFechamento(r.Texto); ok {
			return fe, total, nil
		}
		slog.WarnContext(ctx, "agente.fechamento.json_invalido", "tentativa", tentativa+1)
		p.Mensagens = append(p.Mensagens, r.Mensagem(), ia.Mensagem{Papel: ia.PapelUsuario, Texto: pedidoDeCorrecao})
	}
	return fechamento{}, total, errJSONInvalido
}

func somar(a, b ia.Uso) ia.Uso {
	return ia.Uso{
		Modelo: b.Modelo, Entrada: a.Entrada + b.Entrada, Saida: a.Saida + b.Saida,
		CacheLida: a.CacheLida + b.CacheLida, CacheEscrita: a.CacheEscrita + b.CacheEscrita,
		CustoCentavos: a.CustoCentavos + b.CustoCentavos,
	}
}

// pedidoDoFechamento monta o pedido sem ferramentas: o resumo anterior entra e sai acumulado (cenário 23).
func pedidoDoFechamento(instrucoes string, c conversa.Contexto) ia.Pedido {
	var v strings.Builder
	fmt.Fprintf(&v, "Resumo anterior: %s\n", vazioOu(c.Resumo))
	fmt.Fprintf(&v, "Compromissos anteriores: %s\n", vazioOu(strings.Join(c.Compromissos, "; ")))
	fmt.Fprintf(&v, "Nome na ficha: %s\n", vazioOu(c.ContatoNome))
	var conversaTexto strings.Builder
	for _, m := range c.Mensagens {
		quem := "Escritório"
		if m.Direcao == "entrada" {
			quem = "Cliente"
		}
		fmt.Fprintf(&conversaTexto, "[%s] %s: %s\n", m.EnviadaEm.UTC().Format("02/01 15:04"), quem, m.Texto)
	}
	return ia.Pedido{
		Modelo:    ia.ModeloRapido,
		Estavel:   instrucoes + "\n" + formatoFechamento,
		Volatil:   v.String(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Conversa (as últimas mensagens):\n" + conversaTexto.String()}},
		MaxTokens: 1024,
	}
}

func vazioOu(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(vazio)"
	}
	return s
}

// lerFechamento aceita o JSON mesmo cercado de texto ou de bloco de código; resumo vazio é inválido.
func lerFechamento(texto string) (fechamento, bool) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return fechamento{}, false
	}
	var fe fechamento
	if json.Unmarshal([]byte(texto[ini:fim+1]), &fe) != nil {
		return fechamento{}, false
	}
	fe.Resumo = cortar(strings.TrimSpace(fe.Resumo), maxResumo)
	fe.NomeDoContato = cortar(strings.TrimSpace(fe.NomeDoContato), maxNome)
	compromissos := make([]string, 0, len(fe.Compromissos))
	for _, c := range fe.Compromissos {
		if c = strings.TrimSpace(c); c != "" && len(compromissos) < maxCompromissos {
			compromissos = append(compromissos, cortar(c, maxCompromisso))
		}
	}
	fe.Compromissos = compromissos
	return fe, fe.Resumo != ""
}

func cortar(s string, teto int) string {
	if utf8.RuneCountInString(s) <= teto {
		return s
	}
	return string([]rune(s)[:teto])
}

// gravar põe resumo, compromissos e o nome (só se a ficha está sem nome) numa transação.
func (f *Fechador) gravar(ctx context.Context, tenant, conv, contatoID pgtype.UUID, fe fechamento) error {
	return pgx.BeginFunc(ctx, f.pool, func(tx pgx.Tx) error {
		if err := conversa.GravarResumo(ctx, tx, tenant, conv, fe.Resumo, fe.Compromissos); err != nil {
			return fmt.Errorf("gravar resumo: %w", err)
		}
		if fe.NomeDoContato == "" {
			return nil
		}
		if _, err := contato.PreencherNomeSeVazio(ctx, tx, tenant, contatoID, fe.NomeDoContato); err != nil {
			return fmt.Errorf("gravar nome: %w", err)
		}
		return nil
	})
}
