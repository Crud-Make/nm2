package usuario

import (
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 057: a identidade vem com o papel de hoje; usuário de outro escritório é ErrForaDaEquipe.
func TestIdentidade_PapelETenant(t *testing.T) {
	pool := testebanco.Pool(t)
	var tenant, outro, id pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('A'), ('B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash, areas)
			SELECT min(id::text)::uuid, uuidv7()::text || '@teste.local', 'Ana', 'gestor', 'x', '{juridico}' FROM t RETURNING id, tenant_id)
		SELECT u.tenant_id, (SELECT max(id::text)::uuid FROM t), u.id FROM u`).Scan(&tenant, &outro, &id)
	if err != nil {
		t.Fatal(err)
	}
	m := New(pool)
	q, err := m.Identidade(t.Context(), tenant, id)
	if err != nil || q.Papel != sessao.Gestor || q.UsuarioID != id || q.TenantID != tenant || !slices.Equal(q.Areas, []string{"juridico"}) {
		t.Errorf("identidade = %+v, %v", q, err)
	}
	if _, err := m.Identidade(t.Context(), outro, id); !errors.Is(err, ErrForaDaEquipe) {
		t.Errorf("outro tenant: err = %v", err)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE usuarios SET ativo = false WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Identidade(t.Context(), tenant, id); !errors.Is(err, ErrForaDaEquipe) {
		t.Errorf("inativo: err = %v", err)
	}
}
