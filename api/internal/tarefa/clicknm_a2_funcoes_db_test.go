package tarefa

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-A2, funções ligáveis contra o Postgres: herança, cascata, idempotência, tenant, privado e as três funções
// com efeito no back.

func funcao(t *testing.T, r RespostaFuncoes, chave string) FuncaoLigada {
	t.Helper()
	for _, f := range r.Funcoes {
		if f.Chave == chave {
			return f
		}
	}
	t.Fatalf("sem a função %s", chave)
	return FuncaoLigada{}
}

func TestFuncoesHerancaCascataEIdempotencia(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	pasta, err := db.New(pool).CriarPasta(ctx, db.CriarPastaParams{TenantID: c.tenant, EspacoID: c.espaco, Nome: "Casos", Ordem: "b"})
	if err != nil {
		t.Fatal(err)
	}
	lista := novaLista(t, pool, c, pasta, "b1")
	if _, err := AjustarFuncoes(ctx, pool, c.quem(), noEspaco, c.espaco, map[string]bool{"tags": false}); err != nil {
		t.Fatal(err)
	}
	r, err := AjustarFuncoes(ctx, pool, c.quem(), noPasta, pasta, map[string]bool{"estimativa": false})
	if err != nil || !slices.Equal(r.DesligouTambem, []string{"sprints"}) || funcao(t, r, "sprints").Ligada {
		t.Fatalf("desligar estimativa na pasta desliga sprints: %+v %v", r, err)
	}
	conferirHeranca(t, pool, c, lista)
	r, err = AjustarFuncoes(ctx, pool, c.quem(), noLista, lista, map[string]bool{"sprints": true})
	if err != nil || !slices.Equal(r.LigouTambem, []string{"estimativa"}) || !funcao(t, r, "estimativa").Ligada || funcao(t, r, "estimativa").Herdada {
		t.Fatalf("ligar sprints na lista liga estimativa: %+v %v", r, err)
	}
	conferirIdempotenteETenant(t, pool, c, lista)
}

func conferirHeranca(t *testing.T, pool *pgxpool.Pool, c clicknm, lista pgtype.UUID) {
	t.Helper()
	v, err := VerFuncoes(t.Context(), pool, c.quem(), noLista, lista)
	if err != nil {
		t.Fatal(err)
	}
	if herdada := estadoDe(v.Funcoes); herdada["tags"] || !funcao(t, v, "tags").Herdada || herdada["estimativa"] ||
		herdada[funcaoReagendarDependentes] || !herdada["prioridade"] {
		t.Fatalf("lista herda pasta → espaço → catálogo: %+v", v)
	}
}

