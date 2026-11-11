package tarefa

// Cards do painel do ClickNM (spec 055-I, item 56): o card do contrato (CardPainel, um oneOf por tipo) é um struct só
// com os campos de todos os tipos; a validação recusa o que não é do tipo (additionalProperties do contrato).

// Tipos de card.
const (
	cardContador = "contador"
	cardCarga    = "carga"
	cardLista    = "lista"
	cardCalculo  = "calculo"
	cardGrafico  = "grafico"
	cardTempo    = "tempo"
	cardTexto    = "texto"
	cardLink     = "link"
	cardResumoIA = "resumo_ia"
	// Spec 055-I2.
	cardSprint    = "sprint"
	cardMetas     = "metas"
	cardDiscussao = "discussao"
)

// maxCardsPainel é o limite de cards de um painel (contrato: cards maxItems 24).
const maxCardsPainel = 24

// TempoGraficoCard é a série no tempo do gráfico: criadas ou concluídas por dia ou semana.
type TempoGraficoCard struct {
	Medida   string `json:"medida"`
	Periodo  string `json:"periodo"`
	Periodos int    `json:"periodos"`
}

// CardPainel é um card do painel (contrato CardPainel); o TipoCampo (fora do JSON) é o tipo do campo do cálculo.
type CardPainel struct {
	ID        string                  `json:"id"`
	Tipo      string                  `json:"tipo"`
	Titulo    string                  `json:"titulo"`
	Largura   int                     `json:"largura"`
	Altura    *int                    `json:"altura,omitempty"`
	Filtro    *FiltrosVisualizacao    `json:"filtro,omitempty"`
	Por       string                  `json:"por,omitempty"`
	Ordenar   []OrdenacaoVisualizacao `json:"ordenar,omitempty"`
	Limite    int                     `json:"limite,omitempty"`
	Operacao  string                  `json:"operacao,omitempty"`
	Campo     string                  `json:"campo,omitempty"`
	CampoID   string                  `json:"campoId,omitempty"`
	Forma     string                  `json:"forma,omitempty"`
	Tempo     *TempoGraficoCard       `json:"tempo,omitempty"`
	Periodo   string                  `json:"periodo,omitempty"`
	Texto     string                  `json:"texto,omitempty"`
	URL       string                  `json:"url,omitempty"`
	Rotulo    string                  `json:"rotulo,omitempty"`
	PastaID   string                  `json:"pastaId,omitempty"`
	Modo      string                  `json:"modo,omitempty"`
	MetaIDs   []string                `json:"metaIds,omitempty"`
	TipoCampo string                  `json:"-"`
	moeda     string
}

// PontoSerie é um ponto de uma série (contrato PontoSerie).
type PontoSerie struct {
	Chave  string  `json:"chave"`
	Rotulo string  `json:"rotulo"`
	Valor  float64 `json:"valor"`
	Cor    string  `json:"cor,omitempty"`
}

// SerieCard é uma série do gráfico no tempo (contrato SerieCard).
type SerieCard struct {
	Chave  string       `json:"chave"`
	Rotulo string       `json:"rotulo"`
	Cor    string       `json:"cor,omitempty"`
	Pontos []PontoSerie `json:"pontos"`
}

// PontoSprintCard é uma sprint do card sprint (contrato PontoSprintCard).
type PontoSprintCard struct {
	Numero    int     `json:"numero"`
	Nome      string  `json:"nome"`
	Estado    string  `json:"estado"`
	Total     float64 `json:"total"`
	Concluido float64 `json:"concluido"`
	Previsao  float64 `json:"previsao"`
}

// MetaNoCard é uma meta do card metas (contrato MetaNoCard).
type MetaNoCard struct {
	ID        string  `json:"id"`
	Numero    int32   `json:"numero"`
	Nome      string  `json:"nome"`
	Cor       *string `json:"cor,omitempty"`
	Progresso float64 `json:"progresso"`
	Prazo     *string `json:"prazo,omitempty"`
}

// DadosCard é o dado de um card (contrato DadosCard); Tipo diz a forma (valor, serie, series, tarefas, sprint ou metas).
type DadosCard struct {
	Tipo       string            `json:"tipo"`
	Valor      *float64          `json:"valor,omitzero"`
	Unidade    string            `json:"unidade,omitempty"`
	Moeda      string            `json:"moeda,omitempty"`
	Total      *int64            `json:"total,omitzero"`
	Serie      []PontoSerie      `json:"serie,omitzero"`
	Series     []SerieCard       `json:"series,omitzero"`
	Tarefas    []ItemDaConsulta  `json:"tarefas,omitzero"`
	Sprints    []PontoSprintCard `json:"sprints,omitzero"`
	Velocidade *float64          `json:"velocidade,omitzero"`
	Metas      []MetaNoCard      `json:"metas,omitzero"`
}

// Formas do dado do card.
const (
	dadoValor   = "valor"
	dadoSerie   = "serie"
	dadoSeries  = "series"
	dadoTarefas = "tarefas"
	dadoSprint  = "sprint"
	dadoMetas   = "metas"
)

// consulta diz se o card busca dado na consulta-card (texto, link, resumo_ia e discussao não).
func (c CardPainel) consulta() bool {
	return c.Tipo != cardTexto && c.Tipo != cardLink && c.Tipo != cardResumoIA && c.Tipo != cardDiscussao
}

// camposDoTipo são os campos além de id, tipo, titulo, largura e altura que cada tipo aceita; o resto é 422.
var camposDoTipo = map[string]map[string]bool{
	cardContador:  conjunto("filtro"),
	cardCarga:     conjunto("filtro", "por"),
	cardLista:     conjunto("filtro", "ordenar", "limite"),
	cardCalculo:   conjunto("filtro", "operacao", "campo", "campoId"),
	cardGrafico:   conjunto("filtro", "forma", "por", "tempo"),
	cardTempo:     conjunto("filtro", "por", "periodo"),
	cardTexto:     conjunto("texto"),
	cardLink:      conjunto("url", "rotulo"),
	cardResumoIA:  conjunto(),
	cardSprint:    conjunto("pastaId", "modo"),
	cardMetas:     conjunto("metaIds"),
	cardDiscussao: conjunto(),
}

// preenchidos são os campos opcionais que o card traz, pelo nome do JSON.
func (c CardPainel) preenchidos() []string {
	var out []string
	add := func(nome string, tem bool) {
		if tem {
			out = append(out, nome)
		}
	}
	add("filtro", c.Filtro != nil)
	add("por", c.Por != "")
	add("ordenar", c.Ordenar != nil)
	add("limite", c.Limite != 0)
	add("operacao", c.Operacao != "")
	add("campo", c.Campo != "")
	add("campoId", c.CampoID != "")
	add("forma", c.Forma != "")
	add("tempo", c.Tempo != nil)
	add("periodo", c.Periodo != "")
	add("texto", c.Texto != "")
	add("url", c.URL != "")
	add("rotulo", c.Rotulo != "")
	add("pastaId", c.PastaID != "")
	add("modo", c.Modo != "")
	add("metaIds", c.MetaIDs != nil)
	return out
}
