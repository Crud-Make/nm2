package orquestrador

import (
	"errors"
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente"
)

// Spec 092: com o Caco suspenso o chat responde o texto fixo sem chamar o modelo e o cartão não pode ser aceito.
func TestInterno_CacoSuspensoBloqueiaChatEAceite(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	if _, err := a.pool.Exec(t.Context(), `INSERT INTO caco_config (tenant_id, suspenso_em) VALUES ($1, now())`, e.tenant); err != nil {
		t.Fatal(err)
	}
	chamadas := len(a.modelo.Pedidos())

	if _, err := a.n.AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{}); !errors.Is(err, ErrCacoSuspenso) {
		t.Fatalf("aceitar = %v, quer ErrCacoSuspenso", err)
	}
	a.falar(t, &e, "e o prazo de amanhã?")
	if got := a.respostas(t, e); !slices.Contains(got, agente.TextoCacoSuspenso) || len(a.modelo.Pedidos()) != chamadas {
		t.Fatalf("respostas = %q, chamadas ao modelo %d -> %d", got, chamadas, len(a.modelo.Pedidos()))
	}
}
