package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Interrupção de emergência do Caco (spec 092), como api/cmd/nm/rotas_caco_emergencia.go.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return agente.RotasCacoEmergencia(b.usuarios.Validador(), b.pool)
	})
}
