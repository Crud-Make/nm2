package historico

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
)

// A data de validação é metadado de versão da base: vai ao admin e à equipe; o sha256 só ao admin.
func TestResumoValidadaEmPorPapel(t *testing.T) {
	validada := time.Date(2026, 12, 20, 13, 0, 0, 0, time.UTC)
	f := db.FotografiaHistorica{Sha256: strings.Repeat("ab", 32), Estado: "validada", Referencia: true,
		ValidadaEm: pgtype.Timestamptz{Time: validada, Valid: true}}
	for _, caso := range []struct {
		nome  string
		admin bool
	}{{"admin", true}, {"atendente", false}} {
		t.Run(caso.nome, func(t *testing.T) {
			r := resumo(f, caso.admin)
			if r.ValidadaEm == nil || !r.ValidadaEm.Equal(validada) {
				t.Fatalf("validadaEm = %v, quer %v", r.ValidadaEm, validada)
			}
			if (r.Sha256 != "") != caso.admin {
				t.Fatalf("sha256 = %q com admin=%v", r.Sha256, caso.admin)
			}
			j, _ := json.Marshal(r)
			if !strings.Contains(string(j), `"validadaEm":"2026-12-20T13:00:00Z"`) {
				t.Fatalf("json sem validadaEm: %s", j)
			}
		})
	}
}

// Fotografia carregada e não validada: sem a data.
func TestResumoSemValidacao(t *testing.T) {
	r := resumo(db.FotografiaHistorica{Estado: "carregada"}, true)
	if j, _ := json.Marshal(r); r.ValidadaEm != nil || strings.Contains(string(j), "validadaEm") {
		t.Fatalf("fotografia não validada com validadaEm: %s", j)
	}
}
