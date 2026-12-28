package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Ligar a tarefa importada à pasta do cliente (spec 100, item 15), como o api/cmd/nm/rotas_clicknm_pasta.go; a tarefa
// do B dá 404. Sem a porta da pasta: o gate para no 404, antes dela.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMPasta(b.usuarios.Validador(), tarefa.PastaHTTP{Banco: b.pool})
	})
	fabricas["/v1/clicknm/tarefas/{id}/pasta"] = tarefaDoB
}
