package tarefa

import (
	"errors"
	"math/big"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-H contra o Postgres (0144): isolamento de tenant, meta privada, número sequencial concorrente, a forma do
// alvo por tipo, o progresso do alvo Tarefas, o histórico do alvo manual e a importação idempotente.

func num(n int64) pgtype.Numeric { return pgtype.Numeric{Int: big.NewInt(n), Valid: true} }

func valorNum(t *testing.T, n pgtype.Numeric) int64 {
	t.Helper()
	v, err := n.Int64Value()
	if err != nil {
		t.Fatal(err)
	}
	return v.Int64
}

func novaMeta(t *testing.T, q *db.Queries, e escritorio, privada bool) db.Meta {
	t.Helper()
	m, err := q.CriarMeta(t.Context(), db.CriarMetaParams{TenantID: e.tenant, Nome: "Crescer", Privada: privada, CriadoPor: e.usuario})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func novoAlvo(t *testing.T, q *db.Queries, e escritorio, meta pgtype.UUID, p db.CriarAlvoParams) (db.MetasAlvo, error) {
	t.Helper()
	p.TenantID, p.MetaID, p.Nome = e.tenant, meta, "Alvo"
	return q.CriarAlvo(t.Context(), p)
}

// metasDeB cria em B uma meta com um alvo e uma pasta.
func metasDeB(t *testing.T, q *db.Queries, b escritorio) (meta db.Meta, alvo db.MetasAlvo, pasta db.MetasPasta) {
	t.Helper()
	meta = novaMeta(t, q, b, false)
	alvo, err := novoAlvo(t, q, b, meta.ID, db.CriarAlvoParams{Tipo: "tarefas"})
	if err != nil {
		t.Fatal(err)
	}
	pasta, err = q.CriarMetaPasta(t.Context(), db.CriarMetaPastaParams{TenantID: b.tenant, Nome: "Q1"})
	if err != nil {
		t.Fatal(err)
	}
	return meta, alvo, pasta
}

func TestMetasTenantANaoLeB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	metaB, alvoB, pastaB := metasDeB(t, q, b)

	if _, err := q.BuscarMeta(ctx, db.BuscarMetaParams{TenantID: a.tenant, ID: metaB.ID, UsuarioID: a.usuario, VeMetasPrivadas: true}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A buscou a meta de B: %v", err)
	}
	if ms, err := q.ListarMetas(ctx, db.ListarMetasParams{TenantID: a.tenant, UsuarioID: a.usuario, VeMetasPrivadas: true, Limite: 200}); err != nil || len(ms) != 0 {
		t.Fatalf("A listou metas de B: %d (%v)", len(ms), err)
	}
	if _, err := q.BuscarAlvo(ctx, db.BuscarAlvoParams{TenantID: a.tenant, ID: alvoB.ID, UsuarioID: a.usuario, VeMetasPrivadas: true}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A buscou o alvo de B: %v", err)
	}
	if as, err := q.AlvosDasMetas(ctx, db.AlvosDasMetasParams{TenantID: a.tenant, MetaIds: []pgtype.UUID{metaB.ID}}); err != nil || len(as) != 0 {
		t.Fatalf("A leu os alvos de B: %d (%v)", len(as), err)
	}
	if ps, err := q.ListarMetasPastas(ctx, db.ListarMetasPastasParams{TenantID: a.tenant, Limite: 200}); err != nil || len(ps) != 0 {
		t.Fatalf("A listou as pastas de B: %d (%v)", len(ps), err)
	}
	if _, err := q.BuscarMetaPasta(ctx, db.BuscarMetaPastaParams{TenantID: a.tenant, ID: pastaB.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A buscou a pasta de B: %v", err)
	}
}

func TestMetasTenantANaoGravaEmB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	metaB, alvoB, pastaB := metasDeB(t, q, b)
	if _, err := q.EditarMeta(ctx, db.EditarMetaParams{TenantID: a.tenant, ID: metaB.ID, Nome: pgtype.Text{String: "x", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A editou a meta de B: %v", err)
	}
	for nome, apagar := range map[string]func() (int64, error){
		"meta": func() (int64, error) { return q.ApagarMeta(ctx, db.ApagarMetaParams{TenantID: a.tenant, ID: metaB.ID}) },
		"alvo": func() (int64, error) { return q.ApagarAlvo(ctx, db.ApagarAlvoParams{TenantID: a.tenant, ID: alvoB.ID}) },
		"pasta": func() (int64, error) {
			return q.ApagarMetaPasta(ctx, db.ApagarMetaPastaParams{TenantID: a.tenant, ID: pastaB.ID})
		},
	} {
		if n, err := apagar(); err != nil || n != 0 {
			t.Fatalf("A apagou %s de B: %d (%v)", nome, n, err)
		}
	}
	if _, err := novoAlvo(t, q, a, metaB.ID, db.CriarAlvoParams{Tipo: "tarefas"}); codigoPg(err) != "23503" {
		t.Fatalf("alvo de A na meta de B: %v, quer 23503", err)
	}
	if err := q.TrocarDonosMeta(ctx, db.TrocarDonosMetaParams{TenantID: b.tenant, MetaID: metaB.ID, UsuarioIds: []pgtype.UUID{a.usuario}}); codigoPg(err) != "23503" {
		t.Fatalf("pessoa de A como dona da meta de B: %v, quer 23503", err)
	}
	if _, err := q.CriarMeta(ctx, db.CriarMetaParams{TenantID: a.tenant, Nome: "M", PastaID: pastaB.ID}); codigoPg(err) != "23503" {
		t.Fatalf("meta de A na pasta de B: %v, quer 23503", err)
	}
}

func TestMetaPrivadaSoParaDonosCriadorEAdmin(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	caio := outroUsuario(t, pool, e.tenant)
	privada, publica := novaMeta(t, q, e, true), novaMeta(t, q, e, false)
	ve := func(quem pgtype.UUID, admin bool) int {
		t.Helper()
		ms, err := q.ListarMetas(ctx, db.ListarMetasParams{TenantID: e.tenant, UsuarioID: quem, VeMetasPrivadas: admin, Limite: 200})
		if err != nil {
			t.Fatal(err)
		}
		_, err = q.BuscarMeta(ctx, db.BuscarMetaParams{TenantID: e.tenant, ID: privada.ID, UsuarioID: quem, VeMetasPrivadas: admin})
		if (err == nil) != (len(ms) == 2) {
			t.Fatalf("BuscarMeta (%v) e ListarMetas (%d) discordam", err, len(ms))
		}
		return len(ms)
	}

	if n := ve(caio, false); n != 1 {
		t.Fatalf("quem não é dono viu %d metas, quer só a pública", n)
	}
	if n := ve(caio, true); n != 2 {
		t.Fatalf("o admin viu %d, quer 2", n)
	}
	if n := ve(e.usuario, false); n != 2 {
		t.Fatalf("quem criou viu %d, quer 2", n)
	}
	if err := q.TrocarDonosMeta(ctx, db.TrocarDonosMetaParams{TenantID: e.tenant, MetaID: privada.ID, UsuarioIds: []pgtype.UUID{caio}}); err != nil {
		t.Fatal(err)
	}
	if n := ve(caio, false); n != 2 {
		t.Fatalf("o dono viu %d, quer 2", n)
	}
	m, err := q.BuscarMeta(ctx, db.BuscarMetaParams{TenantID: e.tenant, ID: publica.ID, UsuarioID: caio})
	if err != nil || m.DoUsuario {
		t.Fatalf("do_usuario na pública de outro: %+v (%v), quer falso", m, err)
	}
	alvo, err := novoAlvo(t, q, e, privada.ID, db.CriarAlvoParams{Tipo: "sim_nao"})
	if err != nil {
		t.Fatal(err)
	}
	if err := q.TrocarDonosMeta(ctx, db.TrocarDonosMetaParams{TenantID: e.tenant, MetaID: privada.ID, UsuarioIds: []pgtype.UUID{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.BuscarAlvo(ctx, db.BuscarAlvoParams{TenantID: e.tenant, ID: alvo.ID, UsuarioID: caio}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("quem deixou de ser dono buscou o alvo da privada: %v", err)
	}
}

func TestNumeroDaMetaConcorrenteNaoRepete(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	const n = 20
	numeros := make(chan int32, n)
	erros := make(chan error, n)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			m, err := q.CriarMeta(t.Context(), db.CriarMetaParams{TenantID: e.tenant, Nome: "M"})
			numeros <- m.Numero
			erros <- err
		})
	}
	wg.Wait()
	close(numeros)
	close(erros)
	for err := range erros {
		if err != nil {
			t.Fatal(err)
		}
	}
	vistos := map[int32]bool{}
	for v := range numeros {
		if vistos[v] || v < 1 || v > n {
			t.Fatalf("número %d repetido ou fora de 1..%d", v, n)
		}
		vistos[v] = true
	}

	chave := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	p := db.CriarMetaParams{TenantID: e.tenant, Nome: "Com chave", Chave: chave}
	if m, err := q.CriarMeta(t.Context(), p); err != nil || m.Numero != n+1 {
		t.Fatalf("com chave: %+v (%v), quer %d", m, err, n+1)
	}
	if _, err := q.CriarMeta(t.Context(), p); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("chave repetida: %v, quer sem linha", err)
	}
	if m := novaMeta(t, q, e, false); m.Numero != n+2 {
		t.Fatalf("depois da chave repetida: %d, quer %d (a repetida não gasta número)", m.Numero, n+2)
	}
	outro := novoEscritorio(t, pool)
	if m := novaMeta(t, q, outro, false); m.Numero != 1 {
		t.Fatalf("o outro tenant começa em %d, quer 1", m.Numero)
	}
}

func TestAlvoTemUmaFormaPorTipo(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	meta := novaMeta(t, q, e, false).ID
	for nome, p := range map[string]db.CriarAlvoParams{
		"número sem alvo":      {Tipo: "numero", Inicio: num(0)},
		"número com feito":     {Tipo: "numero", Inicio: num(0), Alvo: num(10), Feito: pgtype.Bool{Bool: true, Valid: true}},
		"moeda fora do ISO":    {Tipo: "moeda", Inicio: num(0), Alvo: num(10), Unidade: pgtype.Text{String: "real", Valid: true}},
		"sim/não com unidade":  {Tipo: "sim_nao", Unidade: pgtype.Text{String: "un", Valid: true}},
		"tarefas com alvo":     {Tipo: "tarefas", Alvo: num(10)},
		"tipo desconhecido":    {Tipo: "porcentagem"},
		"unidade de 21 letras": {Tipo: "numero", Inicio: num(0), Alvo: num(1), Unidade: pgtype.Text{String: "abcdefghijklmnopqrstu", Valid: true}},
	} {
		if _, err := novoAlvo(t, q, e, meta, p); codigoPg(err) != "23514" {
			t.Errorf("%s: %v, quer 23514", nome, err)
		}
	}

	moeda, err := novoAlvo(t, q, e, meta, db.CriarAlvoParams{Tipo: "moeda", Inicio: num(100), Alvo: num(50)})
	if err != nil || moeda.Unidade.String != "BRL" || valorNum(t, moeda.Atual) != 100 {
		t.Fatalf("moeda: %+v (%v), quer BRL e atual no início (meta de reduzir aceita)", moeda, err)
	}
	simNao, err := novoAlvo(t, q, e, meta, db.CriarAlvoParams{Tipo: "sim_nao"})
	if err != nil || !simNao.Feito.Valid || simNao.Feito.Bool {
		t.Fatalf("sim/não: %+v (%v), quer feito falso", simNao, err)
	}
	if _, err := q.EditarAlvo(t.Context(), db.EditarAlvoParams{TenantID: e.tenant, ID: simNao.ID, Alvo: num(3)}); codigoPg(err) != "23514" {
		t.Fatalf("alvo num sim/não: %v, quer 23514", err)
	}
}

// listaDoEspaco cria um espaço (privado ou não) com uma lista.
func listaDoEspaco(t *testing.T, pool *pgxpool.Pool, e escritorio, privado bool) (espaco, lista pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	if err := pool.QueryRow(ctx, `INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, 'E', $2, 'a') RETURNING id`,
		e.tenant, privado).Scan(&espaco); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'L', 'a') RETURNING id`,
		e.tenant, espaco).Scan(&lista); err != nil {
		t.Fatal(err)
	}
	return espaco, lista
}

func tarefaNaLista(t *testing.T, pool *pgxpool.Pool, e escritorio, lista pgtype.UUID, concluida, arquivada bool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tarefas (tenant_id, descricao, origem, motivo, lista_id, status,
			concluida_em, arquivada_em)
		VALUES ($1, 'T', 'pessoa', 'm', $2, CASE WHEN $3 THEN 'concluida' ELSE 'pendente' END,
			CASE WHEN $3 THEN now() END, CASE WHEN $4 THEN now() END) RETURNING id`,
		e.tenant, lista, concluida, arquivada).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func progresso(t *testing.T, q *db.Queries, e escritorio, quem, alvo pgtype.UUID, vePrivados bool) (int64, int64) {
	t.Helper()
	rs, err := q.ProgressoDosAlvosTarefas(t.Context(), db.ProgressoDosAlvosTarefasParams{TenantID: e.tenant,
		AlvoIds: []pgtype.UUID{alvo}, UsuarioID: quem, VeEspacosPrivados: vePrivados})
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) == 0 {
		return 0, 0
	}
	return rs[0].Concluidas, rs[0].Total
}

