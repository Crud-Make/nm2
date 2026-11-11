package agente

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

// Régua do cadastro do agente criado (spec 029, cenários 1 e 8; contrato, schema AgenteNovo).
const (
	maxCriados    = 20
	maxNomeAgente = 60
	maxAssunto    = 300
	minExemplos   = 3
	maxExemplos   = 10
	maxExemplo    = 500
)

var (
	// ErrLimiteDeAgentes é criar ou duplicar com 20 criados ativos: vira 409 (cenário 8).
	ErrLimiteDeAgentes = errors.New("limite de agentes do escritório")
	// ErrNomeEmUso é nome igual ao de outro criado ativo, sem diferença de maiúscula: vira 409.
	ErrNomeEmUso = errors.New("já existe um agente com esse nome")
)

// Cadastro é o que diz de que o agente trata: o roteador lê nome, assunto e exemplos para escolher (cenário 10).
type Cadastro struct {
	Nome     string
	Assunto  string
	Exemplos []string
}

// validado apara os textos e aplica a régua; o texto do erro é constante (vai no title).
func (c Cadastro) validado() (Cadastro, error) {
	c.Nome, c.Assunto = strings.TrimSpace(c.Nome), strings.TrimSpace(c.Assunto)
	if n := utf8.RuneCountInString(c.Nome); n < 1 || n > maxNomeAgente {
		return Cadastro{}, &ErroCampo{"nome", fmt.Sprintf("de 1 a %d caracteres", maxNomeAgente)}
	}
	if n := utf8.RuneCountInString(c.Assunto); n < 1 || n > maxAssunto {
		return Cadastro{}, &ErroCampo{"assunto", fmt.Sprintf("de 1 a %d caracteres", maxAssunto)}
	}
	if len(c.Exemplos) < minExemplos || len(c.Exemplos) > maxExemplos {
		return Cadastro{}, &ErroCampo{"exemplos", fmt.Sprintf("de %d a %d", minExemplos, maxExemplos)}
	}
	exemplos := make([]string, 0, len(c.Exemplos))
	for _, e := range c.Exemplos {
		e = strings.TrimSpace(e)
		if n := utf8.RuneCountInString(e); n < 1 || n > maxExemplo {
			return Cadastro{}, &ErroCampo{"exemplos", fmt.Sprintf("cada um de 1 a %d caracteres", maxExemplo)}
		}
		exemplos = append(exemplos, e)
	}
	c.Exemplos = exemplos
	return c, nil
}

// nomeEmUso traduz o único de nome entre os criados ativos; outro erro segue como veio.
func nomeEmUso(err error) error {
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23505" && pg.ConstraintName == indiceNomeUnico {
		return ErrNomeEmUso
	}
	return err
}
