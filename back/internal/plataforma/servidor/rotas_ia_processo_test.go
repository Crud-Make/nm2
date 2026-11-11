package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// IA do processo e da audiência (spec 055): processo e audiência do B dão 404 antes de chamar a IA.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		pool := b.pool
		a := &processo.Assistente{}
		v := b.usuarios.Validador()
		return append(processo.RotasIA(v, pool, a), audiencia.RotasIA(v, pool, a)...)
	})
}
