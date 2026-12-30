package painel

import (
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

// Assuntos da operação (specs 110, 115 e 116), um por pergunta.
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
	OperacaoPrazos       = "prazos"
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
	OperacaoPrazos:       func(l *leituraDaOperacao, ctx context.Context) { verPrazos(ctx, l) },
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
	leituraChecklists   = "checklists das tarefas"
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
	PastaArquivada string            `json:"pastaArquivada,omitempty"` // a pasta com o termo que as partes, só de ativas, não mostram
	TarefasSoltas  []TarefaSolta     `json:"tarefasSemPasta,omitempty"`
	ForaDaqui      string            `json:"naoEstaAqui,omitempty"` // o que se pode confundir com o que está aqui e está em outro assunto
	NaoResponderam []string          `json:"naoResponderam,omitempty"`
	Partes         []ParteDaOperacao `json:"partes"`

	cliente pgtype.UUID // o de todos os itens que saíram; nulo se há mais de um ou item sem cliente conhecido
}

// AlvoDaConsulta diz ao registro das consultas de quem foi a leitura (spec 116, item 22).
func (o Operacao) AlvoDaConsulta() (tipo, id string) { return "cliente", o.cliente.String() }

// Respondeu diz se a leitura serve de resposta: trouxe dado, disse onde ele está ou leu tudo e não há nada pendente. O termo que não está
// em lugar nenhum e a leitura que falhou não respondem.
func (o Operacao) Respondeu() bool {
	return o.PastaArquivada != "" || o.ForaDaqui != "" || len(o.TarefasSoltas) > 0 || slices.ContainsFunc(o.Partes, ParteDaOperacao.temAlgo) ||
		len(o.NaoResponderam) == 0 && o.Vazio != nadaComOTermo && o.Vazio != nadaDoTermoNoAssunto
}

// ParteDaOperacao é uma lista com o total inteiro; ForaDaLista é quantos ainda vêm depois dos que saíram, a partir da posição
// ContinuaEm.
type ParteDaOperacao struct {
	Nome        string         `json:"nome"`
	Regra       string         `json:"regra"`
	Total       int            `json:"total"`
	ForaDaLista int            `json:"foraDaLista"`
	ContinuaEm  int            `json:"continuaEm,omitempty"`
	Incompleta  bool           `json:"incompleta,omitempty"` // uma das leituras dela falhou: o total é o mínimo
	PorMotivo   []TotalPorNome `json:"porMotivo,omitempty"`
	PorPessoa   []TotalPorNome `json:"porPessoa,omitempty"`
	// SemResponsavel conta, na visão de uma pessoa, o que não é de ninguém e por isso não entrou no total dela.
	SemResponsavel int            `json:"semResponsavelForaDoTotal,omitempty"`
	SemDono        []ItemOperacao `json:"primeirosSemResponsavel,omitempty"`
	// DeOutros conta, para a direção, o que ficou fora da visão de uma pessoa ou de ninguém: o vazio dela não é o do escritório.
	DeOutros int            `json:"deOutrasPessoasForaDoTotal,omitempty"`
	Itens    []ItemOperacao `json:"itens"`

	antes int // quantos saíram nas páginas anteriores
}

// temAlgo conta também o que ficou fora do total da visão.
func (p ParteDaOperacao) temAlgo() bool { return p.Total+p.SemResponsavel+p.DeOutros > 0 }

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
	QuemSaiu    []string `json:"respondiaESaiuDoEscritorio,omitempty"`
	Link        string   `json:"link"`

	donos   []pgtype.UUID
	cliente pgtype.UUID // nulo quando a leitura não sabe; no processo só o da audiência vem aqui (clienteDoItem)
	tipos   []string    // o motivo sem a data, para o PorMotivo
	achar   string      // o que o termo também encontra e a linha não mostra: o número do processo, a parte contrária
	peso    int         // menor vem primeiro; empate, o mais antigo
	ordem   time.Time
}

// Operador junta as leituras dos módulos donos. As que vêm por função são do agente e da agenda, que o main liga.
type Operador struct {
	Banco     Banco
	Equipe    func(ctx context.Context, tenant pgtype.UUID) ([]usuario.Pessoa, error)
	Reunioes  func(ctx context.Context, tenant pgtype.UUID, de, ate time.Time) ([]agenda.ReuniaoMarcada, error)
	Consultas func(ctx context.Context, tenant pgtype.UUID) ([]conversa.Espera, error)
	Retornos  func(ctx context.Context, tenant pgtype.UUID, ate time.Time) ([]conversa.Espera, error)
}

// PedidoDaOperacao é o assunto, a pessoa ("", eu, todos, ninguém ou um nome) e o termo: o cliente, o processo ou o título; só o
// responsavel exige um. De e Ate são dias AAAA-MM-DD; Parte e APartirDe continuam uma lista cortada (spec 116).
type PedidoDaOperacao struct {
	Assunto, Pessoa, Termo string
	De, Ate, Parte         string
	APartirDe              int
}

// RecusaDaOperacao é o pedido que não dá para atender; o texto vai a quem perguntou.
type RecusaDaOperacao string

func (r RecusaDaOperacao) Error() string { return string(r) }

// leituraDaOperacao é um pedido em andamento.
type leituraDaOperacao struct {
	*Operador
	recorte
	quem        sessao.Identidade
	agora, hoje time.Time // hoje é a meia-noite de São Paulo
	equipe      []usuario.Pessoa
	nomes       map[pgtype.UUID]string   // só gente ativa
	pessoa      pgtype.UUID              // zero = todos
	soSemDono   bool                     // só o que não é de ninguém
	sairam      map[string][]pgtype.UUID // do link do item a quem respondia por ele e já saiu do escritório
	termo       []string                 // vazio = tudo; no responsavel cada leitura já procura
	pastas      map[string]string        // do link do processo ao nome da pasta do cliente dele
	clientes    map[string]pgtype.UUID   // do link do processo ao cliente dele
	achados     []pgtype.UUID            // o cliente de cada item que passou pelo termo e pela pessoa
	semDonos    bool                     // a leitura dos responsáveis falhou: não dá para dizer que falta um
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
		nomes: make(map[pgtype.UUID]string, len(equipe)), sairam: map[string][]pgtype.UUID{},
		out: Operacao{Assunto: p.Assunto, LidoEm: agora.In(fusoSP).Format(formatoHora), Vazio: "Nada pendente.", Partes: []ParteDaOperacao{}}}
	for _, u := range equipe {
		l.nomes[u.ID] = u.Nome
	}
	if err := lerRecorte(l, p); err != nil {
		return Operacao{}, err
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
		err = RecusaDaOperacao("Assunto inválido: aguardando, atrasadas, prioritarias, paradas, processos, responsavel, hoje, riscos, pendencias, documentos, audiencias, carteira ou prazos.")
	}
	if err == nil {
		err = conferirPagina(l)
	}
	dizerVazio(ctx, l, p)
	l.out.cliente = clienteDeTudo(l)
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

func cortarNome(s string) string {
	if r := []rune(s); len(r) > maxNomeOperacao {
		return string(r[:maxNomeOperacao]) + "…"
	}
	return s
}
