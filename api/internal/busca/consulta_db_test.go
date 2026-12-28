package busca

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Item 12: o tenant A nunca lê o B; também roda o SQL escrito à mão contra o Postgres de verdade.
func TestBuscaNaoCruzaTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	novo := func(nome string) pgtype.UUID {
		var id pgtype.UUID
		if err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
			c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5571999', $1 FROM t RETURNING tenant_id)
			INSERT INTO tarefas (tenant_id, descricao, origem) SELECT tenant_id, 'ligar para ' || $1, 'pessoa' FROM c RETURNING tenant_id`, nome).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	a, _ := novo("Zuleica Prado"), novo("Zuleica Prado")
	rs, err := (&Busca{Pool: pool}).Texto(t.Context(), sessao.Identidade{TenantID: a, Papel: sessao.Admin}, "zuleica")
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 2 {
		t.Errorf("tenant A achou %d linhas, quer 2 (contato e tarefa, nada do B): %+v", len(rs), rs)
	}
}

// Tarefa de espaço privado (como o importado do ClickUp) só aparece para gestor, administrador ou membro do espaço.
func TestBuscaRespeitaEspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	var tenant, membro, fora pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		      SELECT id, e || gen_random_uuid(), e, 'atendente', 'x' FROM t, unnest(ARRAY['membro', 'fora']) e RETURNING tenant_id, id, nome)
		SELECT m.tenant_id, m.id, f.id FROM u m, u f WHERE m.nome = 'membro' AND f.nome = 'fora'`).Scan(&tenant, &membro, &fora); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `WITH e AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, 'Fechado', true, 1) RETURNING id),
		m AS (INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $2 FROM e),
		l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Lista', 1 FROM e RETURNING id)
		INSERT INTO tarefas (tenant_id, descricao, origem, lista_id) SELECT $1, 'acordo sigiloso', 'pessoa', id FROM l`, tenant, membro); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		nome  string
		quem  pgtype.UUID
		papel sessao.Papel
		acha  int
	}{{"administrador", fora, sessao.Admin, 1}, {"gestor", fora, sessao.Gestor, 1}, {"membro", membro, sessao.Atendente, 1}, {"de fora", fora, sessao.Atendente, 0}} {
		rs, err := (&Busca{Pool: pool}).Texto(t.Context(), sessao.Identidade{TenantID: tenant, UsuarioID: c.quem, Papel: c.papel}, "sigiloso")
		if err != nil || len(rs) != c.acha {
			t.Errorf("%s achou %d (%v), quer %d", c.nome, len(rs), err, c.acha)
		}
	}
}
