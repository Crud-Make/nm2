package reuniaovenda

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Sem SONIOX_API_KEY a rota responde 503 antes de tocar no banco ou no Soniox.
func TestChaveSemSoniox(t *testing.T) {
	_, err := EmitirChaveTranscricao(t.Context(), nil, "", pgtype.UUID{}, pgtype.UUID{})
	if !errors.Is(err, ErrSemSoniox) {
		t.Fatalf("quero ErrSemSoniox, veio %v", err)
	}
}
