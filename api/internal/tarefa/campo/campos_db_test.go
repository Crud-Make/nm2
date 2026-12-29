package campo

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-C contra o Postgres: CHECKs e nome único da 0136, lixeira com valores e limpeza da opção removida.

func TestCamposChecks(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	arv := novaArvoreCampos(t, q, e)
	base := db.CriarCampoParams{TenantID: e.tenant, Nome: "Fase", Tipo: "texto", Config: []byte(`{}`)}

	recusados := map[string]func(p *db.CriarCampoParams){
		"tipo botão (fica para a 055-E)": func(p *db.CriarCampoParams) { p.Tipo = "botao" },
		"tipo IA (fica para a 055-L)":    func(p *db.CriarCampoParams) { p.Tipo = "preenchido_ia" },
		"dois donos":                     func(p *db.CriarCampoParams) { p.EspacoID, p.ListaID = arv.espaco, arv.lista1 },
		"três donos":                     func(p *db.CriarCampoParams) { p.EspacoID, p.PastaID, p.ListaID = arv.espaco, arv.pasta, arv.lista1 },
		"config que não é objeto":        func(p *db.CriarCampoParams) { p.Config = []byte(`[]`) },
		"nome em branco":                 func(p *db.CriarCampoParams) { p.Nome = "  " },
	}
	for caso, muda := range recusados {
		p := base
		muda(&p)
		if _, err := q.CriarCampo(ctx, p); codigoPg(err) != "23514" {
			t.Errorf("%s entrou: %v", caso, err)
		}
	}
	for _, tipo := range []string{"texto", "texto_longo", "numero", "moeda", "data", "lista_suspensa", "etiquetas", "caixa",
		"email", "telefone", "url", "pessoas", "arquivos", "avaliacao", "progresso", "local", "formula", "relacao", "votacao"} {
		novoCampo(t, q, e, "Campo "+tipo, db.CriarCampoParams{Tipo: tipo, PastaID: arv.pasta})
	}
}

func TestCampoNomeUnicoPorDonoForaDaLixeira(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	arv := novaArvoreCampos(t, q, e)
	escritorio := novoCampo(t, q, e, "Valor da causa", db.CriarCampoParams{})

	if _, err := q.CriarCampo(ctx, db.CriarCampoParams{TenantID: e.tenant, Nome: "VALOR DA CAUSA", Tipo: "moeda", Config: []byte(`{}`)}); codigoPg(err) != "23505" {
		t.Fatalf("nome repetido no escritório entrou: %v", err)
	}
	// O mesmo nome em outro dono vale.
	novoCampo(t, q, e, "Valor da causa", db.CriarCampoParams{EspacoID: arv.espaco})
	novoCampo(t, q, e, "Valor da causa", db.CriarCampoParams{ListaID: arv.lista1})
	novoCampo(t, q, e, "Valor da causa", db.CriarCampoParams{ListaID: arv.lista2})

	// Na lixeira não conta: o nome volta a ficar livre, e restaurar com o nome ocupado é 23505.
	if n, err := q.ApagarCampo(ctx, db.ApagarCampoParams{TenantID: e.tenant, ID: escritorio.ID}); err != nil || n != 1 {
		t.Fatalf("apagar campo sem valores: %v %d", err, n)
	}
	novo := novoCampo(t, q, e, "valor da causa", db.CriarCampoParams{})
	if _, err := q.RestaurarCampo(ctx, db.RestaurarCampoParams{TenantID: e.tenant, ID: escritorio.ID}); codigoPg(err) != "23505" {
		t.Fatalf("restaurou com o nome ocupado: %v", err)
	}
	if _, err := q.EditarCampo(ctx, db.EditarCampoParams{TenantID: e.tenant, ID: novo.ID, Nome: pgtype.Text{String: "Valor pedido", Valid: true}}); err != nil {
		t.Fatal(err)
	}
	if r, err := q.RestaurarCampo(ctx, db.RestaurarCampoParams{TenantID: e.tenant, ID: escritorio.ID}); err != nil || r.ApagadoEm.Valid {
		t.Fatalf("restaurar: %v %+v", err, r.ApagadoEm)
	}
}

