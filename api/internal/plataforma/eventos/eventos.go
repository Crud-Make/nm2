// Package eventos é o barramento entre módulos (spec 043): publica na transação de quem muda o estado e distribui aos assinantes.
package eventos

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrEventoInvalido é nome fora de entidade.fato.vN ou dado não permitido (cenário 12): o caso de uso volta atrás.
var ErrEventoInvalido = errors.New("evento inválido")

// Nome é o nome declarado de um evento (entidade.fato.vN), o mesmo do campo evento do x-agente no contrato.
type Nome string

var padraoNome = regexp.MustCompile(`^[a-z_]+\.[a-z_]+\.v[0-9]+$`)

// padraoEnum aceita só valor de enum (canal, tipo): minúsculas e sublinhado, nunca texto livre.
var padraoEnum = regexp.MustCompile(`^[a-z_]{1,40}$`)

// enums são as únicas chaves que não são id; o resto tem de terminar em Id e trazer um UUID.
var enums = map[string]bool{"canal": true, "tipo": true}

// Dados guarda só ids (chave terminada em Id, valor UUID) e enums da lista: texto livre, nome ou telefone não
// cabem por construção, e Validar recusa o resto (cenário 2). Mapa de string em vez de struct para cada módulo
// publicar os ids que tem sem mexer neste pacote.
type Dados map[string]string

// Evento é o fato publicado. Extra vai só em memória aos assinantes na transação (o corpo do webhook da spec 017):
// nunca é gravado em eventos nem logado.
type Evento struct {
	Nome  Nome
	Chave string
	Dados Dados
	Extra any
}

// Recebido é o evento como o assinante o vê.
type Recebido struct {
	TenantID pgtype.UUID
	ID       pgtype.UUID
	Nome     Nome
	Chave    string
	Dados    Dados
	CriadoEm time.Time
	Extra    any
}

// ID devolve o id guardado na chave, inválido se não houver.
func (d Dados) ID(chave string) pgtype.UUID {
	var id pgtype.UUID
	if err := id.Scan(d[chave]); err != nil {
		return pgtype.UUID{}
	}
	return id
}

// ComID põe o id na chave só se for válido (id opcional do fato).
func (d Dados) ComID(chave string, id pgtype.UUID) Dados {
	if id.Valid {
		d[chave] = id.String()
	}
	return d
}

func validar(e Evento) error {
	if !padraoNome.MatchString(string(e.Nome)) {
		return fmt.Errorf("%w: nome %q fora de entidade.fato.vN", ErrEventoInvalido, e.Nome)
	}
	if e.Chave == "" {
		return fmt.Errorf("%w: %s sem chave", ErrEventoInvalido, e.Nome)
	}
	for k, v := range e.Dados {
		if !dadoPermitido(k, v) {
			return fmt.Errorf("%w: %s com campo %q não permitido", ErrEventoInvalido, e.Nome, k)
		}
	}
	return nil
}

func dadoPermitido(chave, valor string) bool {
	if enums[chave] {
		return padraoEnum.MatchString(valor)
	}
	if len(chave) < 3 || chave[len(chave)-2:] != "Id" {
		return false
	}
	var id pgtype.UUID
	return id.Scan(valor) == nil
}

type chaveRegra struct{}

// PorRegra marca o contexto de quem executa ação de regra (anti-laço da spec 018); a marca atravessa os jobs.
func PorRegra(ctx context.Context) context.Context { return context.WithValue(ctx, chaveRegra{}, true) }

// CausadoPorRegra diz se o contexto vem de ação de regra.
func CausadoPorRegra(ctx context.Context) bool { v, _ := ctx.Value(chaveRegra{}).(bool); return v }
