package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-H contra o Postgres (0144): atualizar o alvo manual grava o histórico, e a importação é idempotente pelo mapa.

func TestAtualizarAlvoGravaOHistorico(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	meta := novaMeta(t, q, e, false).ID
	alvo, err := novoAlvo(t, q, e, meta, db.CriarAlvoParams{Tipo: "numero", Inicio: num(0), Alvo: num(10)})
	if err != nil {
		t.Fatal(err)
	}
	chave := pgtype.UUID{Bytes: [16]byte{7}, Valid: true}
	p := db.AtualizarAlvoParams{TenantID: e.tenant, AlvoID: alvo.ID, Atual: num(4), UsuarioID: e.usuario, Chave: chave,
		Nota: pgtype.Text{String: "quatro fechados", Valid: true}}

	h, err := q.AtualizarAlvo(ctx, p)
	if err != nil || valorNum(t, h.Atual) != 4 || h.Feito.Valid {
		t.Fatalf("atualizar: %+v (%v)", h, err)
	}
	p.Atual = num(9)
	if _, err := q.AtualizarAlvo(ctx, p); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("chave repetida: %v, quer sem linha", err)
	}
	if _, err := q.AtualizacaoPorChave(ctx, db.AtualizacaoPorChaveParams{TenantID: e.tenant, AlvoID: alvo.ID, Chave: chave}); err != nil {
		t.Fatal(err)
	}
	a, err := q.BuscarAlvo(ctx, db.BuscarAlvoParams{TenantID: e.tenant, ID: alvo.ID, UsuarioID: e.usuario})
	if err != nil || valorNum(t, a.MetasAlvo.Atual) != 4 {
		t.Fatalf("a chave repetida mudou o atual: %+v (%v)", a.MetasAlvo, err)
	}
	hs, err := q.HistoricoDosAlvos(ctx, db.HistoricoDosAlvosParams{TenantID: e.tenant, AlvoIds: []pgtype.UUID{alvo.ID}, PorAlvo: 50})
	if err != nil || len(hs) != 1 || hs[0].UsuarioNome.String != "Dra. Ana" {
		t.Fatalf("histórico: %+v (%v), quer 1 linha com o nome", hs, err)
	}
}

func TestAtualizarAlvoSoComOValorDoTipo(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	meta := novaMeta(t, q, e, false).ID
	numero, err := novoAlvo(t, q, e, meta, db.CriarAlvoParams{Tipo: "numero", Alvo: num(10)})
	if err != nil {
		t.Fatal(err)
	}
	simNao, err := novoAlvo(t, q, e, meta, db.CriarAlvoParams{Tipo: "sim_nao"})
	if err != nil {
		t.Fatal(err)
	}
	tarefas, err := novoAlvo(t, q, e, meta, db.CriarAlvoParams{Tipo: "tarefas"})
	if err != nil {
		t.Fatal(err)
	}
	feito := pgtype.Bool{Bool: true, Valid: true}
	for nome, errado := range map[string]db.AtualizarAlvoParams{
		"feito no número":  {TenantID: e.tenant, AlvoID: numero.ID, Feito: feito},
		"atual no sim/não": {TenantID: e.tenant, AlvoID: simNao.ID, Atual: num(1)},
		"alvo tarefas":     {TenantID: e.tenant, AlvoID: tarefas.ID, Atual: num(1)},
		"outro tenant":     {TenantID: novoEscritorio(t, pool).tenant, AlvoID: numero.ID, Atual: num(1)},
	} {
		if _, err := q.AtualizarAlvo(ctx, errado); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: %v, quer sem linha", nome, err)
		}
	}
	if h, err := q.AtualizarAlvo(ctx, db.AtualizarAlvoParams{TenantID: e.tenant, AlvoID: simNao.ID, Feito: feito}); err != nil || !h.Feito.Bool {
		t.Fatalf("sim/não: %+v (%v)", h, err)
	}
}

func TestImportarMetasEIdempotentePeloMapa(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	var importacao pgtype.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome)
		VALUES ($1, 'clickup', '9001', 'Escritório') RETURNING id`, e.tenant).Scan(&importacao); err != nil {
		t.Fatal(err)
	}

	for rodada := range 2 {
		criado := rodada == 0
		pasta, err := q.ImportarMetaPasta(ctx, db.ImportarMetaPastaParams{TenantID: e.tenant, Fonte: "clickup",
			IDExterno: "f1", Nome: "Q1", ImportacaoID: importacao})
		if err != nil || pasta.Criado != criado {
			t.Fatalf("rodada %d, pasta: %+v (%v)", rodada, pasta, err)
		}
		meta, err := q.ImportarMeta(ctx, db.ImportarMetaParams{TenantID: e.tenant, Fonte: "clickup", IDExterno: "g1",
			PastaID: pasta.ID, Nome: "Crescer", Cor: pgtype.Text{String: "#112233", Valid: true}, ImportacaoID: importacao})
		if err != nil || meta.Criado != criado {
			t.Fatalf("rodada %d, meta: %+v (%v)", rodada, meta, err)
		}
		alvo, err := q.ImportarMetaAlvo(ctx, db.ImportarMetaAlvoParams{TenantID: e.tenant, Fonte: "clickup",
			IDExterno: "k1", MetaID: meta.ID, Nome: "Contratos", Tipo: "moeda", Inicio: num(0),
			Alvo: num(1000), Atual: num(int64(100 * (rodada + 1))), Unidade: pgtype.Text{String: "BRL", Valid: true},
			ImportacaoID: importacao})
		if err != nil || alvo.Criado != criado {
			t.Fatalf("rodada %d, alvo: %+v (%v)", rodada, alvo, err)
		}
	}
	var metas, alvos, numero, atual int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM metas WHERE tenant_id = $1),
			(SELECT count(*) FROM metas_alvos WHERE tenant_id = $1), (SELECT max(numero) FROM metas WHERE tenant_id = $1),
			(SELECT max(atual)::int FROM metas_alvos WHERE tenant_id = $1)`, e.tenant).Scan(&metas, &alvos, &numero, &atual); err != nil {
		t.Fatal(err)
	}
	if metas != 1 || alvos != 1 || numero != 1 || atual != 200 {
		t.Fatalf("depois de duas rodadas: %d metas, %d alvos, número %d, atual %d; quer 1, 1, 1 e 200", metas, alvos, numero, atual)
	}
	if m := novaMeta(t, q, e, false); m.Numero != 2 {
		t.Fatalf("a atualizada gastou número: a próxima é %d, quer 2", m.Numero)
	}
}
