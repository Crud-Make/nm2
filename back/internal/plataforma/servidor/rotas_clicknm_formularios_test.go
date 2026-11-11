package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Formulários do ClickNM (spec 055-F), como o back/cmd/nm/rotas_clicknm_formularios.go; a lista e o formulário do B
// dão 404 antes de ler o corpo.
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		k, err := tarefa.NovaChaveIP("segredo de teste")
		if err != nil {
			t.Fatal(err)
		}
		pf := tarefa.PortasFormulario{Chave: k, Arquivos: b.midias, Captcha: tarefa.NovoTurnstile("")}
		return tarefa.RotasClickNMFormularios(b.usuarios.Validador(), b.pool, pf)
	})
	fabricas["/v1/clicknm/listas/{id}/formularios"] = listaClickNMDoB
	for _, c := range []string{"", "/publicar", "/despublicar", "/novo-token", "/capa"} {
		fabricas["/v1/clicknm/formularios/{id}"+c] = formularioDoB
	}
}

func formularioDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, espacoDoBSQL+`, l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem)
		SELECT tenant_id, id, 'Lista B', 'a' FROM e RETURNING tenant_id, id)
	INSERT INTO formularios (tenant_id, lista_id, nome, token)
	SELECT tenant_id, id, 'Formulário B', rtrim(translate(encode(sha256(random()::text::bytea), 'base64'), '+/', '-_'), '=') FROM l RETURNING id`)
}
