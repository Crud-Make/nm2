package agente

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestCursorDosAtendimentos(t *testing.T) {
	em := time.Now().Truncate(time.Microsecond)
	id := pgtype.UUID{Bytes: [16]byte{1, 2, 3}, Valid: true}
	gotEm, gotID, err := lerCursor(novoCursor(em, id))
	if err != nil || !gotEm.Time.Equal(em) || gotID != id {
		t.Errorf("ida e volta = %v %v %v, quero %v %v", gotEm.Time, gotID, err, em, id)
	}
	if gotEm, gotID, err := lerCursor(""); err != nil || gotEm.Valid || gotID.Valid {
		t.Errorf("sem cursor = %v %v %v, quero os dois nulos", gotEm, gotID, err)
	}
	for _, c := range []string{"xx", "AAAA", novoCursor(em, id) + "A"} {
		if _, _, err := lerCursor(c); !errors.Is(err, ErrCursorInvalido) {
			t.Errorf("lerCursor(%q) = %v, quero ErrCursorInvalido", c, err)
		}
	}
}