func TestApagarCampoComValoresPedeConfirmarEGuardaOsValores(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	campo := novoCampo(t, q, e, "Comarca", db.CriarCampoParams{})
	tarefa := criar(t, q, e, db.CriarTarefaParams{}).ID
	gravarValor(t, q, e, tarefa, campo.ID, `"Recife"`)

	if n, err := q.ApagarCampo(ctx, db.ApagarCampoParams{TenantID: e.tenant, ID: campo.ID}); err != nil || n != 0 {
		t.Fatalf("apagou campo com valores sem confirmar: %v %d", err, n)
	}
	if n, err := q.ApagarCampo(ctx, db.ApagarCampoParams{TenantID: e.tenant, ID: campo.ID, Confirmar: true}); err != nil || n != 1 {
		t.Fatalf("apagar confirmado: %v %d", err, n)
	}
	if cs, err := q.ListarCampos(ctx, db.ListarCamposParams{TenantID: e.tenant, Apagados: true}); err != nil || len(cs) != 1 {
		t.Fatalf("lixeira: %v %d", err, len(cs))
	}
	if _, err := q.RestaurarCampo(ctx, db.RestaurarCampoParams{TenantID: e.tenant, ID: campo.ID}); err != nil {
		t.Fatal(err)
	}
	if vs, err := q.ValoresDaTarefa(ctx, db.ValoresDaTarefaParams{TenantID: e.tenant, TarefaID: tarefa}); err != nil || len(vs) != 1 || string(vs[0].Valor) != `"Recife"` {
		t.Fatalf("o valor não voltou com o campo: %v %+v", err, vs)
	}
}

func TestLimparOpcaoRemovidaDosValores(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	etiquetas := novoCampo(t, q, e, "Etiquetas", db.CriarCampoParams{Tipo: "etiquetas"})
	suspensa := novoCampo(t, q, e, "Fase", db.CriarCampoParams{Tipo: "lista_suspensa"})
	t1, t2, t3 := criar(t, q, e, db.CriarTarefaParams{}).ID, criar(t, q, e, db.CriarTarefaParams{}).ID, criar(t, q, e, db.CriarTarefaParams{}).ID
	gravarValor(t, q, e, t1, etiquetas.ID, `["a", "b"]`)
	gravarValor(t, q, e, t2, etiquetas.ID, `["a"]`)
	gravarValor(t, q, e, t3, etiquetas.ID, `["c"]`)
	gravarValor(t, q, e, t1, suspensa.ID, `"a"`)
	gravarValor(t, q, e, t2, suspensa.ID, `"b"`)

	rs, err := q.LimparOpcoesRemovidas(ctx, db.LimparOpcoesRemovidasParams{TenantID: e.tenant, CampoID: etiquetas.ID,
		Opcoes: []string{"a"}, AutorID: e.usuario, Fonte: "pessoa"})
	if err != nil || len(rs) != 2 {
		t.Fatalf("limpar etiquetas: %v %d", err, len(rs))
	}
	if v1, v2, v3 := valorDe(t, pool, e, t1, etiquetas.ID), valorDe(t, pool, e, t2, etiquetas.ID), valorDe(t, pool, e, t3, etiquetas.ID); v1 != `["b"]` || v2 != "" || v3 != `["c"]` {
		t.Fatalf("etiquetas depois: %q %q %q", v1, v2, v3)
	}
	if _, err := q.LimparOpcoesRemovidas(ctx, db.LimparOpcoesRemovidasParams{TenantID: e.tenant, CampoID: suspensa.ID,
		Opcoes: []string{"a"}, Fonte: "pessoa"}); err != nil {
		t.Fatal(err)
	}
	if v1, v2 := valorDe(t, pool, e, t1, suspensa.ID), valorDe(t, pool, e, t2, suspensa.ID); v1 != "" || v2 != `"b"` {
		t.Fatalf("lista suspensa depois: %q %q", v1, v2)
	}
	var linhas int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1 AND campo = 'campo:' || $2::uuid
		AND ((tarefa_id = $3 AND depois = '["b"]') OR (tarefa_id = $4 AND depois IS NULL))`,
		e.tenant, etiquetas.ID, t1, t2).Scan(&linhas); err != nil || linhas != 2 {
		t.Fatalf("histórico da limpeza: %v %d", err, linhas)
	}
}
