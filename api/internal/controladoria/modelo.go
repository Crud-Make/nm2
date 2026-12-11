package controladoria

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Títulos dos modelos do barema que a tela mostra (spec 031-C).
const (
	tituloModeloInvalido      = "Modelo de barema inválido: nome, área e itens"
	tituloModeloNaoEncontrado = "Modelo de barema não encontrado"
)

// Limites do corpo dos modelos, os mesmos do contrato.
const (
	maxItensModelo = 50
	maxRotulo      = 200
	maxNomeModelo  = 120
	corpoMaxModelo = 16384
)

// ErrModeloNaoEncontrado vira 404: inexistente ou de outro escritório.
var ErrModeloNaoEncontrado = errors.New("modelo de barema não encontrado")

// ModeloBarema é o schema ModeloBarema do contrato: os itens são os rótulos em ordem.
type ModeloBarema struct {
	ID          string   `json:"id"`
	Nome        string   `json:"nome"`
	Area        string   `json:"area,omitempty"`
	TipoDemanda string   `json:"tipoDemanda,omitempty"`
	Base        bool     `json:"base"`
	Itens       []string `json:"itens"`
}

// corpoModelo é o corpo do POST e do PATCH: o PATCH troca o modelo inteiro, itens inclusive.
type corpoModelo struct {
	Nome        string   `json:"nome"`
	Area        string   `json:"area"`
	TipoDemanda string   `json:"tipoDemanda"`
	Itens       []string `json:"itens"`
}

// conferir limpa o corpo e diz se ele cabe no contrato; a área ligada na lista, CriarModelo e EditarModelo conferem.
func (c *corpoModelo) conferir() bool {
	c.Nome, c.TipoDemanda = strings.TrimSpace(c.Nome), strings.TrimSpace(c.TipoDemanda)
	if c.Nome == "" || utf8.RuneCountInString(c.Nome) > maxNomeModelo || utf8.RuneCountInString(c.TipoDemanda) > maxNomeModelo ||
		(c.Area != "" && !areaFormato(c.Area)) || c.Itens == nil || len(c.Itens) > maxItensModelo {
		return false
	}
	for i, r := range c.Itens {
		c.Itens[i] = strings.TrimSpace(r)
		if c.Itens[i] == "" || utf8.RuneCountInString(c.Itens[i]) > maxRotulo {
			return false
		}
	}
	return true
}

func (c corpoModelo) modelo(id pgtype.UUID, base bool) ModeloBarema {
	return ModeloBarema{ID: id.String(), Nome: c.Nome, Area: c.Area, TipoDemanda: c.TipoDemanda, Base: base, Itens: c.Itens}
}

// lerModelo lê e confere a Idempotency-Key e o corpo; false já respondeu 400 ou 413.
func lerModelo(w http.ResponseWriter, r *http.Request) (corpoModelo, string, bool) {
	var c corpoModelo
	chave := r.Header.Get("Idempotency-Key")
	if chave != "" {
		var u pgtype.UUID
		if u.Scan(chave) != nil {
			sessao.Problema(w, http.StatusBadRequest, tituloChaveInvalida)
			return c, "", false
		}
		chave = u.String()
	}
	if err := lerCorpo(r, &c); err != nil {
		recusarCorpo(w, err, tituloModeloInvalido)
		return c, "", false
	}
	if !c.conferir() {
		sessao.Problema(w, http.StatusBadRequest, tituloModeloInvalido)
		return c, "", false
	}
	return c, chave, true
}
