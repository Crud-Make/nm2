package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Sprints do ClickNM (spec 055-J), como o back/cmd/nm/rotas_clicknm_sprints.go: o espaço, a pasta e a lista do B dão 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMSprints(b.usuarios.Validador(), b.pool)
	})
	fabricas["/v1/clicknm/espacos/{id}/sprints"] = espacoClickNMDoB
	fabricas["/v1/clicknm/pastas/{id}/sprints"] = pastaClickNMDoB
	fabricas["/v1/clicknm/pastas/{id}/sprints/proxima"] = pastaClickNMDoB
	fabricas["/v1/clicknm/listas/{id}/sprint/travar-previsao"] = listaClickNMDoB
	fabricas["/v1/clicknm/listas/{id}/sprint/mover-abertas"] = listaClickNMDoB
}
