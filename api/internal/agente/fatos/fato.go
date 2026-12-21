package fatos

// Fato é uma afirmação factual escrita pelo código, ligada a uma evidência: cada fato é rastreável ao [n] dela.
type Fato struct {
	Fonte int    // Evidencia.N
	Tipo  string // contagem, grupos, lista, campo, responsavel, prazo, data, texto_nao_data, ausencia, recusa, ambiguidade, valores
	Texto string
}

// Resposta é o que o modelo devolve pela ferramenta interna responder: decide o que mostrar, nunca escreve o fato.
type Resposta struct {
	Ato           string   // responder, esclarecer, recusar
	Fontes        []int    // os [n] que entram, na ordem
	Campos        []string // os campos pedidos dos itens
	Candidatos    []string // só no ato esclarecer
	Acervo        bool     // o pedido envolve conteúdo de documento: liga só o aviso fixo do domínio, nunca um fato
	Interpretacao *Interpretacao
}

// Interpretacao é a leitura ou a sugestão que o modelo escolhe; o texto é do código, a partir da evidência Fonte.
type Interpretacao struct {
	Modelo   string // Modelo*
	Fonte    int    // o [n] da evidência que a sustenta; tem de estar entre as Fontes da resposta
	Registro string // ID do item (modelos de item)
	Campo    string // chave do campo no Vocabulario (modelos de item)
}

// Atos.
const (
	AtoResponder  = "responder"
	AtoEsclarecer = "esclarecer"
	AtoRecusar    = "recusar"
)

// Modelos de interpretação: neutros de domínio; um domínio novo ganha modelos nesta mesma tabela.
const (
	ModeloConcentracao    = "concentracao"     // Leitura
	ModeloEquilibrio      = "equilibrio"       // Leitura
	ModeloRedistribuir    = "redistribuir"     // Sugestão
	ModeloPreencherCampo  = "preencher_campo"  // Sugestão
	ModeloAcompanharPrazo = "acompanhar_prazo" // Sugestão
)

// Anotacao registra o que o código descartou ou decidiu na composição (auditoria, sem dado pessoal).
type Anotacao struct {
	Motivo  string // ex.: fonte_inexistente, candidato_inventado, interpretacao_removida, recusa_nao_escolhida
	Detalhe string
}

// Vocabulario é o que um domínio pluga no núcleo: como nomear entidade, bases, dimensões e campos em pt-BR.
type Vocabulario struct {
	Dominio   string
	Entidade  Nome              // ex.: tarefa / tarefas
	Bases     map[string]string // chave da base → como se diz ("na fotografia histórica", "na base atual")
	Dimensoes map[string]Nome   // chave do filtro → "lista"/"listas"
	Campos    map[string]Nome   // chave do campo → "prazo"/"prazos"
	Feminino  map[string]bool   // concordância de entidade, dimensão ou campo
	// NomesBase: chave da base → nome curto ("base atual"), o do rodapé e o do fim da ausência; sem ele, "base <chave>".
	NomesBase map[string]string
	// Origem: de onde vêm os registros, na frase fixa de campo inexistente ("do ClickUp"); vazia, a frase termina antes.
	Origem string
	// Prazos: chaves dos campos de data que são prazo (fato tipo prazo); fora delas, a data é fato tipo data.
	Prazos map[string]bool
	// Pessoas: chaves dos campos de lista que nomeiam pessoas (fato tipo responsavel); fora delas, fato tipo lista_campo.
	Pessoas map[string]bool
}

// Nome é a forma singular e plural de um termo do vocabulário.
type Nome struct {
	Singular string
	Plural   string
}
