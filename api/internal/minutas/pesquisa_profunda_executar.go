package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Tetos da pesquisa profunda (spec 066-E): passos do plano, achados por busca e custo de uma pesquisa.
const (
	maxPassosPesquisa  = 6
	maxAchadosPorBusca = 3
	// tetoCustoPesquisa em centavos de dólar: passou, as buscas param e o relatório sai com o que já achou.
	tetoCustoPesquisa  = 150.0
	maxTokensPlano     = 1024
	maxTokensBuscaWeb  = 2048
	maxTokensRelatorio = 8000
)

// TrechoBase é um trecho da base de conhecimento do escritório (spec 022).
type TrechoBase struct {
	Fonte    string
	Conteudo string
}

// BuscasPesquisa são as buscas que o cmd/nm liga sem o minutas importar outros módulos: o acervo de legislação
// (spec 054), a base do escritório (spec 022) e o teto mensal de gasto (spec 023).
type BuscasPesquisa struct {
	Lei  func(ctx context.Context, q string) ([]ArtigoLido, error)
	Base func(ctx context.Context, tenant pgtype.UUID, q string) ([]TrechoBase, error)
	Teto Teto
	// Nomes são os cadastrados, para a tarja do que se digita; servem também à jurisprudência e ao e-NatJus.
	Nomes NomesComPalavra
}

// LigarPesquisaProfunda entrega as buscas depois de montado o módulo.
func (m *Modulo) LigarPesquisaProfunda(b BuscasPesquisa) { m.buscas = b }

