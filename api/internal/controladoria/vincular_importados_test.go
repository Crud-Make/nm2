package controladoria

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

func TestVincularImportados_PeloNomeSemAcentoEIsolado(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	cli := criar(t, q, a, "Arismaio Pereira Castro", "")
	criar(t, q, b, "Arismaio Pereira Castro", "")
	var u any
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome) VALUES ($1, 'x@x.com', 'X') RETURNING id`, a).Scan(&u); err != nil {
		t.Skip("usuario de teste:", err)
	}
	for _, nome := range []string{"ClickUp · ARISMAIO PEREIRA CASTRO/rg.pdf", "Drive · outro.pdf"} {
		if _, err := pool.Exec(t.Context(), `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por) VALUES ($1, $2, 'documento', $2, $3)`, a, nome, u); err != nil {
			t.Fatal(err)
		}
	}
	n, err := VincularImportados(t.Context(), pool, a, cli.ID, Autor{Caco: true})
	if err != nil || n != 1 {
		t.Fatalf("vinculou %d, %v", n, err)
	}
	if n, _ := VincularImportados(t.Context(), pool, a, cli.ID, Autor{Caco: true}); n != 0 {
		t.Fatalf("repetiu %d", n)
	}
}
