package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-D contra o Postgres: tenant, CHECKs e índices únicos da 0137, padrões da lista e limite de andamento.

func novaVisualizacao(t *testing.T, q *db.Queries, e escritorio, nome string, p db.CriarVisualizacaoParams) db.Visualizaco {
	t.Helper()
	p.TenantID, p.Nome, p.CriadaPor = e.tenant, nome, e.usuario
	if p.Tipo == "" {
		p.Tipo = "lista"
	}
	if p.Config == nil {
		p.Config = []byte(`{}`)
	}
	v, err := q.CriarVisualizacao(t.Context(), p)
	if err != nil {
		t.Fatalf("criar visualização %s: %v", nome, err)
	}
	return v
}

func TestVisualizacoesTenantANaoVeNemMexeEmB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	arvB := novaArvoreCampos(t, q, b)
	visB := novaVisualizacao(t, q, b, "Prazos da semana", db.CriarVisualizacaoParams{ListaID: arvB.lista1})
	novaVisualizacao(t, q, b, "Tudo", db.CriarVisualizacaoParams{})

	if vs, err := q.ListarVisualizacoes(ctx, db.ListarVisualizacoesParams{TenantID: a.tenant, UsuarioID: a.usuario, ListaID: arvB.lista1}); err != nil || len(vs) != 0 {
		t.Fatalf("A listou as da lista de B: %v %d", err, len(vs))
	}
	if vs, err := q.ListarVisualizacoes(ctx, db.ListarVisualizacoesParams{TenantID: a.tenant, UsuarioID: a.usuario}); err != nil || len(vs) != 0 {
		t.Fatalf("A listou as do escritório de B: %v %d", err, len(vs))
	}
	if _, err := q.BuscarVisualizacao(ctx, db.BuscarVisualizacaoParams{TenantID: a.tenant, ID: visB.ID, UsuarioID: a.usuario}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A buscou a de B: %v", err)
	}
	if _, err := q.EditarVisualizacao(ctx, db.EditarVisualizacaoParams{TenantID: a.tenant, ID: visB.ID, UsuarioID: a.usuario, VeTodos: true,
		Nome: pgtype.Text{String: "Invadida", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A editou a de B: %v", err)
	}
	if _, err := q.TrocarPadraoVisualizacao(ctx, db.TrocarPadraoVisualizacaoParams{TenantID: a.tenant, ID: visB.ID, UsuarioID: a.usuario, VeTodos: true, Padrao: true}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A marcou a padrão de B: %v", err)
	}
	if n, err := q.ApagarVisualizacao(ctx, db.ApagarVisualizacaoParams{TenantID: a.tenant, ID: visB.ID, UsuarioID: a.usuario, VeTodos: true}); err != nil || n != 0 {
		t.Fatalf("A apagou a de B: %v %d", err, n)
	}
	if n, err := q.CriarVisualizacoesPadrao(ctx, db.CriarVisualizacoesPadraoParams{TenantID: a.tenant, ListaIds: []pgtype.UUID{arvB.lista2},
		ConfigLista: []byte(`{}`), ConfigQuadro: []byte(`{}`)}); err != nil || n != 0 {
		t.Fatalf("A criou as padrões na lista de B: %v %d", err, n)
	}
	_, err := q.CriarVisualizacao(ctx, db.CriarVisualizacaoParams{TenantID: a.tenant, Tipo: "lista", Nome: "X", ListaID: arvB.lista1, Config: []byte(`{}`)})
	if codigoPg(err) != "23503" {
		t.Fatalf("visualização de A na lista de B: %v", err)
	}
	if v, err := q.BuscarVisualizacao(ctx, db.BuscarVisualizacaoParams{TenantID: b.tenant, ID: visB.ID, UsuarioID: b.usuario}); err != nil || v.Nome != "Prazos da semana" {
		t.Fatalf("a de B mudou: %v %q", err, v.Nome)
	}
}

func TestVisualizacaoChecksDoDonoEDaMinhas(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	arv := novaArvoreCampos(t, db.New(pool), e)
	casos := map[string]struct {
		sql string
		no  pgtype.UUID
	}{
		"dois donos":      {`INSERT INTO visualizacoes (tenant_id, tipo, nome, espaco_id, lista_id) VALUES ($1, 'lista', 'X', $2, $2)`, arv.lista1},
		"minhas na lista": {`INSERT INTO visualizacoes (tenant_id, tipo, nome, lista_id, minhas) VALUES ($1, 'lista', 'X', $2, true)`, arv.lista1},
		"tipo errado":     {`INSERT INTO visualizacoes (tenant_id, tipo, nome, espaco_id) VALUES ($1, 'mapa', 'X', $2)`, arv.espaco},
		"nome vazio":      {`INSERT INTO visualizacoes (tenant_id, tipo, nome, espaco_id) VALUES ($1, 'lista', ' ', $2)`, arv.espaco},
	}
	for nome, c := range casos {
		if _, err := pool.Exec(ctx, c.sql, e.tenant, c.no); codigoPg(err) != "23514" {
			t.Errorf("%s: esperava 23514, veio %v", nome, err)
		}
	}
}

func TestVisualizacaoUmaPadraoPorDono(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	arv := novaArvoreCampos(t, q, e)
	padrao := `INSERT INTO visualizacoes (tenant_id, tipo, nome, lista_id, padrao) VALUES ($1, $2, 'P', $3, true)`
	if _, err := pool.Exec(ctx, padrao, e.tenant, "lista", arv.lista1); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, padrao, e.tenant, "quadro", arv.lista1); codigoPg(err) != "23505" {
		t.Fatalf("segunda padrão na lista: %v", err)
	}
	if _, err := pool.Exec(ctx, padrao, e.tenant, "lista", arv.lista2); err != nil {
		t.Fatalf("padrão em outra lista: %v", err)
	}
	escritorio := `INSERT INTO visualizacoes (tenant_id, tipo, nome, padrao) VALUES ($1, 'lista', 'Tudo', true)`
	if _, err := pool.Exec(ctx, escritorio, e.tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, escritorio, e.tenant); codigoPg(err) != "23505" {
		t.Fatalf("segunda padrão do escritório: %v", err)
	}

	nova := novaVisualizacao(t, q, e, "Quadro novo", db.CriarVisualizacaoParams{Tipo: "quadro", ListaID: arv.lista1})
	if v, err := q.TrocarPadraoVisualizacao(ctx, db.TrocarPadraoVisualizacaoParams{TenantID: e.tenant, ID: nova.ID, UsuarioID: e.usuario, Padrao: true}); err != nil || !v.Padrao {
		t.Fatalf("trocar a padrão: %v", err)
	}
	var padroes int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM visualizacoes WHERE tenant_id = $1 AND lista_id = $2 AND padrao`,
		e.tenant, arv.lista1).Scan(&padroes); err != nil || padroes != 1 {
		t.Fatalf("padrões na lista depois da troca: %d (%v)", padroes, err)
	}
}

func TestVisualizacoesPadraoDaListaIdempotentes(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	arv := novaArvoreCampos(t, q, e)
	p := db.CriarVisualizacoesPadraoParams{TenantID: e.tenant, ListaIds: []pgtype.UUID{arv.lista1, arv.lista2},
		ConfigLista: []byte(`{}`), ConfigQuadro: []byte(`{"agruparPor":{"tipo":"status"}}`)}
	for i, esperado := range []int64{4, 0} {
		if n, err := q.CriarVisualizacoesPadrao(ctx, p); err != nil || n != esperado {
			t.Fatalf("rodada %d: %v %d", i+1, err, n)
		}
	}
	vs, err := q.ListarVisualizacoes(ctx, db.ListarVisualizacoesParams{TenantID: e.tenant, UsuarioID: e.usuario, ListaID: arv.lista1})
	if err != nil || len(vs) != 2 || vs[0].Tipo != "lista" || !vs[0].Padrao || vs[1].Tipo != "quadro" || vs[1].Padrao {
		t.Fatalf("padrões da lista: %v %+v", err, vs)
	}
}

func TestMinhasTarefasUmaPorUsuario(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	p := db.CriarMinhasTarefasParams{TenantID: e.tenant, UsuarioID: e.usuario, Config: []byte(`{}`)}
	for range 2 {
		if err := q.CriarMinhasTarefas(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO visualizacoes (tenant_id, tipo, nome, minhas, criada_por)
		VALUES ($1, 'lista', 'Outra', true, $2)`, e.tenant, e.usuario); codigoPg(err) != "23505" {
		t.Fatalf("segunda Minhas tarefas: %v", err)
	}
	m, err := q.BuscarMinhasTarefas(ctx, db.BuscarMinhasTarefasParams{TenantID: e.tenant, UsuarioID: e.usuario})
	if err != nil || !m.Privada || m.Nome != "Minhas tarefas" {
		t.Fatalf("Minhas tarefas: %v %+v", err, m)
	}
	outro := novoEscritorio(t, pool)
	if vs, err := q.ListarVisualizacoes(ctx, db.ListarVisualizacoesParams{TenantID: outro.tenant, UsuarioID: outro.usuario}); err != nil || len(vs) != 0 {
		t.Fatalf("outro escritório viu a Minhas tarefas: %v %d", err, len(vs))
	}
}

