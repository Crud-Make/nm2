package painel

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Situação 3 e a tabela bom_dia da spec 093: soma certa, upsert que não apaga aprovação e isolamento de tenant.
func TestBomDiaBanco(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	hoje := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	parcela := func(tenant pgtype.UUID, venc string, centavos int64) {
		t.Helper()
		_, err := pool.Exec(ctx, `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'João') RETURNING id),
			h AS (INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma) SELECT $1, id, 'x', $3, 'avista' FROM c RETURNING id)
			INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento) SELECT $1, id, 1, $3, $2::date FROM h`, tenant, venc, centavos)
		if err != nil {
			t.Fatal(err)
		}
	}
	parcela(a, "2026-06-10", 1000)
	parcela(a, "2026-06-14", 500)
	parcela(a, "2026-06-15", 700) // vence hoje: fora
	parcela(b, "2026-06-01", 9999)

	n, soma, lista, err := ParcelasEmAtraso(ctx, pool, a, hoje)
	if err != nil || n != 2 || soma != 1500 || len(lista) != 2 {
		t.Fatalf("situação 3: %d %d %+v %v", n, soma, lista, err)
	}

	sit := json.RawMessage(`[{"tipo":"atraso","quantidade":2}]`)
	if _, err := SalvarBomDia(ctx, pool, a, hoje, sit, "texto", json.RawMessage(`[{"ordem":1}]`)); err != nil {
		t.Fatal(err)
	}
	quem := novoUsuario(t, pool, a, true)
	if _, err := AprovarPrioridades(ctx, pool, a, quem, hoje, json.RawMessage(`[{"ordem":1,"texto":"aprovada"}]`)); err != nil {
		t.Fatal(err)
	}
	refeito, err := SalvarBomDia(ctx, pool, a, hoje, sit, "novo", json.RawMessage(`[{"ordem":9}]`))
	if err != nil || refeito.Texto != "novo" || !json.Valid(refeito.Prioridades) || string(refeito.Prioridades) != `[{"ordem": 1, "texto": "aprovada"}]` {
		t.Fatalf("refazer apagou a aprovação: %+v %v", refeito, err)
	}
	if _, err := LerBomDia(ctx, pool, b, hoje); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B leu o A: %v", err)
	}
	if _, err := AprovarPrioridades(ctx, pool, b, quem, hoje, sit); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B aprovou o A: %v", err)
	}
}
