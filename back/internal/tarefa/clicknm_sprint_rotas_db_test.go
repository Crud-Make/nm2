package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

func TestAtivarSprintsUmaVezMoverEAcao(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	quem := sessao.Identidade{TenantID: c.tenant, Papel: sessao.Admin}
	um := 1
	r, criou, err := AtivarSprints(ctx, pool, quem, c.espaco, EntradaConfigSprints{DuracaoSemanas: &um})
	if err != nil || !criou || len(r.Sprints) != 2 || r.Sprints[0].Estado != SprintAtual || r.Sprints[1].Estado != SprintFutura ||
		!r.Sprints[0].Travada || r.Velocidade != nil {
		t.Fatalf("ativar: %+v %v %v", r, criou, err)
	}
	de, _, _ := AtivarSprints(ctx, pool, quem, c.espaco, EntradaConfigSprints{})
	if de.Config.PastaID != r.Config.PastaID {
		t.Fatalf("ativar de novo criou outra pasta")
	}
	var pasta, atual, futura = de.Config.PastaID, r.Sprints[0].ListaID, r.Sprints[1].ListaID
	if _, err := pool.Exec(ctx, `UPDATE listas SET sprint_estado = 'fechada' WHERE tenant_id = $1 AND id = $2`, c.tenant, atual); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE listas SET sprint_estado = 'atual' WHERE tenant_id = $1 AND id = $2`, c.tenant, futura); err != nil {
		t.Fatal(err)
	}
	var fechada, nova = uuidDe(t, atual), uuidDe(t, futura)
	aberta := tarefaNaSprint(t, pool, c.escritorio, fechada, 30, 1, false)
	tarefaNaSprint(t, pool, c.escritorio, fechada, 30, 1, true)
	res, err := MoverAbertasSprintFechada(ctx, pool, quem, fechada, true, true)
	if err != nil || res.Movidas != 1 || res.DestinoListaID != futura {
		t.Fatalf("mover: %+v %v", res, err)
	}
	cfg, _ := db.New(pool).SprintsConfigDaPasta(ctx, db.SprintsConfigDaPastaParams{TenantID: c.tenant, PastaID: uuidDe(t, pasta)})
	if cfg.AoFechar != "mover" {
		t.Errorf("lembrar não gravou: %s", cfg.AoFechar)
	}
	esperarEventos(t, pool, c.tenant, map[eventos.Nome]int{EventoMovida: 1})
	conferirAcaoETenant(t, pool, c, quem, fechada, nova, aberta, uuidDe(t, pasta))
}

func conferirAcaoETenant(t *testing.T, pool *pgxpool.Pool, c clicknm, quem sessao.Identidade, fechada, nova, aberta, pasta pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	if _, err := TravarPrevisao(ctx, pool, quem, fechada); err == nil {
		t.Error("travar sprint fechada devia ser 409")
	}
	if err := MandarParaSprintAtualPelaAutomacao(ctx, pool, c.tenant, aberta, pasta); err != nil {
		t.Errorf("ação na atual: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE listas SET sprint_estado = 'fechada' WHERE tenant_id = $1 AND id = $2`, c.tenant, nova); err != nil {
		t.Fatal(err)
	}
	if err := MandarParaSprintAtualPelaAutomacao(ctx, pool, c.tenant, aberta, pasta); !errors.Is(err, ErrSemSprintAtual) {
		t.Errorf("sem atual: %v", err)
	}
	outro := novoClickNM(t, pool)
	b := sessao.Identidade{TenantID: outro.tenant, Papel: sessao.Admin}
	if _, err := VerSprintsDaPasta(ctx, pool, b, pasta); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Errorf("tenant B viu a pasta: %v", err)
	}
}