func conferirIdempotenteETenant(t *testing.T, pool *pgxpool.Pool, c clicknm, lista pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	contar := func() (n int) {
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM funcoes_ligadas WHERE tenant_id = $1`, c.tenant).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	antes := contar()
	if _, err := AjustarFuncoes(ctx, pool, c.quem(), noLista, lista, map[string]bool{"sprints": true, "prioridade": true}); err != nil || contar() != antes {
		t.Fatalf("o mesmo valor resolvido não grava linha: %d → %d %v", antes, contar(), err)
	}
	if _, err := AjustarFuncoes(ctx, pool, c.quem(), noLista, lista, map[string]bool{"inventada": true}); !errors.Is(err, ErrPedidoInvalido) {
		t.Fatalf("chave fora do catálogo = 400: %v", err)
	}
	b := novoClickNM(t, pool)
	if _, err := VerFuncoes(ctx, pool, b.quem(), noLista, lista); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("o B não vê as funções do A: %v", err)
	}
	if _, err := AjustarFuncoes(ctx, pool, b.quem(), noEspaco, c.espaco, map[string]bool{"tags": true}); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("o B não grava no A: %v", err)
	}
}

func TestFuncoesNoEspacoPrivadoSao404ParaNaoMembro(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	esp, err := CriarEspaco(t.Context(), pool, gestorDe(c.escritorio), corpoEspaco{Nome: ptr("Sócios"), Cor: ptr("#112233"), Privado: ptr(true)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerFuncoes(t.Context(), pool, atendenteNovo(t, pool, c.escritorio), noEspaco, uuidDe(t, esp.ID)); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("não membro = 404: %v", err)
	}
}

func TestAvisosDesligadosNaoVoltamAoFechar(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	pai, filha := naEntrada(t, pool, c, db.CriarTarefaParams{}), naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := pool.Exec(ctx, `UPDATE tarefas SET tarefa_pai_id = $2 WHERE tenant_id = $1 AND id = $3`, c.tenant, pai, filha); err != nil {
		t.Fatal(err)
	}
	outra := naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := LigarDependencia(ctx, pool, c.quem(), pai, Dependencia{Espera: pai, EsperaPor: outra, Campo: "esperaPorId"}); err != nil {
		t.Fatal(err)
	}
	if _, err := AjustarFuncoes(ctx, pool, c.quem(), noLista, c.lista, map[string]bool{funcaoAvisoIncompleta: false, funcaoAvisoDependencia: false}); err != nil {
		t.Fatal(err)
	}
	f, err := MudarStatus(ctx, pool, c.quem(), pai, "concluida")
	if err != nil || len(f.Avisos) != 0 {
		t.Fatalf("com os dois avisos desligados fecha sem aviso: %v %v", f.Avisos, err)
	}
	if _, err := MudarStatus(ctx, pool, c.quem(), pai, "pendente"); err != nil {
		t.Fatal(err)
	}
	if _, err := AjustarFuncoes(ctx, pool, c.quem(), noLista, c.lista, map[string]bool{funcaoAvisoIncompleta: true, funcaoAvisoDependencia: true}); err != nil {
		t.Fatal(err)
	}
	f, err = MudarStatus(ctx, pool, c.quem(), pai, "concluida")
	if err != nil || !slices.Contains(f.Avisos, avisoSubtarefasAbertas) || !slices.Contains(f.Avisos, avisoDependenciaAberta) {
		t.Fatalf("ligados (o padrão) voltam os dois avisos: %v %v", f.Avisos, err)
	}
}

func TestReagendarDependentesPorDiasUteis(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	quinta, segunda := time.Date(2026, 11, 19, 18, 0, 0, 0, FusoSP), time.Date(2026, 11, 23, 18, 0, 0, 0, FusoSP)
	ts := func(x time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: x, Valid: true} }
	base := naEntrada(t, pool, c, db.CriarTarefaParams{Prazo: ts(quinta)})
	dep := naEntrada(t, pool, c, db.CriarTarefaParams{Prazo: ts(quinta.Add(-24 * time.Hour))})
	semPrazo := naEntrada(t, pool, c, db.CriarTarefaParams{})
	quarta9h := time.Date(2026, 11, 18, 9, 0, 0, 0, FusoSP)
	comInicio := naEntrada(t, pool, c, db.CriarTarefaParams{Inicio: ts(quarta9h), Prazo: ts(quarta9h.Add(9 * time.Hour))})
	for _, d := range []pgtype.UUID{dep, semPrazo, comInicio} {
		if _, err := LigarDependencia(ctx, pool, c.quem(), d, Dependencia{Espera: d, EsperaPor: base, Campo: "esperaPorId"}); err != nil {
			t.Fatal(err)
		}
	}
	mudarPrazo := func(x time.Time) {
		e := Edicao{}
		e.Campos.MudarPrazo, e.Campos.Prazo = true, ts(x)
		if _, err := Editar(ctx, pool, equipeDoPool(pool), c.quem(), base, e); err != nil {
			t.Fatal(err)
		}
	}
	prazoDe := func(id pgtype.UUID) (p pgtype.Timestamptz) {
		if err := pool.QueryRow(ctx, `SELECT prazo FROM tarefas WHERE id = $1`, id).Scan(&p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	mudarPrazo(segunda)
	if p := prazoDe(dep); !p.Time.Equal(quinta.Add(-24 * time.Hour)) {
		t.Fatalf("desligada (o padrão) não reagenda: %v", p.Time)
	}
	if _, err := AjustarFuncoes(ctx, pool, c.quem(), noEspaco, c.espaco, map[string]bool{funcaoReagendarDependentes: true}); err != nil {
		t.Fatal(err)
	}
	mudarPrazo(time.Date(2026, 11, 24, 18, 0, 0, 0, FusoSP))
	// a base andou 1 dia útil (segunda → terça): a dependente sai da quarta 18/11 para a quinta 19/11, na mesma hora
	if p := prazoDe(dep); !p.Time.Equal(quinta) {
		t.Fatalf("dependente reagendada = %v, quer %v", p.Time.In(FusoSP), quinta)
	}
	if prazoDe(semPrazo).Valid {
		t.Fatal("dependente sem prazo não ganha prazo")
	}
	var fonte string
	if err := pool.QueryRow(ctx, `SELECT fonte FROM tarefas_historico WHERE tenant_id = $1 AND tarefa_id = $2 AND campo = 'prazo'
		ORDER BY em DESC LIMIT 1`, c.tenant, dep).Scan(&fonte); err != nil || fonte != string(FonteSistema) {
		t.Fatalf("histórico do prazo com fonte sistema: %q %v", fonte, err)
	}
	// a base volta 3 dias úteis (24/11 → 18/11; 20/11 é feriado): a que tem início anda inteira, de 19/11 para 16/11
	mudarPrazo(time.Date(2026, 11, 18, 18, 0, 0, 0, FusoSP))
	var inicio, prazo time.Time
	if err := pool.QueryRow(ctx, `SELECT inicio, prazo FROM tarefas WHERE id = $1`, comInicio).Scan(&inicio, &prazo); err != nil {
		t.Fatal(err)
	}
	if segunda9h := quarta9h.AddDate(0, 0, -2); !inicio.Equal(segunda9h) || !prazo.Equal(segunda9h.Add(9*time.Hour)) {
		t.Fatalf("dependente com início = %v a %v, quer 16/11 das 9 h às 18 h", inicio.In(FusoSP), prazo.In(FusoSP))
	}
}
