package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/evolution"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// WhatsApp por QR code pela Evolution (spec 068, decisão 020).
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return evolution.New(b.pool, nil, "", "", "").Rotas(b.usuarios.Validador(), nil)
	})
}
