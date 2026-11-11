package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Consulta das tarefas das visualizações (spec 055-D), como o back/cmd/nm/rotas_clicknm_consulta.go. A rota não tem
// {id} no caminho: o nó do B no corpo dá 404 (TestConsultaNoDoBDa404 no módulo tarefa).
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMConsulta(b.usuarios.Validador(), b.pool)
	})
}
