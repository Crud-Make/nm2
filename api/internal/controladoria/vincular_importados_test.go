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
	cli := criar(t, q, a, "Josefa Pereira Castro", "")
	criar(t, q, b, "Josefa Pereira Castro", "")
	var u any
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7()::text || '@x.invalid', 'X', 'admin', 'x') RETURNING id`, a).Scan(&u); err != nil {
		t.Fatal(err)
	}
	for _, nome := range []string{"ClickUp · JOSEFA PEREIRA CASTRO/rg.pdf", "Drive · outro.pdf"} {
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

// Volume 1 do ClickUp vindo do Drive: o .md cita o cliente no texto, com acento, sem acento ou só pelo CPF.
func TestVincularImportados_TextoComESemAcentoECPF(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a := novoTenant(t, pool)
	var u any
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7()::text || '@x.invalid', 'X', 'admin', 'x') RETURNING id`, a).Scan(&u); err != nil {
		t.Fatal(err)
	}
	fonte := func(nome, texto string) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por, texto, nome_arquivo)
			VALUES ($1, $2, 'documento', $2, $3, $4, '001.md')`, a, nome, u, texto); err != nil {
			t.Fatal(err)
		}
	}
	joao := criar(t, q, a, "João Conceição Silva", "")
	maria := criar(t, q, a, "Maria Souza Lima", "")
	if _, err := pool.Exec(t.Context(), `UPDATE clientes SET cpf_cnpj = '123.456.789-09' WHERE id = $1`, maria.ID); err != nil {
		t.Fatal(err)
	}
	fonte("Drive · Volume_01/espacos/01/001.md", "Tarefa: inicial de JOAO CONCEICAO SILVA contra o INSS")
	fonte("Drive · Volume_01/espacos/01/002.md", "Cliente: joão conceição silva — juntar laudo")
	fonte("Drive · Volume_01/espacos/02/003.md", "Requerente CPF 12345678909, aguardando perícia")
	fonte("Drive · Volume_01/espacos/02/004.md", "Sem cliente citado")
	if n, err := VincularImportados(t.Context(), pool, a, joao.ID, Autor{Caco: true}); err != nil || n != 2 {
		t.Fatalf("joão: %d, %v", n, err)
	}
	if n, err := VincularImportados(t.Context(), pool, a, maria.ID, Autor{Caco: true}); err != nil || n != 1 {
		t.Fatalf("maria pelo CPF: %d, %v", n, err)
	}
}
