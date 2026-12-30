package painel

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Assuntos da operação (specs 110 e 115), um por pergunta.
const (
	OperacaoAguardando   = "aguardando"
	OperacaoAtrasadas    = "atrasadas"
	OperacaoPrioritarias = "prioritarias"
	OperacaoParadas      = "paradas"
	OperacaoProcessos    = "processos"
	OperacaoResponsavel  = "responsavel"
	OperacaoHoje         = "hoje"
	OperacaoRiscos       = "riscos"
	OperacaoPendencias   = "pendencias"
	OperacaoDocumentos   = "documentos"
	OperacaoAudiencias   = "audiencias"
	OperacaoCarteira     = "carteira"
)

// leituras são os assuntos sem termo; o responsavel fica fora porque pode recusar o que recebeu.
var leituras = map[string]func(*leituraDaOperacao, context.Context){
	OperacaoAguardando:   (*leituraDaOperacao).verAguardando,
	OperacaoAtrasadas:    (*leituraDaOperacao).verAtrasadas,
	OperacaoPrioritarias: (*leituraDaOperacao).verPrioritarias,
	OperacaoParadas:      (*leituraDaOperacao).verParadas,
	OperacaoProcessos:    (*leituraDaOperacao).verProcessos,
	OperacaoHoje:         (*leituraDaOperacao).verHoje,
	OperacaoRiscos:       (*leituraDaOperacao).verRiscos,
	OperacaoPendencias:   (*leituraDaOperacao).verPendencias,
	OperacaoDocumentos:   (*leituraDaOperacao).verDocumentos,
	OperacaoAudiencias:   (*leituraDaOperacao).verAudiencias,
	OperacaoCarteira:     func(l *leituraDaOperacao, ctx context.Context) { verCarteira(ctx, l) },
}

// Leituras que alimentam mais de uma parte; a que falha sai em NaoResponderam com este nome.
const (
	leituraFila         = "fila da caixa"
	leituraSemResposta  = "conversas sem resposta"
	leituraConsultas    = "consultas à equipe"
	leituraPrazos       = "prazos dos processos"
	leituraAudiencias   = "audiências"
	leituraResponsaveis = "responsáveis dos processos"
	leituraAtivos       = "processos ativos"
	leituraTarefas      = "tarefas"
	leituraAgenda       = "agenda"
	leituraReunioes     = "reuniões"
	leituraDocumentos   = "documentos das pastas"
)

const (
	maxItensOperacao = 30 // pergunta de uma parte só
	maxItensPorParte = 10 // pergunta de várias partes
	maxNomeOperacao  = 160
	prazoDaParte     = 10 * time.Second
	ninguemDefinido  = "ninguém definido"
	formatoHora      = "02/01/2006 15:04"
	formatoDia       = "02/01/2006"
)

// Operacao é a resposta de uma pergunta sobre o escritório: número e motivo saem daqui, nunca do modelo.
type Operacao struct {
	Assunto        string            `json:"assunto"`
	LidoEm         string            `json:"lidoEm"`
	Visao          string            `json:"visao"`
	Janela         string            `json:"janela,omitempty"` // até que dia leu prazo e audiência: o vazio não vale para depois
	Vazio          string            `json:"vazio,omitempty"`
	NaoResponderam []string          `json:"naoResponderam,omitempty"`
	Partes         []ParteDaOperacao `json:"partes"`
}

// ParteDaOperacao é uma lista com o total inteiro; ForaDaLista é quantos o corte deixou de mostrar.
type ParteDaOperacao struct {
	Nome        string         `json:"nome"`
	Regra       string         `json:"regra"`
	Total       int            `json:"total"`
	ForaDaLista int            `json:"foraDaLista"`
	Incompleta  bool           `json:"incompleta,omitempty"` // uma das leituras dela falhou: o total é o mínimo
	PorMotivo   []TotalPorNome `json:"porMotivo,omitempty"`
	PorPessoa   []TotalPorNome `json:"porPessoa,omitempty"`
	// SemResponsavel conta, na visão de uma pessoa, o que não é de ninguém e por isso não entrou no total dela.
	SemResponsavel int            `json:"semResponsavelForaDoTotal,omitempty"`
	Itens          []ItemOperacao `json:"itens"`
}

