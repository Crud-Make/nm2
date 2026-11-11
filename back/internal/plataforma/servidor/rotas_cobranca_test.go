package servidor

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/financeiro"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
)

// mensageiroDoGate nunca chama a Meta: nenhum ataque do gate sai da máquina.
type mensageiroDoGate struct{}

func (mensageiroDoGate) Cobrar(context.Context, financeiro.PedidoCobranca) error {
	return financeiro.ErrMetaRecusou
}

// Cobrança da parcela (spec 038-D), como o back/cmd/nm/rotas_cobranca.go; cobrar a parcela do B dá 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return financeiro.RotasCobranca(b.usuarios.Validador(), b.pool, mensageiroDoGate{})
	})
	fabricas["/v1/parcelas/{id}/cobranca"] = parcelaDoB
	fabricas["/v1/parcelas/{id}/cobrar"] = parcelaDoB
}
