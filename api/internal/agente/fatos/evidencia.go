package fatos

import "time"

// Tipos de evidência.
const (
	TipoContagem    = "contagem"
	TipoLista       = "lista"
	TipoValores     = "valores"
	TipoRecusa      = "recusa"
	TipoAmbiguidade = "ambiguidade"
	TipoRastreio    = "rastreio"
	TipoReconcilia  = "reconciliacao"
)

// Estados de um campo: o formatador nunca adivinha se um campo é vazio.
const (
	EstadoPreenchido   = "preenchido"
	EstadoNulo         = "nulo"
	EstadoListaVazia   = "lista_vazia"
	EstadoTextoNaoData = "texto_nao_data"
	EstadoInexistente  = "inexistente"
	EstadoNaoRetornado = "nao_retornado"
)

// Classes de lacuna e de recusa.
const (
	LacunaCampoInexistente = "campo_inexistente"
	LacunaCampoVazio       = "campo_vazio"
	LacunaNaoLocalizado    = "registro_nao_localizado"
	LacunaValorInexistente = "valor_inexistente"

	RecusaSemPermissao  = "sem_permissao"
	RecusaSemInformacao = "sem_informacao"
	RecusaFalhaTecnica  = "falha_tecnica"
	RecusaDesligada     = "desligada"
)

// Evidencia é o que uma chamada de ferramenta devolveu, já filtrado pela permissão do módulo dono. Não carrega
// tenant: o tenant vem da identidade, e nenhum fato o exibe.
type Evidencia struct {
	N           int // o [n] do rodapé, na ordem das chamadas, a partir de 1
	Tipo        string
	Dominio     string // registros; no futuro juridico, comercial, financeiro, atendimento, gestao
	Entidade    string
	Ferramenta  string
	Base        string // chave da base no vocabulário do domínio (registros: historico, atual)
	Filtros     []Filtro
	Agrupamento string // dimensão do agrupamento, "" sem agrupamento
	Total       *int   // nil quando o tipo não conta
	Grupos      []Grupo
	MultiValor  bool // uma entidade conta em mais de um grupo
	Itens       []Item
	Valores     []Dimensao // TipoValores: só nomes, nunca contagem
	Fotografia  *Fotografia
	Assinatura  string
	Lacunas     []Lacuna
	Recusa      *Recusa
	Candidatos  []string // TipoAmbiguidade: só valores que a pessoa pode ver
	Avisos      []string // frases fixas do módulo (ex.: pendente de validação)
}

// Filtro é um filtro como o módulo o aplicou: a dimensão e os valores resolvidos, exibíveis.
type Filtro struct {
	Dimensao string
	Valores  []string
}

// Grupo é uma linha de uma contagem agrupada. Especial marca o grupo da lacuna (nulo, lista_vazia, texto_nao_data).
type Grupo struct {
	Rotulo   string
	Total    int
	Especial string
	IDs      []string
}

// Item é um registro devolvido. Titulo é dado da origem, não confiável: sai sempre entre aspas e escapado.
type Item struct {
	ID     string
	Titulo *string
	Campos map[string]Campo
}

// Campo é um valor com o estado dele.
type Campo struct {
	Estado   string
	Texto    *string    // preenchido ou texto_nao_data, como veio
	Lista    []string   // responsáveis, etiquetas
	Instante *time.Time // data lida
	ComHora  bool
}

// Dimensao são os nomes de uma dimensão devolvidos por uma ferramenta de valores.
type Dimensao struct {
	Nome    string
	Valores []string
}

// Fotografia identifica a fotografia histórica. Sha256 só vai para o admin; ValidadaEm não é a data de corte.
type Fotografia struct {
	ID         string
	Sha256     string
	ValidadaEm *time.Time
}

// Lacuna é uma ausência que o módulo provou: a única origem possível de uma frase de ausência.
type Lacuna struct {
	Classe string
	Campo  string
	ID     string
	Valor  string // valor_inexistente: o valor pedido, já ecoável pelo módulo
}

// Recusa é a parte recusada de um pedido, com a frase fixa do domínio.
type Recusa struct {
	Classe   string
	Escopo   string // ex.: "base atual", "rastreio da fotografia"
	Frase    string
	PorPapel bool // recusa por papel (rastreio, reconciliação): vence o pedido inteiro, sem fato de outra parte
}
