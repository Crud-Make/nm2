package processo

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrCursorInvalido vira 400 na rota: cursor que não saiu desta API.
var ErrCursorInvalido = errors.New("cursor inválido")

// tamanhoCursor: 8 bytes de microssegundos (precisão do Postgres) e 16 do uuid.
const tamanhoCursor = 8 + 16

func novoCursor(em time.Time, id pgtype.UUID) string {
	b := make([]byte, tamanhoCursor)
	binary.BigEndian.PutUint64(b, uint64(em.UnixMicro()))
	copy(b[8:], id.Bytes[:])
	return base64.RawURLEncoding.EncodeToString(b)
}

// posicao é o corte da ordem decrescente; cursor vazio começa do topo com ('infinity', uuid máximo).
func posicao(cursor string) (pgtype.Timestamptz, pgtype.UUID, error) {
	id := pgtype.UUID{Valid: true}
	if cursor == "" {
		for i := range id.Bytes {
			id.Bytes[i] = math.MaxUint8
		}
		return pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true}, id, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(b) != tamanhoCursor {
		return pgtype.Timestamptz{}, pgtype.UUID{}, ErrCursorInvalido
	}
	copy(id.Bytes[:], b[8:])
	em := time.UnixMicro(int64(binary.BigEndian.Uint64(b))) //nolint:gosec // inverso do novoCursor
	return pgtype.Timestamptz{Time: em, Valid: true}, id, nil
}
