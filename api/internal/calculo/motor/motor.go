// Package motor é a fronteira entre os motores de cálculo da spec 094 e quem os usa (rotas, Caco, exportação).
// Os tipos espelham os esquemas TipoDeCalculo, CampoDoCalculo e ResultadoCalculo de contrato/openapi.yaml; um motor
// é puro: recebe o formulário e um Leitor de séries e devolve o Resultado, sem banco e sem relógio próprio.
package motor

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// Nomes das séries em indices_economicos (spec 094, "Dados"); código SGS do Banco Central ao lado.
const (
	SerieINPC          = "inpc"                   // 188
	SerieSELIC         = "selic"                  // 4390, SELIC acumulada no mês, %
	SeriePoupanca      = "poupanca"               // 196 (spec 035; os juros da poupança saem de SerieMetaSELIC)
	SerieSalarioMinimo = "salario_minimo"         // 1619
	SerieIPCA          = "ipca"                   // 433
	SerieIPCA15        = "ipca15"                 // 7478
	SerieIPCAE         = "ipcae"                  // 10764 (mensal; igual ao IPCA-15 desde 2001)
	SerieTR            = "tr"                     // 7811
	SerieTaxaLegal     = "taxa_legal"             // 29543 (Res. CMN 5.171, com IPCA-15)
	SerieFatorSELICTL  = "fator_selic_taxa_legal" // 29541: fator da SELIC do mês anterior, no mês m
	SerieMetaSELIC     = "meta_selic"             // 432: meta vigente no dia 1º do mês, % a.a.
)

// Leitor entrega uma série de de até ate (AAAA-MM, inclusive) com o valor exato de cada mês. Mês ausente fica fora
// do mapa: o motor anota e devolve ErroDeIndices, nunca conta 0% (regra geral 4).
type Leitor interface {
	Serie(ctx context.Context, nome, de, ate string) (map[string]*big.Rat, error)
}

// Entrada é o que o motor recebe: o formulário cru (chaves do catálogo) e o dia de hoje, dado de fora.
type Entrada struct {
	Formulario json.RawMessage
	Hoje       time.Time
}

// Motor é um tipo de cálculo do catálogo.
type Motor interface {
	Tipo() TipoDeCalculo
	Calcular(ctx context.Context, e Entrada, l Leitor) (Resultado, error)
}

// TipoDeCalculo é o item do catálogo (esquema TipoDeCalculo).
type TipoDeCalculo struct {
	Tipo         string  `json:"tipo"`
	Nome         string  `json:"nome"`
	Area         string  `json:"area"`
	VersaoRegras string  `json:"versaoRegras"`
	Situacao     string  `json:"situacao"`
	Grupos       []Grupo `json:"grupos"`
}

// Grupo junta os campos de uma parte do formulário: processo, parametros, lancamentos, criterios ou observacoes.
type Grupo struct {
	Chave  string  `json:"chave"`
	Titulo string  `json:"titulo"`
	Campos []Campo `json:"campos"`
}

// Campo é o esquema CampoDoCalculo.
type Campo struct {
	Chave       string    `json:"chave"`
	Rotulo      string    `json:"rotulo"`
	Tipo        string    `json:"tipo"`
	Obrigatorio bool      `json:"obrigatorio"`
	Padrao      any       `json:"padrao,omitempty"`
	Opcoes      []Opcao   `json:"opcoes,omitempty"`
	Ajuda       string    `json:"ajuda,omitempty"`
	Fonte       string    `json:"fonte,omitempty"`
	Condicao    *Condicao `json:"condicao,omitempty"`
	Minimo      string    `json:"minimo,omitempty"`
	Maximo      string    `json:"maximo,omitempty"`
	MaxItens    int       `json:"maxItens,omitempty"`
	Itens       []Campo   `json:"itens,omitempty"`
}

// Opcao é um valor possível de um campo do tipo opcao.
type Opcao struct {
	Valor  string `json:"valor"`
	Rotulo string `json:"rotulo"`
	Fonte  string `json:"fonte,omitempty"`
}

// Condicao: o campo só vale quando Campo tem um dos Valores (cenário 5).
type Condicao struct {
	Campo   string   `json:"campo"`
	Valores []string `json:"valores"`
}

