package tarefa

import (
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 055-J, integração: painel nas sprints da ativação, Idempotency-Key do "Criar próxima" e o mover-abertas
// resolvendo o aviso sprint_fechou.

func TestAtivarSprintsComPainelPorSprint(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	quem := sessao.Identidade{TenantID: c.tenant, Papel: sessao.Admin}
	sim := true
	r, _, err := AtivarSprints(t.Context(), pool, quem, c.espaco, EntradaConfigSprints{PainelPorSprint: &sim})
	if err != nil || len(r.Sprints) != 2 {
		t.Fatalf("ativar: %+v %v", r, err)
	}
	for _, s := range r.Sprints {
		var paineis int
		if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM visualizacoes WHERE tenant_id = $1 AND lista_id = $2
			AND tipo = 'painel' AND config->'cards' <> '[]'::jsonb`, c.tenant, uuidDe(t, s.ListaID)).Scan(&paineis); err != nil {
			t.Fatal(err)
		}
		if paineis != 1 {
			t.Errorf("sprint %s (%s): painéis = %d, quero 1", s.ListaID, s.Estado, paineis)
		}
	}
}

func TestCriarProximaSprintMesmaChaveDevolveAMesma(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	quem := sessao.Identidade{TenantID: c.tenant, Papel: sessao.Admin}
	r, _, err := AtivarSprints(ctx, pool, quem, c.espaco, EntradaConfigSprints{})
	if err != nil {
		t.Fatal(err)
	}
	pasta := uuidDe(t, r.Config.PastaID)
	chave := uuidDe(t, "6f1c3c1e-5b8e-4d3a-9a51-0b7f2f4e8c11")
	var wg sync.WaitGroup
	ids := make([]string, 3)
	for i := range ids {
		wg.Go(func() {
			s, err := CriarProximaSprint(ctx, pool, quem, pasta, chave)
			if err != nil {
				t.Errorf("próxima %d: %v", i, err)
			}
			ids[i] = s.ListaID
		})
	}
	wg.Wait()
	if ids[0] == "" || ids[0] != ids[1] || ids[1] != ids[2] {
		t.Fatalf("a mesma chave criou sprints diferentes: %v", ids)
	}
	if _, err := CriarProximaSprint(ctx, pool, quem, pasta, pgtype.UUID{}); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM listas WHERE tenant_id = $1 AND pasta_id = $2
		AND sprint_numero IS NOT NULL`, c.tenant, pasta).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 4 {
		t.Errorf("sprints na pasta = %d, quero 4 (2 da ativação, 1 da chave, 1 sem chave)", n)
	}
	outro := novoClickNM(t, pool)
	b := sessao.Identidade{TenantID: outro.tenant, Papel: sessao.Admin}
	if _, err := CriarProximaSprint(ctx, pool, b, pasta, chave); err == nil {
		t.Error("tenant B criou sprint na pasta de A")
	}
}

func TestMoverAbertasResolveOAvisoDaSprint(t *testing.T) {
	pool := testebanco.Pool(t)
	for _, mover := range []bool{true, false} {
		p := novaPastaDeSprints(t, pool, "perguntar", false)
		tarefaNaSprintDoJob(t, pool, p, p.sprint1, false)
		rodarJob(t, pool)
		if a := avisosDaSprint(t, pool, p); len(a) != 1 {
			t.Fatalf("o job devia abrir um aviso: %q", a)
		}
		quem := sessao.Identidade{TenantID: p.tenant, Papel: sessao.Admin}
		if _, err := MoverAbertasSprintFechada(t.Context(), pool, quem, p.sprint1, mover, false); err != nil {
			t.Fatalf("mover=%v: %v", mover, err)
		}
		if a := avisosDaSprint(t, pool, p); len(a) != 0 {
			t.Errorf("mover=%v deixou o aviso aberto: %q", mover, a)
		}
	}
}
