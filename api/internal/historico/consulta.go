package historico

import "time"

// Bases e entidade aceitas pela consulta (contrato: ConsultaRegistros).
const (
	BaseHistorico     = "historico"
	BaseAtual         = "atual"
	EntidadeTarefa    = "clickup_tarefa"
	tamanhoPadrao     = 50
	avisoPendente     = "registros pendentes de validação operacional"
	avisoNaoReproduz  = "base atual: não reproduzível com o tempo"
	limiteCandidatos  = 20
	limiteValoresTxt  = 20
	limiteIDs         = 100
	limiteTextoFiltro = 200
)

// Consulta é o pedido de contagem ou lista (contrato: ConsultaRegistros; ordenar, cursor e tamanho só na lista).
type Consulta struct {
	Entidade     string  `json:"entidade"`
	Base         string  `json:"base,omitempty"`
	FotografiaID string  `json:"fotografiaId,omitempty"`
	Filtros      Filtros `json:"filtros"`
	AgruparPor   string  `json:"agruparPor,omitempty"`
	Ordenar      string  `json:"ordenar,omitempty"`
	Cursor       string  `json:"cursor,omitempty"`
	Tamanho      int     `json:"tamanho,omitempty"`
}

// Filtros são os filtros pedidos, com os nomes como a pessoa escreveu.
type Filtros struct {
	Espacos              []string   `json:"espacos,omitempty"`
	Pastas               []string   `json:"pastas,omitempty"`
	Listas               []string   `json:"listas,omitempty"`
	Status               []string   `json:"status,omitempty"`
	Prioridades          []string   `json:"prioridades,omitempty"`
	Responsaveis         []string   `json:"responsaveis,omitempty"`
	SituacaoResponsaveis []string   `json:"situacaoResponsaveis,omitempty"`
	SituacaoPrazo        []string   `json:"situacaoPrazo,omitempty"`
	Prazo                *Intervalo `json:"prazo,omitempty"`
	Inicio               *Intervalo `json:"inicio,omitempty"`
	Arquivada            []string   `json:"arquivada,omitempty"`
	ValidacaoOperacional []string   `json:"validacaoOperacional,omitempty"`
	IDs                  []string   `json:"ids,omitempty"`
}

// Intervalo é um período em datas AAAA-MM-DD, as duas pontas inclusive, no fuso de Brasília.
type Intervalo struct {
	De  string `json:"de,omitempty"`
	Ate string `json:"ate,omitempty"`
}

// Contagem é a resposta de Contar (contrato: ContagemRegistros).
type Contagem struct {
	Total            int                   `json:"total"`
	Grupos           []Grupo               `json:"grupos,omitempty"`
	MultiValor       bool                  `json:"multiValor,omitempty"`
	Base             string                `json:"base"`
	Fotografia       *FotografiaDaConsulta `json:"fotografia,omitempty"`
	Assinatura       string                `json:"assinatura"`
	FiltrosAplicados map[string]any        `json:"filtrosAplicados"`
	Avisos           []string              `json:"avisos"`
}

// Grupo é uma linha do agrupamento; chave nula é a lacuna (nulo, lista vazia, sem data), dita no rótulo.
type Grupo struct {
	Chave  *string `json:"chave"`
	Rotulo string  `json:"rotulo"`
	Total  int     `json:"total"`
}

// Pagina é a resposta de Listar (contrato: PaginaRegistros).
type Pagina struct {
	Itens         []ItemRegistro        `json:"itens"`
	Total         int                   `json:"total"`
	ProximoCursor string                `json:"proximoCursor,omitempty"`
	Base          string                `json:"base"`
	Fotografia    *FotografiaDaConsulta `json:"fotografia,omitempty"`
	Assinatura    string                `json:"assinatura"`
	Avisos        []string              `json:"avisos"`
}

// FotografiaDaConsulta identifica a fotografia que respondeu (contrato: FotografiaResumo).
type FotografiaDaConsulta struct {
	ID             string  `json:"id"`
	Sha256         string  `json:"sha256,omitempty"` // só para o admin: é o hash do arquivo original inteiro
	DriveArquivoID *string `json:"driveArquivoId"`
	Estado         string  `json:"estado"`
	Referencia     bool    `json:"referencia"`
	// ValidadaEm é a data da validação da fotografia, não a data de corte dos dados (spec 094, etapa B).
	ValidadaEm *time.Time `json:"validadaEm,omitempty"`
}

// ItemRegistro é um registro como veio na cópia sanitizada, com a origem (contrato: RegistroHistorico).
type ItemRegistro struct {
	IDExterno            string        `json:"idExterno"`
	Titulo               *string       `json:"titulo"`
	Espaco               *string       `json:"espaco"`
	Pasta                *string       `json:"pasta"`
	Lista                *string       `json:"lista"`
	StatusHistorico      *string       `json:"statusHistorico"`
	PrioridadeHistorica  *string       `json:"prioridadeHistorica"`
	InicioTexto          *string       `json:"inicioTexto"`
	InicioEm             *time.Time    `json:"inicioEm"`
	PrazoTexto           *string       `json:"prazoTexto"`
	PrazoEm              *time.Time    `json:"prazoEm"`
	ArquivadaHistorico   *string       `json:"arquivadaHistorico"`
	Responsaveis         []string      `json:"responsaveis"`
	ValidacaoOperacional *string       `json:"validacaoOperacional"`
	LinkOriginal         *string       `json:"linkOriginal"`
	FonteOrigem          *string       `json:"fonteOrigem"`
	Linha                int           `json:"linha"`
	HashLinha            string        `json:"hashLinha"`
	CamposAusentes       []string      `json:"camposAusentes"`
	TarefaNm             *string       `json:"tarefaNm"`
	FontesAcervo         []FonteDoItem `json:"fontesAcervo,omitempty"`
}

// FonteDoItem é uma fonte do acervo com o mesmo tarefa_id que a pessoa pode ver.
type FonteDoItem struct {
	Nome    string `json:"nome"`
	Caminho string `json:"caminho,omitempty"`
}

// Valores são os valores existentes de cada filtro, só do conjunto permitido (contrato: ValoresDosFiltros).
type Valores struct {
	Dimensoes map[string][]ValorContado `json:"dimensoes"`
}

// ValorContado é um valor de filtro (nulo é a lacuna) e quantos registros o têm.
type ValorContado struct {
	Valor *string `json:"valor"`
	Total int     `json:"total"`
}
