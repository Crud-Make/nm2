package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Valor e voto dos campos personalizados (spec 055-C), como o api/cmd/nm/rotas_clicknm_campos_valores.go; a tarefa do
// B (o {campoId} recebe o mesmo id) dá 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMCamposValores(b.usuarios.Validador(), b.pool, tarefa.Donos{Nomes: b.usuarios.Nomes})
	})
	fabricas["/v1/tarefas/{id}/campos/{campoId}"] = tarefaDoB
	fabricas["/v1/tarefas/{id}/campos/{campoId}/voto"] = tarefaDoB
}