// TotalPorNome é a contagem de um motivo ou de uma pessoa; um item pode contar em mais de um.
type TotalPorNome struct {
	Nome  string `json:"nome"`
	Total int    `json:"total"`
}

// ItemOperacao é uma linha com a prova: o motivo, desde quando, quem responde e a tela.
type ItemOperacao struct {
	Nome        string   `json:"nome"`
	Cliente     string   `json:"cliente,omitempty"`
	Motivos     []string `json:"motivos"`
	Quando      string   `json:"quando,omitempty"`
	Tempo       string   `json:"tempo,omitempty"`
	Tipo        string   `json:"tipo,omitempty"` // estes três são da audiência
	Local       string   `json:"local,omitempty"`
	Sala        string   `json:"linkDaSala,omitempty"`
	Responsavel string   `json:"responsavel"`
	Link        string   `json:"link"`

	donos []pgtype.UUID
	tipos []string // o motivo sem a data, para o PorMotivo
	achar string   // o que o termo também encontra e a linha não mostra: o número do processo, a parte contrária
	peso  int      // menor vem primeiro; empate, o mais antigo
	ordem time.Time
}

// Operador junta as leituras dos módulos donos. As que vêm por função são do agente e da agenda, que o main liga.
type Operador struct {
	Banco     Banco
	Equipe    func(ctx context.Context, tenant pgtype.UUID) ([]usuario.Pessoa, error)
	Reunioes  func(ctx context.Context, tenant pgtype.UUID, de, ate time.Time) ([]agenda.ReuniaoMarcada, error)
	Consultas func(ctx context.Context, tenant pgtype.UUID) ([]conversa.Espera, error)
	Retornos  func(ctx context.Context, tenant pgtype.UUID, ate time.Time) ([]conversa.Espera, error)
}

// PedidoDaOperacao é o assunto, a pessoa ("", eu, todos ou um nome) e o termo: o cliente, o processo ou o título; só o
// responsavel exige um.
type PedidoDaOperacao struct{ Assunto, Pessoa, Termo string }

// RecusaDaOperacao é o pedido que não dá para atender; o texto vai a quem perguntou.
type RecusaDaOperacao string

func (r RecusaDaOperacao) Error() string { return string(r) }

// leituraDaOperacao é um pedido em andamento.
type leituraDaOperacao struct {
	*Operador
	quem        sessao.Identidade
	agora, hoje time.Time // hoje é a meia-noite de São Paulo
	equipe      []usuario.Pessoa
	nomes       map[pgtype.UUID]string // só gente ativa
	pessoa      pgtype.UUID            // zero = todos
	termo       []string               // vazio = tudo; no responsavel cada leitura já procura
	pastas      map[string]string      // com termo: do link do processo ao nome das pastas do cliente dele
	semDonos    bool                   // a leitura dos responsáveis falhou: não dá para dizer que falta um
	out         Operacao
}

// Ver responde a uma das perguntas com a visão que quem pergunta tem nas telas.
func (o *Operador) Ver(ctx context.Context, quem sessao.Identidade, agora time.Time, p PedidoDaOperacao) (Operacao, error) {
	if !quem.Papel.Alcanca(sessao.Atendente) {
		return Operacao{}, RecusaDaOperacao("Isso não dá para ver com o seu acesso.")
	}
	equipe, err := o.Equipe(ctx, quem.TenantID)
	if err != nil {
		return Operacao{}, err
	}
	l := &leituraDaOperacao{Operador: o, quem: quem, agora: agora, hoje: instanteSP(agora.In(fusoSP)), equipe: equipe,
		nomes: make(map[pgtype.UUID]string, len(equipe)),
		out:   Operacao{Assunto: p.Assunto, LidoEm: agora.In(fusoSP).Format(formatoHora), Vazio: "Nada pendente.", Partes: []ParteDaOperacao{}}}
	for _, u := range equipe {
		l.nomes[u.ID] = u.Nome
	}
	if err := filtrarPeloTermo(l, p); err != nil {
		return Operacao{}, err
	}
	if err := l.escolherPessoa(p.Assunto, p.Pessoa); err != nil {
		return Operacao{}, err
	}
	if len(l.termo) > 0 {
		l.out.Visao += `, só o que tem "` + cortarNome(p.Termo) + `" no cliente, no processo ou no título`
	}
	ler, ok := leituras[p.Assunto]
	switch {
	case ok:
		ler(l, ctx)
	case p.Assunto == OperacaoResponsavel:
		err = l.verResponsavel(ctx, p.Termo)
	default:
		err = RecusaDaOperacao("Assunto inválido: aguardando, atrasadas, prioritarias, paradas, processos, responsavel, hoje, riscos, pendencias, documentos, audiencias ou carteira.")
	}
	if len(l.out.NaoResponderam) > 0 || slices.ContainsFunc(l.out.Partes, func(p ParteDaOperacao) bool { return p.Total+p.SemResponsavel > 0 }) {
		l.out.Vazio = ""
	} else if len(l.termo) > 0 {
		l.out.Vazio = nadaDoTermoNoAssunto + nomeParecido(ctx, l, p.Termo)
	}
	return l.out, err
}

