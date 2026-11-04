package painel

// Juridico é o schema PainelJuridico do contrato; os campos de admin vêm ausentes para os outros papéis.
type Juridico struct {
	Saudacao         string            `json:"saudacao"`
	ProximaAudiencia *ProximaAudiencia `json:"proximaAudiencia,omitempty"`
	AudienciasHoje   []AudienciaHoje   `json:"audienciasHoje"`
	PrazosFatais     []PrazoFatal      `json:"prazosFatais"`
	AvisosAbertos    int64             `json:"avisosAbertos"`
	ProcessosParados *ProcessosParados `json:"processosParados,omitempty"`
	Produtividade    *Produtividade    `json:"produtividade,omitempty"`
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

// PrazoFatal é uma tarefa vencida ou a vencer em 48 h (item 10); responsável só para admin.
type PrazoFatal struct {
	TarefaID    string `json:"tarefaId"`
	Titulo      string `json:"titulo"`
	Prazo       string `json:"prazo"`
	Vencido     bool   `json:"vencido"`
	Responsavel string `json:"responsavel,omitempty"`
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

// Produtividade é o mês de São Paulo da equipe (item 12).
type Produtividade struct {
	PorPessoa            []ConcluidasDaPessoa `json:"porPessoa"`
	AudienciasRealizadas int64                `json:"audienciasRealizadas"`
}

// ConcluidasDaPessoa é quantas tarefas a pessoa concluiu no mês.
type ConcluidasDaPessoa struct {
	UsuarioID         string `json:"usuarioId"`
	Nome              string `json:"nome"`
	TarefasConcluidas int64  `json:"tarefasConcluidas"`
}
