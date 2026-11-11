package servidor

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// ClickNM (spec 055-A2), como o back/cmd/nm/rotas_clicknm_no.go; o gate do tenant põe "listas" no {donoTipo}: a lista
// do B dá 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tarefa.RotasClickNMNo(b.usuarios.Validador(), b.pool)
	})
	for _, sufixo := range []string{"/funcoes", "/arquivar", "/desarquivar", "", "/restaurar", "/duplicar", "/salvar-como-template"} {
		fabricas["/v1/clicknm/{donoTipo}/{id}"+sufixo] = listaClickNMDoB
	}
}