// PesquisarArgs é o job da pesquisa profunda.
type PesquisarArgs struct {
	TenantID   string `json:"tenant_id"`
	PesquisaID string `json:"pesquisa_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (PesquisarArgs) Kind() string { return "minutas.pesquisa_profunda" }

// InsertOpts limita as tentativas como na geração.
func (PesquisarArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativasGerar}
}

// Pesquisador é o worker do job minutas.pesquisa_profunda.
type Pesquisador struct {
	river.WorkerDefaults[PesquisarArgs]
	modulo *Modulo
}

// NewPesquisador liga o worker ao módulo.
func NewPesquisador(m *Modulo) *Pesquisador { return &Pesquisador{modulo: m} }

// Timeout dá o plano, uma busca web por passo e o relatório, cada um com o prazo da IA, e a folga.
func (*Pesquisador) Timeout(*river.Job[PesquisarArgs]) time.Duration {
	return (maxPassosPesquisa+2)*ia.PrazoChamada + time.Minute
}

// Work pesquisa; na última tentativa, o erro que sobrou vira falhou para a pesquisa não ficar presa.
func (w *Pesquisador) Work(ctx context.Context, job *river.Job[PesquisarArgs]) error {
	var tenant, id pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || id.Scan(job.Args.PesquisaID) != nil {
		return river.JobCancel(errors.New("minutas.pesquisa_profunda: ids inválidos"))
	}
	err := w.modulo.Pesquisar(ctx, tenant, id)
	if err != nil && job.Attempt >= job.MaxAttempts {
		return w.modulo.falharPesquisa(ctx, tenant, id, "Erro interno na pesquisa; peça de novo.", ia.Uso{})
	}
	return err
}

// apuracao junta o que as buscas acharam, numerado para o relatório citar.
type apuracao struct {
	fontes []FontePesquisa
	textos []string // o texto de cada fonte, na mesma ordem, que só a IA lê; vazio nas da web
	// respostas é o que cada busca na web respondeu, com os números das fontes dela: a API não traz o trecho da página
	// (decisão 038).
	respostas []string
	// sigilosa não vai à web (decisão 019); webOff é a web que falhou ou está desligada na conta.
	sigilosa, webOff bool
}

// somar guarda a fonte e devolve o número dela; a repetida devolve o que já tinha.
func (a *apuracao) somar(tipo, titulo, url, texto string) int {
	for _, f := range a.fontes {
		if f.Tipo == tipo && f.Titulo == titulo && f.URL == url {
			return f.Numero
		}
	}
	a.fontes = append(a.fontes, FontePesquisa{Numero: len(a.fontes) + 1, Tipo: tipo, Titulo: cortarRunas(titulo, maxTituloFonte), URL: url,
		Trecho: cortarRunas(texto, maxTrechoFonte)})
	a.textos = append(a.textos, cortarRunas(texto, 4000))
	return len(a.fontes)
}

// somarWeb guarda as páginas citadas e a resposta da busca com os números delas; busca sem página citada não entra.
func (a *apuracao) somarWeb(r ia.Resposta) {
	numeros := ""
	for _, c := range r.Citacoes {
		if c.URL == "" || len(c.URL) > maxURLFonte {
			continue
		}
		if n := fmt.Sprintf("[%d]", a.somar(FonteWebTipo, c.Titulo, c.URL, c.Trecho)); !strings.Contains(numeros, n) {
			numeros += n
		}
	}
	if numeros != "" {
		a.respostas = append(a.respostas, numeros+" "+cortarRunas(r.Texto, 4000))
	}
}

// Pesquisar faz o plano, roda as buscas de cada passo e escreve o relatório; pesquisa já terminada não faz nada.
// Pesquisa sigilosa (decisão 019) não vai à web; a pergunta sai do servidor tarjada.
func (m *Modulo) Pesquisar(ctx context.Context, tenant, id pgtype.UUID) error {
	q := db.New(m.pool)
	p, err := q.AcharPesquisaProfundaDoJob(ctx, db.AcharPesquisaProfundaDoJobParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("achar pesquisa profunda: %w", err)
	}
	if p.Estado == PesquisaConcluida || p.Estado == PesquisaFalhou {
		return nil
	}
	if m.buscas.Teto.Estourado != nil && m.buscas.Teto.Estourado(ctx, tenant) {
		return m.falharPesquisa(ctx, tenant, id, "O escritório chegou ao teto mensal de gasto com IA.", ia.Uso{})
	}
	anon := daPergunta(ctx, m.buscas.Nomes, tenant, p.Sigilosa, p.Pergunta)
	pergunta := anon.tarjar(p.Pergunta)
	var uso ia.Uso
	plano := p.Plano
	if len(plano) == 0 {
		if plano, err = m.planejarPesquisa(ctx, pergunta, &uso); err != nil {
			return m.falharOuErro(ctx, tenant, id, err, uso)
		}
		if _, err := q.GravarPlanoPesquisa(ctx, db.GravarPlanoPesquisaParams{Plano: plano, TenantID: tenant, ID: id}); err != nil {
			return fmt.Errorf("gravar plano: %w", err)
		}
	}
	a := apuracao{sigilosa: p.Sigilosa}
	if err := m.buscarPlano(pesquisando(ctx, "pesquisa profunda", tenant, p.CriadoPor), q, tenant, id, plano, &a, &uso); err != nil {
		return m.falharOuErro(ctx, tenant, id, err, uso)
	}
	relatorio, err := m.escreverRelatorio(ctx, pergunta, plano, a, &uso)
	if err != nil {
		return m.falharOuErro(ctx, tenant, id, err, uso)
	}
	return m.concluirPesquisa(ctx, tenant, id, anon.devolver(relatorio), a, uso)
}

// buscarPlano roda os passos até o teto de custo, marcando o progresso, e passa a pesquisa para escrevendo.
func (m *Modulo) buscarPlano(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, plano []string, a *apuracao, uso *ia.Uso) error {
	var feitos int32
	for _, passo := range plano {
		if uso.CustoCentavos >= tetoCustoPesquisa {
			break
		}
		if err := m.buscarPasso(ctx, tenant, passo, a, uso); err != nil {
			return err
		}
		feitos++
		if err := avancar(ctx, q, tenant, id, feitos, PesquisaPesquisando); err != nil {
			return err
		}
	}
	return avancar(ctx, q, tenant, id, feitos, PesquisaEscrevendo)
}

func avancar(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, feitos int32, estado string) error {
	_, err := q.AvancarPassoPesquisa(ctx, db.AvancarPassoPesquisaParams{PassosFeitos: feitos, Estado: estado, TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("avançar pesquisa para %s: %w", estado, err)
	}
	return nil
}

// planejarPesquisa pede à IA as perguntas que a pesquisa precisa responder, uma por linha.
func (m *Modulo) planejarPesquisa(ctx context.Context, pergunta string, uso *ia.Uso) ([]string, error) {
	r, err := m.chamarPesquisa(ctx, uso, ia.Pedido{
		Modelo: ia.ModeloConversa, MaxTokens: maxTokensPlano, Esforco: ia.EsforcoBaixo,
		Estavel: "Você planeja uma pesquisa jurídica brasileira para um advogado. Devolva de 3 a 6 perguntas objetivas que, " +
			"respondidas, cobrem a legislação, a jurisprudência e a doutrina do tema. Uma pergunta por linha, sem numeração nem outro texto.",
		Mensagens: usuario(pergunta),
	})
	if err != nil {
		return nil, err
	}
	var plano []string
	for l := range strings.Lines(r.Texto) {
		l = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "-*•0123456789.) "))
		if l != "" && len(plano) < maxPassosPesquisa {
			plano = append(plano, cortarRunas(l, 300))
		}
	}
	if len(plano) == 0 {
		return nil, motivoFalha("A IA não montou o plano da pesquisa; peça de novo.")
	}
	return plano, nil
}

// buscarPasso roda as três buscas do passo; fonte fora do ar segue sem ela (spec 066, regras comuns).
func (m *Modulo) buscarPasso(ctx context.Context, tenant pgtype.UUID, passo string, a *apuracao, uso *ia.Uso) error {
	if m.buscas.Lei != nil {
		lei, err := m.buscas.Lei(ctx, passo)
		if err != nil {
			slog.WarnContext(ctx, "minutas: pesquisa profunda na legislação", "erro", err)
		}
		for _, l := range lei[:min(len(lei), maxAchadosPorBusca)] {
			a.somar(FonteLegislacao, l.Norma+", "+l.Numero, "", l.Texto)
		}
	}
	if m.buscas.Base != nil {
		base, err := m.buscas.Base(ctx, tenant, passo)
		if err != nil {
			slog.WarnContext(ctx, "minutas: pesquisa profunda na base", "erro", err)
		}
		for _, t := range base[:min(len(base), maxAchadosPorBusca)] {
			a.somar(FonteBase, t.Fonte, "", t.Conteudo)
		}
	}
	if a.sigilosa || a.webOff {
		return nil
	}
	r, err := m.chamarPesquisa(ctx, uso, ia.Pedido{
		Modelo: ia.ModeloConversa, MaxTokens: maxTokensBuscaWeb, Esforco: ia.EsforcoBaixo, PesquisaWeb: true,
		Estavel:   "Pesquise na web e responda em até 200 palavras, para um advogado brasileiro, só com o que as fontes dizem. Prefira sites oficiais e de tribunais.",
		Mensagens: usuario(passo),
	})
	if errors.Is(err, ia.ErrPesquisaWebDesligada) {
		a.webOff = true
		return nil
	}
	if err != nil {
		return err
	}
	a.webOff = r.BuscaFalhou && len(r.Citacoes) == 0 // a busca deste passo falhou inteira: os próximos seguem sem web
	a.somarWeb(r)
	return nil
}

// escreverRelatorio pede o relatório citando só as fontes numeradas; a lista das fontes vai no fim, escrita aqui.
func (m *Modulo) escreverRelatorio(ctx context.Context, pergunta string, plano []string, a apuracao, uso *ia.Uso) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "## Pergunta\n%s\n\n## Plano\n- %s\n\n## Fontes encontradas\n", pergunta, strings.Join(plano, "\n- "))
	for i, f := range a.fontes {
		fmt.Fprintf(&b, "[%d] %s (%s)", f.Numero, f.Titulo, f.Tipo)
		if a.textos[i] != "" {
			b.WriteString(": " + a.textos[i])
		}
		b.WriteString("\n\n")
	}
	if len(a.respostas) > 0 {
		b.WriteString("## O que as fontes da web dizem\n" + strings.Join(a.respostas, "\n\n") + "\n")
	}
	r, err := m.chamarPesquisa(ctx, uso, ia.Pedido{
		Modelo: ia.ModeloConversa, MaxTokens: maxTokensRelatorio, Esforco: ia.EsforcoMedio,
		Estavel: "Escreva em português um relatório de pesquisa jurídica para o advogado revisar: um resumo e uma seção por pergunta do plano. " +
			"Cite as fontes só pelo número entre colchetes, ex.: [2]; não cite nada fora da lista. Pergunta sem fonte: diga " +
			"\"sem fonte encontrada\". Não invente lei, julgado nem número. Não escreva a lista de fontes.",
		Mensagens: usuario(b.String()),
	})
	if err != nil {
		return "", err
	}
	if motivo, ok := respostaIncompleta(r); ok {
		return "", motivoFalha(motivo)
	}
	var out strings.Builder
	out.WriteString(strings.TrimSpace(r.Texto))
	out.WriteString("\n\n## Fontes\n")
	for _, f := range a.fontes {
		fmt.Fprintf(&out, "[%d] %s", f.Numero, f.Titulo)
		if f.URL != "" {
			out.WriteString(" — " + f.URL)
		}
		out.WriteString("\n")
	}
	return cortarRunas(out.String(), maxRelatorio), nil
}

// chamarPesquisa chama a IA e soma o uso; o erro conhecido da IA vira o motivo que o advogado entende.
func (m *Modulo) chamarPesquisa(ctx context.Context, uso *ia.Uso, p ia.Pedido) (ia.Resposta, error) {
	r, err := m.modelo.Conversar(ctx, p)
	*uso = somar(*uso, r.Uso)
	if errors.Is(err, ia.ErrPesquisaWebDesligada) {
		return r, err
	}
	if motivo, ok := motivoIA(err); ok {
		return r, motivo
	}
	if err != nil {
		return r, fmt.Errorf("chamar modelo na pesquisa profunda: %w", err)
	}
	return r, nil
}

// falharOuErro: motivo que o advogado entende vira falhou; o resto volta para o River tentar de novo.
func (m *Modulo) falharOuErro(ctx context.Context, tenant, id pgtype.UUID, err error, uso ia.Uso) error {
	var motivo motivoFalha
	if errors.As(err, &motivo) {
		return m.falharPesquisa(ctx, tenant, id, string(motivo), uso)
	}
	m.somarGasto(ctx, tenant, uso)
	return err
}

func (m *Modulo) falharPesquisa(ctx context.Context, tenant, id pgtype.UUID, motivo string, uso ia.Uso) error {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravarFalha)
	defer cancelar()
	_, err := db.New(m.pool).FalharPesquisaProfunda(ctx, db.FalharPesquisaProfundaParams{
		MotivoFalha: motivo, TokensEntrada: int32(uso.Entrada), TokensSaida: int32(uso.Saida), //nolint:gosec // tokens cabem em int32
		CustoCentavos: numerico(uso.CustoCentavos), TenantID: tenant, ID: id,
	})
	if err != nil {
		return fmt.Errorf("falhar pesquisa profunda: %w", err)
	}
	m.somarGasto(ctx, tenant, uso)
	slog.InfoContext(ctx, "minutas.pesquisa_profunda.falhou", "tenant_id", tenant.String(), "pesquisa_id", id.String(), "custo_centavos", uso.CustoCentavos)
	return nil
}

func (m *Modulo) concluirPesquisa(ctx context.Context, tenant, id pgtype.UUID, relatorio string, a apuracao, uso ia.Uso) error {
	var fontes []byte
	if len(a.fontes) > 0 {
		fontes, _ = json.Marshal(a.fontes) // struct de strings sempre codifica
	}
	_, err := db.New(m.pool).ConcluirPesquisaProfunda(ctx, db.ConcluirPesquisaProfundaParams{
		Relatorio: relatorio, Fontes: fontes, WebIndisponivel: a.webOff, TokensEntrada: int32(uso.Entrada), TokensSaida: int32(uso.Saida), //nolint:gosec // idem
		CustoCentavos: numerico(uso.CustoCentavos), TenantID: tenant, ID: id,
	})
	if err != nil {
		return fmt.Errorf("concluir pesquisa profunda: %w", err)
	}
	m.somarGasto(ctx, tenant, uso)
	slog.InfoContext(ctx, "minutas.pesquisa_profunda.concluida", "tenant_id", tenant.String(), "pesquisa_id", id.String(),
		"fontes", len(a.fontes), "custo_centavos", uso.CustoCentavos)
	return nil
}

func (m *Modulo) somarGasto(ctx context.Context, tenant pgtype.UUID, uso ia.Uso) {
	if m.buscas.Teto.Somar != nil && uso.CustoCentavos > 0 {
		m.buscas.Teto.Somar(ctx, tenant, uso.CustoCentavos)
	}
}
