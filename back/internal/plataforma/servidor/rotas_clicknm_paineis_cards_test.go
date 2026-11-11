package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Consulta dos cards dos painéis (spec 055-I), como o back/cmd/nm/rotas_clicknm_paineis_cards.go. A rota não tem {id}
// no caminho: o nó do B no corpo dá 404 (TestCardQueNaoConsultaETenant e TestRotaConsultaCard no módulo tarefa).
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMCards(b.usuarios.Validador(), b.pool)
	})
}
