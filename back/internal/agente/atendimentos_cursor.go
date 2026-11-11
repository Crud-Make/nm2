package agente

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrCursorInvalido vira 400: cursor que não saiu desta API.
var ErrCursorInvalido = errors.New("cursor inválido")

// tamanhoCursor: 8 bytes de microssegundos (precisão do Postgres) e 16 do uuid.
const tamanhoCursor = 8 + 16

// novoCursor marca (iniciado_em, id) do último atendimento entregue, opaco para a tela.
func novoCursor(em time.Time, id pgtype.UUID) string {
	b := binary.BigEndian.AppendUint64(nil, uint64(em.UnixMicro()))
	return base64.RawURLEncoding.EncodeToString(append(b, id.Bytes[:]...))
}

// lerCursor devolve o corte da página; vazio = do topo (os dois nulos na query).
func lerCursor(c string) (pgtype.Timestamptz, pgtype.UUID, error) {
	if c == "" {
		return pgtype.Timestamptz{}, pgtype.UUID{}, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil || len(b) != tamanhoCursor {
		return pgtype.Timestamptz{}, pgtype.UUID{}, ErrCursorInvalido
	}
	em := time.UnixMicro(int64(binary.BigEndian.Uint64(b))) //nolint:gosec // inverso do novoCursor
	id := pgtype.UUID{Valid: true}
	copy(id.Bytes[:], b[8:])
	return pgtype.Timestamptz{Time: em, Valid: true}, id, nil
}
