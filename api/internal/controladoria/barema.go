package controladoria

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Títulos do barema que a tela mostra (spec 031-C).
const (
	tituloModeloInvalido      = "Modelo de barema inválido: nome, área e itens"
	tituloModeloNaoEncontrado = "Modelo de barema não encontrado"
	tituloItemNaoEncontrado   = "Item do barema não encontrado"
	tituloStatusItemInvalido  = "Status do item inválido: pendente ou recebido"
)

// Limites do corpo dos modelos, os mesmos do contrato.
const (
	maxItensModelo = 50
	maxRotulo      = 200
	maxNomeModelo  = 120
	corpoMaxModelo = 16384
	corpoMaxBarema = 256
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

// conferir limpa o corpo e diz se ele cabe no contrato e nos CHECK da 0092.
func (c *corpoModelo) conferir() bool {
	c.Nome, c.TipoDemanda = strings.TrimSpace(c.Nome), strings.TrimSpace(c.TipoDemanda)
	if c.Nome == "" || utf8.RuneCountInString(c.Nome) > maxNomeModelo || utf8.RuneCountInString(c.TipoDemanda) > maxNomeModelo ||
		(c.Area != "" && !areas[c.Area]) || len(c.Itens) > maxItensModelo {
		return false
	}
	for i, r := range c.Itens {
		c.Itens[i] = strings.TrimSpace(r)
		if c.Itens[i] == "" || utf8.RuneCountInString(c.Itens[i]) > maxRotulo {
			return false
		}
	}
	if c.Itens == nil {
		c.Itens = []string{}
	}
	return true
}

// ItemBarema é o schema ItemBarema do contrato.
type ItemBarema struct {
	ID            string       `json:"id"`
	ModeloID      string       `json:"modeloId,omitempty"`
	ModeloNome    string       `json:"modeloNome"`
	Rotulo        string       `json:"rotulo"`
	Status        string       `json:"status"`
	AnexoID       string       `json:"anexoId,omitempty"`
	AtualizadoPor *Responsavel `json:"atualizadoPor,omitempty"`
	AtualizadoEm  string       `json:"atualizadoEm"`
}

// Barema é o barema da pasta; o percentual da tela é Recebidos ÷ Total (cenário 28).
type Barema struct {
	Itens     []ItemBarema `json:"itens"`
	Recebidos int          `json:"recebidos"`
	Total     int          `json:"total"`
}

func idOuVazio(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	return u.String()
}

// Status do item do barema (CHECK da 0092).
const (
	statusPendente = "pendente"
	statusRecebido = "recebido"
)

// naoEncontrada traduz a pasta que não voltou do banco em ErrClienteNaoEncontrado.
func naoEncontrada(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrClienteNaoEncontrado
	}
	return fmt.Errorf("buscar cliente: %w", err)
}
