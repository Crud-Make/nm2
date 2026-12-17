package painel

// Semana é o schema PainelDaSemana do contrato (spec 088); os campos *Centavos vêm ausentes para quem não é admin.
type Semana struct {
	Inicio     string           `json:"inicio"`
	Fim        string           `json:"fim"`
	Hoje       string           `json:"hoje"`
	Audiencias AudienciasSemana `json:"audiencias"`
	Fazer      FazerHoje        `json:"fazer"`
	Pastas     PastasSemana     `json:"pastas"`
	Financeiro FinanceiroSemana `json:"financeiro"`
}

// AudienciasSemana é o quadro 1: audiências agendadas e prazos por dia (seg..dom) e as próximas até domingo.
type AudienciasSemana struct {
	Total    int64              `json:"total"`
	PorDia   []DiaDaSemana      `json:"porDia"`
	Proximas []AudienciaProxima `json:"proximas"`
}

// DiaDaSemana é um dia do quadro 1; prazos na visão de quem pergunta.
type DiaDaSemana struct {
	Dia        string `json:"dia"`
	Audiencias int64  `json:"audiencias"`
	Prazos     int64  `json:"prazos"`
}

// AudienciaProxima é uma das até 6 audiências agendadas de agora até domingo.
type AudienciaProxima struct {
	ID       string `json:"id"`
	DataHora string `json:"dataHora"`
	Titulo   string `json:"titulo"`
	Tipo     string `json:"tipo,omitempty"`
	Link     string `json:"link,omitempty"`
}

// FazerHoje é o quadro 2, na visão de quem pergunta (atendente as próprias tarefas, admin todas).
type FazerHoje struct {
	Hoje           int64          `json:"hoje"`
	Atrasadas      int64          `json:"atrasadas"`
	Fatais         int64          `json:"fatais"`
	ConcluidasHoje int64          `json:"concluidasHoje"`
	Lembretes      int64          `json:"lembretes"`
	Tarefas        []TarefaDeHoje `json:"tarefas"`
}

// TarefaDeHoje é uma das até 6 tarefas do quadro 2, atrasadas primeiro.
type TarefaDeHoje struct {
	ID              string `json:"id"`
	Titulo          string `json:"titulo"`
	Prazo           string `json:"prazo"`
	Atrasada        bool   `json:"atrasada"`
	ResponsavelNome string `json:"responsavelNome,omitempty"`
}

// PastasSemana é o quadro 3, com as regras da spec 087.
type PastasSemana struct {
	PendentesDocumento int64            `json:"pendentesDocumento"`
	PrecisamAtencao    int64            `json:"precisamAtencao"`
	FinalizadasSemana  int64            `json:"finalizadasSemana"`
	PorStatus          []PastasDoStatus `json:"porStatus"`
}

// PastasDoStatus é um dos 6 status de StatusCliente, zero incluso.
type PastasDoStatus struct {
	Status string `json:"status"`
	Total  int64  `json:"total"`
}

// FinanceiroSemana é o quadro 4; os valores em centavos só para admin.
type FinanceiroSemana struct {
	Comprovantes         int64   `json:"comprovantes"`
	ComprovantesCentavos *int64  `json:"comprovantesCentavos,omitempty"`
	Confirmados          int64   `json:"confirmados"`
	AConfirmar           int64   `json:"aConfirmar"`
	ComprovantesPorDia   []int64 `json:"comprovantesPorDia"`
	ClientesAPagar       int64   `json:"clientesAPagar"`
	ParcelasNaSemana     int64   `json:"parcelasNaSemana"`
	ParcelasPagas        int64   `json:"parcelasPagas"`
	AReceberCentavos     *int64  `json:"aReceberCentavos,omitempty"`
	Atrasadas            int64   `json:"atrasadas"`
}
