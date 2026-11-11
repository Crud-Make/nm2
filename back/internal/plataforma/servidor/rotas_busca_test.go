package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/busca"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
)

// Busca global da barra do topo (spec 056, decisão 020).
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		bu := &busca.Busca{Pool: b.pool}
		return busca.Rotas(b.usuarios.Validador(), bu, &busca.Investigador{Busca: bu})
	})
}