func TestProgressoDoAlvoTarefasContaSoAsVisiveis(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	caio := outroUsuario(t, pool, e.tenant)
	_, lista := listaDoEspaco(t, pool, e, true)
	aberta := tarefaNaLista(t, pool, e, lista, false, false)
	tarefaNaLista(t, pool, e, lista, true, false)
	tarefaNaLista(t, pool, e, lista, true, true)
	meta := novaMeta(t, q, e, false).ID
	daLista, err := novoAlvo(t, q, e, meta, db.CriarAlvoParams{Tipo: "tarefas", ListaID: lista})
	if err != nil {
		t.Fatal(err)
	}

	if c, n := progresso(t, q, e, e.usuario, daLista.ID, true); c != 1 || n != 2 {
		t.Fatalf("da lista: %d de %d, quer 1 de 2 (a arquivada não conta)", c, n)
	}
	if c, n := progresso(t, q, e, caio, daLista.ID, false); n != 0 {
		t.Fatalf("fora do espaço privado: %d de %d, quer 0 de 0", c, n)
	}
	if _, err := pool.Exec(ctx, `UPDATE tarefas SET status = 'concluida', concluida_em = now() WHERE tenant_id = $1 AND id = $2`,
		e.tenant, aberta); err != nil {
		t.Fatal(err)
	}
	if c, n := progresso(t, q, e, e.usuario, daLista.ID, true); c != 2 || n != 2 {
		t.Fatalf("depois de concluir: %d de %d, quer 2 de 2", c, n)
	}

	escolhidas, err := novoAlvo(t, q, e, meta, db.CriarAlvoParams{Tipo: "tarefas"})
	if err != nil {
		t.Fatal(err)
	}
	solta := tarefaNaLista(t, pool, e, pgtype.UUID{}, false, false)
	if err := q.TrocarTarefasDoAlvo(ctx, db.TrocarTarefasDoAlvoParams{TenantID: e.tenant, AlvoID: escolhidas.ID,
		TarefaIds: []pgtype.UUID{solta, aberta}}); err != nil {
		t.Fatal(err)
	}
	if c, n := progresso(t, q, e, caio, escolhidas.ID, false); c != 0 || n != 1 {
		t.Fatalf("escolhidas, sem ver o privado: %d de %d, quer 0 de 1", c, n)
	}
	if _, err := q.EditarAlvo(ctx, db.EditarAlvoParams{TenantID: e.tenant, ID: escolhidas.ID, MudarLista: true, ListaID: lista}); err != nil {
		t.Fatal(err)
	}
	if ts, err := q.TarefasDosAlvos(ctx, db.TarefasDosAlvosParams{TenantID: e.tenant, AlvoIds: []pgtype.UUID{escolhidas.ID}}); err != nil || len(ts) != 0 {
		t.Fatalf("ao trocar para a lista, as escolhidas ficaram: %d (%v)", len(ts), err)
	}
}
