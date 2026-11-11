package automacao

import (
	"net/http"
	"slices"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

// Catalogo espelha CatalogoAutomacao: o que a tela de montar regra oferece, montado dos registros do motor (spec
// 055-E3). Gatilho, condição ou ação nova aparece na tela sem mexer no front.
type Catalogo struct {
	Gatilhos  []GatilhoDoCatalogo  `json:"gatilhos"`
	Condicoes []CondicaoDoCatalogo `json:"condicoes"`
	Acoes     []AcaoDoCatalogo     `json:"acoes"`
	Fontes    []FonteDoCatalogo    `json:"fontes"`
}

// GatilhoDoCatalogo espelha GatilhoCatalogoAutomacao.
type GatilhoDoCatalogo struct {
	Chave     string   `json:"chave"`
	Rotulo    string   `json:"rotulo"`
	Alvo      string   `json:"alvo"`
	Condicoes []string `json:"condicoes"`
}

// CondicaoDoCatalogo espelha CondicaoCatalogoAutomacao.
type CondicaoDoCatalogo struct {
	Campo      string   `json:"campo"`
	Rotulo     string   `json:"rotulo"`
	Alvo       string   `json:"alvo"`
	Operadores []string `json:"operadores"`
	Valor      string   `json:"valor"`
}

// AcaoDoCatalogo espelha AcaoCatalogoAutomacao.
type AcaoDoCatalogo struct {
	Tipo   string            `json:"tipo"`
	Rotulo string            `json:"rotulo"`
	Alvo   string            `json:"alvo"`
	Campos []CampoDoCatalogo `json:"campos"`
}

// CampoDoCatalogo espelha CampoAcaoCatalogoAutomacao.
type CampoDoCatalogo struct {
	Nome        string `json:"nome"`
	Tipo        string `json:"tipo"`
	Obrigatorio bool   `json:"obrigatorio"`
}

// FonteDoCatalogo espelha FonteCatalogoAutomacao.
type FonteDoCatalogo struct {
	Chave  string `json:"chave"`
	Rotulo string `json:"rotulo"`
	Padrao bool   `json:"padrao"`
}

// MontarCatalogo lê os registros de gatilho, condição, ação e fonte, na ordem deles.
func MontarCatalogo() Catalogo {
	var c Catalogo
	for _, d := range gatilho.Definicoes() {
		c.Gatilhos = append(c.Gatilhos, GatilhoDoCatalogo{string(d.Gatilho), d.Rotulo, string(d.Alvo), d.Campos})
	}
	for _, d := range camposDeCondicao {
		c.Condicoes = append(c.Condicoes, CondicaoDoCatalogo{d.Campo, d.Rotulo, string(d.Alvo), slices.Clone(d.Operadores), d.Valor})
	}
	for _, d := range acao.Definicoes() {
		campos := make([]CampoDoCatalogo, len(d.Campos))
		for i, f := range d.Campos {
			campos[i] = CampoDoCatalogo(f)
		}
		c.Acoes = append(c.Acoes, AcaoDoCatalogo{d.Tipo, d.Rotulo, string(d.Alvo), campos})
	}
	for _, f := range fontes {
		c.Fontes = append(c.Fontes, FonteDoCatalogo(f))
	}
	return c
}

// catalogoHTTP não lê o banco: o catálogo é o mesmo para todo escritório.
func (m *Modulo) catalogoHTTP(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, MontarCatalogo())
}
