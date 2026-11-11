package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/calculo"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
)

// Leitura de documento do INSS (spec 035, parte 2): sem {id}, o gate cobra 401, 413 e o inventário.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return (&calculo.Leitor{}).Rotas(b.usuarios.Validador())
	})
}