// Tipos de valor de célula e de resumo (esquema TipoDeValorDoCalculo).
const (
	ValorTexto      = "texto"
	ValorMoeda      = "moeda"
	ValorPercentual = "percentual"
	ValorFator      = "fator"
	ValorData       = "data"
	ValorMes        = "mes"
	ValorInteiro    = "inteiro"
	ValorDias       = "dias"
)

// Marcas de linha.
const (
	MarcaNormal    = "normal"
	MarcaPrescrita = "prescrita"
	MarcaSubtotal  = "subtotal"
	MarcaTotal     = "total"
)

// Resultado é o esquema ResultadoCalculo: tudo o que a tela e os arquivos mostram, com valores em texto exato.
type Resultado struct {
	Tipo         string     `json:"tipo"`
	VersaoRegras string     `json:"versaoRegras"`
	Titulo       string     `json:"titulo"`
	DataBase     string     `json:"dataBase"`
	Situacao     string     `json:"situacao"`
	Resumo       []Item     `json:"resumo"`
	Tabelas      []Tabela   `json:"tabelas"`
	Criterios    []Criterio `json:"criterios"`
	Indices      []Indice   `json:"indices"`
	Avisos       []string   `json:"avisos"`
	Fundamentos  []string   `json:"fundamentos"`
}

// Item é uma linha do resumo.
type Item struct {
	Chave    string `json:"chave"`
	Rotulo   string `json:"rotulo"`
	Valor    string `json:"valor"`
	Tipo     string `json:"tipo"`
	Destaque bool   `json:"destaque,omitempty"`
}

// Tabela é um quadro do resultado (ex.: parcelas mês a mês).
type Tabela struct {
	Chave   string             `json:"chave"`
	Titulo  string             `json:"titulo"`
	Colunas []Coluna           `json:"colunas"`
	Linhas  []Linha            `json:"linhas"`
	Totais  map[string]*string `json:"totais,omitempty"`
}

// Coluna de uma tabela; Somar pede total (no Excel, fórmula de soma).
type Coluna struct {
	Chave  string `json:"chave"`
	Rotulo string `json:"rotulo"`
	Tipo   string `json:"tipo"`
	Somar  bool   `json:"somar,omitempty"`
}

// Linha de uma tabela: valor por chave de coluna (nulo = célula vazia).
type Linha struct {
	Valores map[string]*string `json:"valores"`
	Marca   string             `json:"marca,omitempty"`
}

// Criterio é uma linha do quadro "Critérios adotados" (regra geral 5).
type Criterio struct {
	Chave            string `json:"chave"`
	Rotulo           string `json:"rotulo"`
	Escolha          string `json:"escolha"`
	Fonte            string `json:"fonte"`
	Padrao           bool   `json:"padrao"`
	PorForcaDoTitulo bool   `json:"porForcaDoTitulo,omitempty"`
}

// Indice é uma série usada, com os valores mês a mês.
type Indice struct {
	Serie   string       `json:"serie"`
	Nome    string       `json:"nome"`
	Codigo  string       `json:"codigo,omitempty"`
	Fonte   string       `json:"fonte"`
	Valores []ValorDoMes `json:"valores"`
}

// ValorDoMes é o valor de uma série num mês AAAA-MM.
type ValorDoMes struct {
	Mes   string `json:"mes"`
	Valor string `json:"valor"`
}

// ErroDeCampo é o 422 com o campo (cenário 4); em lista, Campo é "chave[i].subchave".
type ErroDeCampo struct {
	Campo  string
	Motivo string
}

func (e *ErroDeCampo) Error() string { return e.Campo + ": " + e.Motivo }

// Faltando são os meses AAAA-MM sem valor de uma série.
type Faltando struct {
	Serie string   `json:"serie"`
	Meses []string `json:"meses"`
}

// ErroDeIndices é o 422 de mês sem índice (regra geral 4, cenário 38).
type ErroDeIndices struct {
	Faltando []Faltando
}

func (e *ErroDeIndices) Error() string {
	partes := make([]string, 0, len(e.Faltando))
	for _, f := range e.Faltando {
		partes = append(partes, fmt.Sprintf("%s %s", f.Serie, strings.Join(f.Meses, ",")))
	}
	return "índices faltando: " + strings.Join(partes, "; ")
}

// Texto devolve o ponteiro de um texto, para célula de tabela.
func Texto(s string) *string { return &s }
