package contato

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrCursorInvalido é o cursor que não veio de uma página nossa.
var ErrCursorInvalido = errors.New("cursor invalido")

// Cursor marca a última linha entregue; a página seguinte começa depois dela.
type Cursor struct {
	Atividade time.Time
	ID        pgtype.UUID
}

func (c Cursor) codificar() string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.Atividade.UTC().Format(time.RFC3339Nano) + "|" + c.ID.String()))
}

func decodificarCursor(s string) (Cursor, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Cursor{}, ErrCursorInvalido
	}
	quando, id, ok := strings.Cut(string(b), "|")
	if !ok {
		return Cursor{}, ErrCursorInvalido
	}
	var c Cursor
	if c.Atividade, err = time.Parse(time.RFC3339Nano, quando); err != nil {
		return Cursor{}, ErrCursorInvalido
	}
	if err := c.ID.Scan(id); err != nil {
		return Cursor{}, ErrCursorInvalido
	}
	return c, nil
}
