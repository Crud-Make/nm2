package painel

// Juridico é o schema PainelJuridico do contrato; os campos de admin vêm ausentes para os outros papéis.
type Juridico struct {
	Saudacao          string            `json:"saudacao"`
	Frases            []string          `json:"frases"`
	ProximaAudiencia  *ProximaAudiencia `json:"proximaAudiencia,omitempty"`
	AudienciasHoje    []AudienciaHoje   `json:"audienciasHoje"`
	AvisosAbertos     int64             `json:"avisosAbertos"`
	ProcessosParados  *ProcessosParados `json:"processosParados,omitempty"`
	Produtividade     *Produtividade    `json:"produtividade,omitempty"`
	Contadores        Contadores        `json:"contadores"`
	PrazosDuasSemanas []DiaDePrazos     `json:"prazosDuasSemanas"`
	MinhasPendentes   []TarefaDoPainel  `json:"minhasPendentes"`
	Tarefas           []TarefaDoPainel  `json:"tarefas"`
	Avisos            []AvisoDoPainel   `json:"avisos"`
	Escritorio        *Escritorio       `json:"escritorio,omitempty"`
}

// Contadores são os 3 cartões do topo (PainelJuridico.tsx:72-76), no escopo da pessoa (todas para admin).
type Contadores struct {
	Finalizadas int64 `json:"finalizadas"`
	Pendentes   int64 `json:"pendentes"`
	PrazoFatal  int64 `json:"prazoFatal"`
}

// DiaDePrazos é um dos 14 dias a partir de hoje (PainelJuridico.tsx:97-115).
type DiaDePrazos struct {
	Data   string `json:"data"`
	Fatais int64  `json:"fatais"`
	Comuns int64  `json:"comuns"`
}

// TarefaDoPainel é a tarefa das pendentes e da aba Lista (PainelJuridico.tsx:78-81, 214-238).
type TarefaDoPainel struct {
	TarefaID       string       `json:"tarefaId"`
	Titulo         string       `json:"titulo"`
	Prazo          *string      `json:"prazo,omitempty"`
	Status         string       `json:"status"`
	PrazoFatal     bool         `json:"prazoFatal"`
	Prioridade     string       `json:"prioridade,omitempty"`
	Cliente        *Responsavel `json:"cliente,omitempty"`
	NumeroProcesso string       `json:"numeroProcesso,omitempty"`
	Area           string       `json:"area,omitempty"`
	Responsavel    *Responsavel `json:"responsavel,omitempty"`
}

// Responsavel é o schema Responsavel do contrato (id e nome), usado para cliente e responsável da tarefa.
type Responsavel struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// AvisoDoPainel é um dos 5 avisos abertos mais novos (PainelJuridico.tsx:390), com texto e data (spec 072, cenário 5).
type AvisoDoPainel struct {
	ID        string `json:"id"`
	Titulo    string `json:"titulo"`
	Gravidade string `json:"gravidade"`
	Corpo     string `json:"corpo,omitempty"`
	CriadoEm  string `json:"criadoEm"`
}

// Escritorio é o cartão "Painel do Escritório", só para admin (PainelJuridico.tsx:402-426).
type Escritorio struct {
	ProcessosParados       int64                   `json:"processosParados"`
	AudienciasHoje         int64                   `json:"audienciasHoje"`
	TopColaborador         *LinhaDoRanking         `json:"topColaborador,omitempty"`
	RecebimentosAguardando *RecebimentosAguardando `json:"recebimentosAguardando,omitempty"`
}

// RecebimentosAguardando são os recebimentos com status aguardando (spec 072, cenário 5).
type RecebimentosAguardando struct {
	Total    int64 `json:"total"`
	Centavos int64 `json:"centavos"`
}

// LinhaDoRanking é uma pessoa do ranking da equipe (PainelJuridico.tsx:174-186).
type LinhaDoRanking struct {
	Nome       string `json:"nome"`
	Concluidas int64  `json:"concluidas"`
	Total      int64  `json:"total"`
}

// TotalDoDia é um dia de "Tarefas concluídas por dia".
type TotalDoDia struct {
	Data  string `json:"data"`
	Total int64  `json:"total"`
}

// TotalDaPessoa é uma linha de "Petições produzidas".
type TotalDaPessoa struct {
	Nome  string `json:"nome"`
	Total int64  `json:"total"`
}

// ProximaAudiencia é a próxima agendada e quantos dias civis de São Paulo faltam (item 9).
type ProximaAudiencia struct {
	ID            string `json:"id"`
	Inicio        string `json:"inicio"`
	DiasQueFaltam int    `json:"diasQueFaltam"`
	Titulo        string `json:"titulo"`
}

// AudienciaHoje é uma agendada no dia de hoje em São Paulo (item 9).
type AudienciaHoje struct {
	ID     string `json:"id"`
	Inicio string `json:"inicio"`
	Titulo string `json:"titulo"`
}

// ProcessosParados é a contagem e a lista dos parados há 30 dias ou mais (item 11).
type ProcessosParados struct {
	Total int64            `json:"total"`
	Lista []ProcessoParado `json:"lista"`
}

// ProcessoParado é uma linha da lista de parados.
type ProcessoParado struct {
	ProcessoID string `json:"processoId"`
	Numero     string `json:"numero"`
	DiasParado int    `json:"diasParado"`
}

// Produtividade é a aba do mesmo nome (item 12); o atendente vê só a própria linha e não vê o ranking.
type Produtividade struct {
	PorPessoa            []ConcluidasDaPessoa `json:"porPessoa"`
	AudienciasRealizadas int64                `json:"audienciasRealizadas"`
	ConcluidasPorDia     []TotalDoDia         `json:"concluidasPorDia"`
	PeticoesPorPessoa    []TotalDaPessoa      `json:"peticoesPorPessoa"`
	Ranking              []LinhaDoRanking     `json:"ranking,omitempty"`
}

// ConcluidasDaPessoa é quantas tarefas a pessoa concluiu no mês.
type ConcluidasDaPessoa struct {
	UsuarioID         string `json:"usuarioId"`
	Nome              string `json:"nome"`
	TarefasConcluidas int64  `json:"tarefasConcluidas"`
}
