package agente

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// O Desfazer de atribuir_responsavel não tem pessoa: volta o anterior também na tarefa de espaço privado.
func TestCacoDesfazer_ResponsavelEmEspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	var tenant, antes, depois, tarefa, agora pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('t') RETURNING id`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	for _, u := range []*pgtype.UUID{&antes, &depois} {
		if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@x.com', 'P', 'atendente', 'h') RETURNING id`, tenant).Scan(u); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.QueryRow(t.Context(), `WITH e AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, 'Sócios', true, 'a') RETURNING id),
		l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'L', 'a' FROM e RETURNING id)
		INSERT INTO tarefas (tenant_id, descricao, origem, lista_id, responsavel_id) SELECT $1, 'x', 'pessoa', id, $2 FROM l RETURNING id`,
		tenant, depois).Scan(&tarefa); err != nil {
		t.Fatal(err)
	}
	err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		return cacoDesfazerCriado(t.Context(), tx, sessao.Identidade{TenantID: tenant}, db.CacoAco{TenantID: tenant, Tipo: "atribuir_responsavel", CriadoID: tarefa, ResponsavelAnterior: antes})
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(t.Context(), `SELECT responsavel_id FROM tarefas WHERE id = $1`, tarefa).Scan(&agora); err != nil || agora != antes {
		t.Fatalf("responsável = %v, %v; quer o anterior", agora, err)
	}
}