func (l *leituraDaOperacao) admin() bool { return l.quem.Papel.Alcanca(sessao.Admin) }

// tentar roda uma leitura com prazo próprio; a que falha é dita e não derruba as outras.
func (l *leituraDaOperacao) tentar(ctx context.Context, parte string, ler func(context.Context) error) bool {
	ctx, cancelar := context.WithTimeout(ctx, prazoDaParte)
	defer cancelar()
	if err := ler(ctx); err != nil {
		slog.WarnContext(ctx, "painel: parte da operação", "tenant_id", l.quem.TenantID.String(), "parte", parte, "erro", err)
		l.out.NaoResponderam = append(l.out.NaoResponderam, parte)
		return false
	}
	return true
}

// juntar filtra pelo termo e pela pessoa, ordena, conta tudo e só depois corta; fontes são as leituras de que a parte depende.
func (l *leituraDaOperacao) juntar(nome, regra string, itens []ItemOperacao, limite int, fontes ...string) {
	p := ParteDaOperacao{Nome: nome, Regra: regra, Itens: []ItemOperacao{},
		Incompleta: slices.ContainsFunc(fontes, func(f string) bool { return slices.Contains(l.out.NaoResponderam, f) })}
	motivos, pessoas := map[string]int{}, map[string]int{}
	for _, it := range itens {
		if !doTermo(l, it) {
			continue
		}
		it.donos = l.ativos(it.donos)
		if l.pessoa.Valid && !slices.Contains(it.donos, l.pessoa) {
			if len(it.donos) == 0 && !l.semDonos {
				p.SemResponsavel++
			}
			continue
		}
		it.Nome, it.Responsavel = cortarNome(it.Nome), l.nomesDe(it.donos)
		for _, t := range it.tipos {
			motivos[t]++
		}
		for _, n := range l.nomesOuNinguem(it.donos) {
			pessoas[n]++
		}
		p.Itens = append(p.Itens, it)
	}
	slices.SortStableFunc(p.Itens, func(a, b ItemOperacao) int {
		return cmp.Or(cmp.Compare(a.peso, b.peso), a.ordem.Compare(b.ordem), cmp.Compare(a.Nome, b.Nome))
	})
	p.Total = len(p.Itens)
	p.Itens = p.Itens[:min(p.Total, limite)]
	p.ForaDaLista = p.Total - len(p.Itens)
	p.PorMotivo = totais(motivos)
	if !l.pessoa.Valid {
		p.PorPessoa = totais(pessoas)
	}
	l.out.Partes = append(l.out.Partes, p)
}

func totais(m map[string]int) []TotalPorNome {
	out := make([]TotalPorNome, 0, len(m))
	for n, t := range m {
		out = append(out, TotalPorNome{n, t})
	}
	slices.SortFunc(out, func(a, b TotalPorNome) int { return cmp.Or(cmp.Compare(b.Total, a.Total), cmp.Compare(a.Nome, b.Nome)) })
	return out
}

func cortarNome(s string) string {
	if r := []rune(s); len(r) > maxNomeOperacao {
		return string(r[:maxNomeOperacao]) + "…"
	}
	return s
}
