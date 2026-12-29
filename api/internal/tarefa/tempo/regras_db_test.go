package tempo

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-G contra o Postgres: cronômetro, lançamento manual, papéis, histórico, evento, estimativas, folha e tenant.

func historicoDoTempo(t *testing.T, pool *pgxpool.Pool, tenant, tarefaID pgtype.UUID) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1 AND tarefa_id = $2 AND campo = 'tempo'`,
		tenant, tarefaID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCronometroUmAtivoPorPessoa(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	a := naEntrada(t, pool, c, db.CriarTarefaParams{Descricao: "Tarefa A"})
	b := naEntrada(t, pool, c, db.CriarTarefaParams{Descricao: "Tarefa B"})
	r2 := trocarCronometro(t, pool, d, c, a, b)
	if err := ApagarTempo(ctx, pool, c.quem(), uuidDe(t, r2.Ativo.LancamentoID)); !errors.Is(err, ErrCronometroAtivo) {
		t.Fatalf("apagar o ativo = %v", err)
	}
	p, err := PararCronometro(ctx, pool, d, c.quem())
	if err != nil || p.Fim == nil || p.Usuario.ID != c.usuario.String() {
		t.Fatalf("parar = %+v, %v", p, err)
	}
	if _, err := PararCronometro(ctx, pool, d, c.quem()); !errors.Is(err, ErrSemCronometro) {
		t.Fatalf("parar sem ativo = %v", err)
	}
	if n := testebanco.Eventos(t, pool, c.tenant, "tempo.lancado.v1"); n != 2 {
		t.Fatalf("tempo.lancado.v1 = %d, quer 2", n)
	}
	if historicoDoTempo(t, pool, c.tenant, a) != 1 || historicoDoTempo(t, pool, c.tenant, b) != 1 {
		t.Fatal("cada lançamento fechado grava campo=tempo no histórico")
	}
}

// trocarCronometro inicia em a e depois em b: o de a para (com 1 min, o mínimo) e o de b fica ativo.
func trocarCronometro(t *testing.T, pool *pgxpool.Pool, d tarefa.Donos, c clicknm, a, b pgtype.UUID) CronometroIniciado {
	t.Helper()
	ctx := t.Context()
	if _, err := VerCronometro(ctx, pool, c.quem()); !errors.Is(err, ErrSemCronometro) {
		t.Fatalf("sem cronômetro = %v", err)
	}
	r1, err := IniciarCronometro(ctx, pool, d, c.quem(), a)
	if err != nil || r1.Parado != nil || r1.Ativo.Tarefa.Descricao != "Tarefa A" || r1.Ativo.Tarefa.ListaID != c.lista.String() {
		t.Fatalf("iniciar A = %+v, %v", r1, err)
	}
	r2, err := IniciarCronometro(ctx, pool, d, c.quem(), b)
	if err != nil || r2.Parado == nil || r2.Parado.TarefaID != a.String() || *r2.Parado.DuracaoSeg != 60 || r2.Ativo.Tarefa.ID != b.String() {
		t.Fatalf("iniciar B = %+v, %v", r2, err)
	}
	if v, err := VerCronometro(ctx, pool, c.quem()); err != nil || v.LancamentoID != r2.Ativo.LancamentoID {
		t.Fatalf("ver = %+v, %v", v, err)
	}
	return r2
}

func TestLancarTempoManual(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefaID := naEntrada(t, pool, c, db.CriarTarefaParams{})
	agora := time.Now()
	n, err := corpoLancarTempo{Duracao: ptr("1h 15m"), Notas: ptr("revisão"), Tags: []string{"cliente", "cliente"}, Faturavel: ptr(true)}.novo(agora)
	if err != nil || n.DuracaoSeg != 4500 || !n.Fim.Equal(agora) || len(n.Tags) != 1 {
		t.Fatalf("corpo = %+v, %v", n, err)
	}
	n.Chave = uuidDe(t, "0199a000-0000-7000-8000-000000000001")
	l1, err := LancarTempo(ctx, pool, d, c.quem(), tarefaID, n)
	if err != nil || *l1.DuracaoSeg != 4500 || !l1.Faturavel || l1.Notas != "revisão" || l1.CriadoPor == nil {
		t.Fatalf("lançar = %+v, %v", l1, err)
	}
	l2, err := LancarTempo(ctx, pool, d, c.quem(), tarefaID, n)
	if err != nil || l2.ID != l1.ID {
		t.Fatalf("mesma chave = %+v, %v", l2, err)
	}
	if n := testebanco.Eventos(t, pool, c.tenant, "tempo.lancado.v1"); n != 1 {
		t.Fatalf("tempo.lancado.v1 = %d, quer 1", n)
	}
}

func TestLancarTempoCorpo(t *testing.T) {
	agora := time.Now()
	inicio, fim := agora.Add(-2*time.Hour), agora.Add(-time.Hour)
	if n, err := (corpoLancarTempo{Inicio: &inicio, Fim: &fim}).novo(agora); err != nil || n.DuracaoSeg != 3600 {
		t.Fatalf("início e fim = %+v, %v", n, err)
	}
	for _, k := range []struct {
		corpo corpoLancarTempo
		campo string
	}{
		{corpoLancarTempo{Duracao: ptr("abc")}, "duracao"},
		{corpoLancarTempo{Duracao: ptr("25h")}, "duracao"},
		{corpoLancarTempo{}, "duracao"},
		{corpoLancarTempo{Inicio: &fim, Fim: &inicio}, "fim"},
		{corpoLancarTempo{Duracao: ptr("1h"), Tags: []string{""}}, "tags"},
	} {
		_, err := k.corpo.novo(agora)
		if e, ok := errors.AsType[*tarefa.ErrRegraClickNM](err); !ok || e.Status != http.StatusUnprocessableEntity || e.Detalhe != k.campo {
			t.Errorf("%+v = %v, quer 422 %s", k.corpo, err, k.campo)
		}
	}
}

func TestTempoDeOutraPessoaSoGestor(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefaID := naEntrada(t, pool, c, db.CriarTarefaParams{})
	bia, caio := atendenteNovo(t, pool, c.escritorio), atendenteNovo(t, pool, c.escritorio)
	n := NovoTempo{Inicio: time.Now().Add(-time.Hour), Fim: time.Now(), DuracaoSeg: 3600, Usuario: caio.UsuarioID}
	if _, err := LancarTempo(ctx, pool, d, bia, tarefaID, n); !errors.Is(err, ErrSoGestorTempo) {
		t.Fatalf("atendente por outra pessoa = %v", err)
	}
	outro := novoEscritorio(t, pool)
	if _, err := LancarTempo(ctx, pool, d, c.quem(), tarefaID, NovoTempo{Inicio: n.Inicio, Fim: n.Fim, DuracaoSeg: 3600, Usuario: outro.usuario}); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("pessoa de fora da equipe = %v", err)
	}
	l, err := LancarTempo(ctx, pool, d, c.quem(), tarefaID, n)
	if err != nil || l.Usuario.ID != caio.UsuarioID.String() || l.CriadoPor.ID != c.usuario.String() {
		t.Fatalf("gestor por outra pessoa = %+v, %v", l, err)
	}
	id := uuidDe(t, l.ID)
	if _, err := EditarTempo(ctx, pool, d, bia, id, EdicaoTempo{Faturavel: ptr(true)}); !errors.Is(err, ErrSoDonoDoTempo) {
		t.Fatalf("outra atendente edita = %v", err)
	}
	e, err := EditarTempo(ctx, pool, d, caio, id, EdicaoTempo{Duracao: ptr("30m"), Notas: tarefa.Opcional{Presente: true}})
	if err != nil || *e.DuracaoSeg != 1800 || !e.Inicio.Equal(l.Inicio) || e.Fim.Sub(e.Inicio) != 30*time.Minute || e.Notas != "" {
		t.Fatalf("dono edita a duração = %+v, %v", e, err)
	}
	if err := ApagarTempo(ctx, pool, bia, id); !errors.Is(err, ErrSoDonoDoTempo) {
		t.Fatalf("outra atendente apaga = %v", err)
	}
	if err := ApagarTempo(ctx, pool, caio, id); err != nil {
		t.Fatal(err)
	}
	if h := historicoDoTempo(t, pool, c.tenant, tarefaID); h != 3 {
		t.Fatalf("histórico campo=tempo = %d, quer 3 (lançar, editar, apagar)", h)
	}
}

func TestEstimativasETotaisNaFicha(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	q := db.New(pool)
	pai := naEntrada(t, pool, c, db.CriarTarefaParams{})
	filha := naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := pool.Exec(ctx, `UPDATE tarefas SET tarefa_pai_id = $3, estimativa_min = 30 WHERE tenant_id = $1 AND id = $2`, c.tenant, filha, pai); err != nil {
		t.Fatal(err)
	}
	if err := q.TrocarResponsaveis(ctx, db.TrocarResponsaveisParams{TenantID: c.tenant, TarefaID: pai, UsuarioIds: []pgtype.UUID{c.usuario}}); err != nil {
		t.Fatal(err)
	}
	bia := atendenteNovo(t, pool, c.escritorio)
	if _, err := GravarEstimativas(ctx, pool, c.quem(), pai, []Estimativa{{UsuarioID: bia.UsuarioID, Minutos: 10}}); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("estimativa de quem não é responsável = %v", err)
	}
	tp, err := GravarEstimativas(ctx, pool, c.quem(), pai, []Estimativa{{UsuarioID: c.usuario, Minutos: 90}})
	if err != nil || len(tp.PorPessoa) != 1 || *tp.PorPessoa[0].EstimativaMin != 90 {
		t.Fatalf("estimativa do responsável = %+v, %v", tp, err)
	}
	d := equipeDoPool(pool)
	for _, k := range []struct {
		tarefa pgtype.UUID
		quem   sessao.Identidade
	}{{pai, c.quem()}, {filha, bia}} {
		if _, err := LancarTempo(ctx, pool, d, k.quem, k.tarefa, NovoTempo{Inicio: time.Now().Add(-time.Hour), Fim: time.Now(), DuracaoSeg: 600}); err != nil {
			t.Fatal(err)
		}
	}
	conferirTempoDaFicha(t, pool, c, pai)
}

// conferirTempoDaFicha: a pai tem 10 min lançados e a filha mais 10; a estimativa somada é a da filha (30).
func conferirTempoDaFicha(t *testing.T, pool *pgxpool.Pool, c clicknm, pai pgtype.UUID) {
	t.Helper()
	f, err := tarefa.VerTarefaCompleta(t.Context(), pool, c.quem(), pai)
	if err != nil {
		t.Fatal(err)
	}
	if f.Tempo.LancadoSeg != 600 || f.Tempo.LancadoComSubtarefasSeg != 1200 || f.Tempo.EstimativaComSubtarefasMin == nil || *f.Tempo.EstimativaComSubtarefasMin != 30 {
		t.Fatalf("tempo da ficha = %+v", f.Tempo)
	}
	if len(f.Tempo.PorPessoa) != 1 || f.Tempo.PorPessoa[0].LancadoSeg != 600 {
		t.Fatalf("por pessoa = %+v", f.Tempo.PorPessoa)
	}
}
