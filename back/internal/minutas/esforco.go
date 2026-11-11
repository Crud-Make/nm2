package minutas

import (
	"slices"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Opções do pedido (spec 056, itens 7, 8 e 9), como no contrato; vazio no corpo vira o padrão.
const (
	EsforcoRapido      = "rapido"
	EsforcoEquilibrado = "equilibrado"
	EsforcoProfundo    = "profundo"

	TamanhoCurto = "curto"
	TamanhoLongo = "longo"

	PlanejamentoInstantanea = "instantanea"
	PlanejamentoPlanejada   = "planejada"
)

// EstadoAguardandoRoteiro é a Planejada parada no roteiro, esperando o advogado aprovar (item 9).
const EstadoAguardandoRoteiro = "aguardando_roteiro"

// maxTokensRedacaoProfunda é o teto de saída da redação no Profundo (056-A1); as outras etapas não mudam.
const maxTokensRedacaoProfunda = 32000

// perfil é o modelo e o esforço que o esforço pedido escolhe, e o teto da redação.
type perfil struct {
	modelo, esforco string
	maxRedacao      int
}

// perfis segue o 056-A1: no Sonnet 5.5 e no Haiku 5.5 o raciocínio é adaptativo; a profundidade é o effort.
var perfis = map[string]perfil{
	EsforcoRapido:      {modelo: ia.ModeloRapido, esforco: ia.EsforcoBaixo, maxRedacao: maxTokensMinuta},
	EsforcoEquilibrado: {modelo: ia.ModeloConversa, esforco: ia.EsforcoMedio, maxRedacao: maxTokensMinuta},
	EsforcoProfundo:    {modelo: ia.ModeloConversa, esforco: ia.EsforcoAlto, maxRedacao: maxTokensRedacaoProfunda},
}

// perfilDe devolve o perfil do esforço; valor fora da lista (linha antiga) cai no Equilibrado.
func perfilDe(esforco string) perfil {
	if p, ok := perfis[esforco]; ok {
		return p
	}
	return perfis[EsforcoEquilibrado]
}

// instrucaoTamanho é a regra de extensão da redação (item 8).
func instrucaoTamanho(tamanho string) string {
	if tamanho == TamanhoCurto {
		return "- Extensão: curta e direta. Vá ao ponto em cada seção, sem repetir argumento, mas sem cortar nenhuma tese nem pedido."
	}
	return "- Extensão: desenvolvida. Fundamente cada tese com os fatos do caso e desenvolva os argumentos em parágrafos completos."
}

// opcoes são o esforço, o tamanho e o planejamento de um pedido.
type opcoes struct {
	esforco, tamanho, planejamento string
}

// comPadroes preenche o que veio vazio com o padrão do contrato.
func (o opcoes) comPadroes() opcoes {
	if o.esforco == "" {
		o.esforco = EsforcoEquilibrado
	}
	if o.tamanho == "" {
		o.tamanho = TamanhoLongo
	}
	if o.planejamento == "" {
		o.planejamento = PlanejamentoInstantanea
	}
	return o
}

// validas confere as três contra as listas do contrato (já com os padrões).
func (o opcoes) validas() bool {
	return slices.Contains([]string{EsforcoRapido, EsforcoEquilibrado, EsforcoProfundo}, o.esforco) &&
		slices.Contains([]string{TamanhoCurto, TamanhoLongo}, o.tamanho) &&
		slices.Contains([]string{PlanejamentoInstantanea, PlanejamentoPlanejada}, o.planejamento)
}
