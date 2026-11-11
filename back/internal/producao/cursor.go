package producao

import (
	"encoding/base64"
	"encoding/binary"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// tamanhoCursor: 8 bytes de microssegundos (precisão do Postgres) e 16 do uuid.
const tamanhoCursor = 8 + 16

func novoCursor(em time.Time, id pgtype.UUID) string {
	b := make([]byte, tamanhoCursor)
	binary.BigEndian.PutUint64(b, uint64(em.UnixMicro()))
	copy(b[8:], id.Bytes[:])
	return base64.RawURLEncoding.EncodeToString(b)
}

// posicao lê o cursor; vazio começa do topo (os dois nulos).
func posicao(cursor string) (pgtype.Timestamptz, pgtype.UUID, error) {
	if cursor == "" {
		return pgtype.Timestamptz{}, pgtype.UUID{}, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(b) != tamanhoCursor {
		return pgtype.Timestamptz{}, pgtype.UUID{}, ErrCursorInvalido
	}
	id := pgtype.UUID{Valid: true}
	copy(id.Bytes[:], b[8:])
	em := time.UnixMicro(int64(binary.BigEndian.Uint64(b))) //nolint:gosec // inverso do novoCursor
	return pgtype.Timestamptz{Time: em, Valid: true}, id, nil
}
