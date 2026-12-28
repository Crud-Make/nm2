package conhecimento

import (
	"context"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// Na última tentativa a fonte vira "falhou" mesmo com o prazo do job vencido; antes ficava "indexando" para sempre.
func TestIndexadorMarcaFalhouComPrazoVencido(t *testing.T) {
	b := novaBase(t)
	f, err := b.s.Criar(t.Context(), b.a, "FAQ", tipoFAQ, faqHonorarios)
	if err != nil {
		t.Fatal(err)
	}
	id := uuidDe(t, f.ID)
	vencido, cancelar := context.WithTimeout(t.Context(), 0)
	defer cancelar()
	job := &river.Job[IndexarArgs]{JobRow: &rivertype.JobRow{Attempt: tentativasIndexar, MaxAttempts: tentativasIndexar},
		Args: IndexarArgs{TenantID: b.a.TenantID.String(), FonteID: f.ID}}
	if err := NewIndexador(b.s).Work(vencido, job); err != nil {
		t.Errorf("a falha não foi gravada: %v", err)
	}
	if e := b.estado(t, b.a, id); e != estadoFalhou {
		t.Fatalf("estado = %s, quer %s", e, estadoFalhou)
	}
}
