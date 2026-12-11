package minutas

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

func TestJSONDoTexto(t *testing.T) {
	if got := jsonDoTexto("```json\n{\"recomendada\":\"x\"}\n```"); got != `{"recomendada":"x"}` {
		t.Fatalf("jsonDoTexto = %q", got)
	}
}

func TestMotivoConsenso(t *testing.T) {
	if motivoConsenso(nil) != "" {
		t.Fatal("sem erro deve vir vazio")
	}
	if motivoConsenso(ia.ErrIndisponivel) == "" || motivoConsenso(context.DeadlineExceeded) == "" {
		t.Fatal("falha precisa de motivo")
	}
}