func TestVisualizacaoPrivadaEProtegida(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	var colega pgtype.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'c' || uuidv7() || '@teste.br', 'Colega', 'atendente', 'x') RETURNING id`, e.tenant).Scan(&colega); err != nil {
		t.Fatal(err)
	}
	privada := novaVisualizacao(t, q, e, "Minha", db.CriarVisualizacaoParams{Privada: true})
	protegida := novaVisualizacao(t, q, e, "Da equipe", db.CriarVisualizacaoParams{Protegida: true})
	if _, err := q.BuscarVisualizacao(ctx, db.BuscarVisualizacaoParams{TenantID: e.tenant, ID: privada.ID, UsuarioID: colega}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("o colega viu a privada: %v", err)
	}
	if n, err := q.ApagarVisualizacao(ctx, db.ApagarVisualizacaoParams{TenantID: e.tenant, ID: protegida.ID, UsuarioID: colega}); err != nil || n != 0 {
		t.Fatalf("o atendente apagou a protegida: %v %d", err, n)
	}
	if _, err := q.EditarVisualizacao(ctx, db.EditarVisualizacaoParams{TenantID: e.tenant, ID: protegida.ID, UsuarioID: colega, VeTodos: true,
		Fixada: pgtype.Bool{Bool: true, Valid: true}}); err != nil {
		t.Fatalf("o gestor não editou a protegida da equipe: %v", err)
	}
}

func TestLimiteAndamentoDe1a999(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	espaco := novaArvoreCampos(t, q, e).espaco
	gravar := func(limite int32) error {
		_, err := q.GravarStatusDoDono(ctx, db.GravarStatusDoDonoParams{TenantID: e.tenant, EspacoID: espaco,
			Ids: []pgtype.UUID{{}, {}}, Nomes: []string{"A fazer", "Feito"}, Cores: []string{"#6b7280", "#22c55e"},
			Grupos: []string{"nao_iniciado", "fechado"}, Ordens: []int32{0, 1}, Limites: []int32{limite, 0}})
		return err
	}
	for _, fora := range []int32{-1, 1000} {
		if err := gravar(fora); codigoPg(err) != "23514" {
			t.Errorf("limite %d: esperava 23514, veio %v", fora, err)
		}
	}
	if err := gravar(999); err != nil {
		t.Fatal(err)
	}
	ss, err := q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: e.tenant, Dono: espaco})
	if err != nil || len(ss) != 2 || ss[0].LimiteAndamento.Int32 != 999 || ss[1].LimiteAndamento.Valid {
		t.Fatalf("limites gravados: %v %+v", err, ss)
	}
}

func TestCamposDaConsultaTenantANaoLeB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	arvB, campoB, tarefaB := semearB(t, q, b)
	listas, campos, tarefas := []pgtype.UUID{arvB.lista1, arvB.lista2}, []pgtype.UUID{campoB.ID}, []pgtype.UUID{tarefaB}
	contar := func(e escritorio) [4]int {
		cs, err1 := q.CamposPorIds(ctx, db.CamposPorIdsParams{TenantID: e.tenant, Ids: campos})
		vs, err2 := q.CamposEmVigorDasListas(ctx, db.CamposEmVigorDasListasParams{TenantID: e.tenant, ListaIds: listas, CampoIds: campos})
		vals, err3 := q.ValoresDasTarefas(ctx, db.ValoresDasTarefasParams{TenantID: e.tenant, TarefaIds: tarefas, CampoIds: campos})
		votos, err4 := q.VotosDasTarefas(ctx, db.VotosDasTarefasParams{TenantID: e.tenant, TarefaIds: tarefas, CampoIds: campos})
		if err := errors.Join(err1, err2, err3, err4); err != nil {
			t.Fatal(err)
		}
		return [4]int{len(cs), len(vs), len(vals), len(votos)}
	}
	if n := contar(a); n != [4]int{} {
		t.Fatalf("A leu os campos da consulta de B: %v", n)
	}
	// O campo é do espaço: vale nas duas listas, e o acrescentado à lista2 não repete o par.
	if n := contar(b); n != [4]int{1, 2, 1, 1} {
		t.Fatalf("B leu os próprios campos: %v", n)
	}
}
