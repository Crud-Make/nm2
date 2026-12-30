package controladoria

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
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

// Spec 099: a base do canal do Claude que cita o cliente não vai para a pasta dele, nem sozinha nem pela tela ou pelo Caco.
func TestAcervo_BaseDoCanalForaDaPasta(t *testing.T) {
	c := novaCarteira(t)
	a, u := c.tenant["a"], c.usuario(t, "a", "Autora")
	cli := c.criar(t, "a", `{"nome":"Josefa Pereira Castro","area":"civel"}`)
	fonte := c.inserir(t, `WITH f AS (INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por, texto, interno)
			VALUES ($1, 'Fundador', 'documento', 'h', $2, 'Josefa Pereira Castro fundou o escritório', true) RETURNING tenant_id, id),
		k AS (INSERT INTO tokens_canal_conhecimento (tenant_id, nome, hash, criado_por) VALUES ($1, 'Claude', sha256('x'), $2) RETURNING id)
		INSERT INTO bases_canal_conhecimento (tenant_id, chave, fonte_id, hash_conteudo, token_id)
		SELECT f.tenant_id, 'fundador', f.id, repeat('0', 64), k.id FROM f, k RETURNING fonte_id`, a, u)
	var id pgtype.UUID
	if err := id.Scan(cli); err != nil {
		t.Fatal(err)
	}
	if n, err := VincularImportados(t.Context(), c.pool, a, id, Autor{Caco: true}); err != nil || n != 0 {
		t.Errorf("vínculo automático levou %d (%v)", n, err)
	}
	adm := sessao.Identidade{TenantID: a, UsuarioID: u, Papel: sessao.Admin}
	if fs, _, err := BuscarAcervo(t.Context(), c.pool, semTravadas, adm, id, "fundou"); err != nil || len(fs) != 0 {
		t.Errorf("a pasta ofereceu %+v (%v)", fs, err)
	}
	if err := VincularFonte(t.Context(), c.pool, adm, id, fonte, pgtype.UUID{}, Autor{Caco: true}); !errors.Is(err, ErrFonteNaoEncontrada) {
		t.Errorf("vínculo à mão = %v, quero ErrFonteNaoEncontrada", err)
	}
}
