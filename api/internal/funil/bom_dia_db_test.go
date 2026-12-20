package funil

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Situações 1 e 2 da spec 093 com dois tenants: cada um vê só os seus leads.
func TestBomDiaFunil(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	agora := time.Now()
	um := func(sql string, args ...any) pgtype.UUID {
		t.Helper()
		var id pgtype.UUID
		if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	lead := func(tenant pgtype.UUID, chave string, ultima time.Time) pgtype.UUID {
		c := um(`INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'Maria') RETURNING id`, tenant)
		um(`INSERT INTO contatos_funil (tenant_id, contato_id, triagem, etapa_id, etapa_desde)
			SELECT $1, $2, 'lead', id, $4 FROM etapas_funil WHERE tenant_id = $1 AND chave = $3 RETURNING id`, tenant, c, chave, ultima)
		um(`INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) VALUES ($1, $2, 'whatsapp', $3) RETURNING id`, tenant, c, ultima)
		return c
	}
	tenants := [2]pgtype.UUID{}
	for i := range tenants {
		tenants[i] = um(`INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		if _, err := pool.Exec(ctx, `SELECT semear_etapas_funil($1)`, tenants[i]); err != nil {
			t.Fatal(err)
		}
	}
	a, b := tenants[0], tenants[1]
	parado := lead(a, "qualificacao", agora.Add(-72*time.Hour))
	lead(a, "qualificacao", agora.Add(-time.Hour))             // recente: fora
	lead(a, "lead_novo", agora.Add(-72*time.Hour))             // lead_novo: fora
	fechado := lead(a, "fechamento", agora.Add(-72*time.Hour)) // sem cliente
	lead(b, "qualificacao", agora.Add(-72*time.Hour))
	lead(b, "fechamento", agora.Add(-72*time.Hour))

	n, lista, err := OportunidadesSemAcompanhamento(ctx, pool, a, agora)
	if err != nil || n != 1 || len(lista) != 1 || lista[0].ID != parado {
		t.Fatalf("situação 1: %d %+v %v", n, lista, err)
	}
	n, lista, err = FechadosSemResponsavel(ctx, pool, a)
	if err != nil || n != 1 || lista[0].ID != fechado || lista[0].Motivo != "fechado sem cliente cadastrado" {
		t.Fatalf("situação 2: %d %+v %v", n, lista, err)
	}
	vazio := um(`INSERT INTO tenants (nome) VALUES ('Vazio') RETURNING id`)
	if n, _, err := FechadosSemResponsavel(ctx, pool, vazio); err != nil || n != 0 {
		t.Fatalf("tenant vazio: %d %v", n, err)
	}
}
