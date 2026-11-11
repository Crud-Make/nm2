package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// cenarioLote: dois escritórios e, em A, um segundo contato e um segundo usuário; a transação fica para o SQL cru.
type cenarioLote struct {
	tx                   pgx.Tx
	q                    *db.Queries
	a, b                 escritorio
	outroContato, colega pgtype.UUID
}

func prepararCenarioLote(t *testing.T) cenarioLote {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	c := cenarioLote{tx: tx, q: db.New(tx), a: novoEscritorio(t, tx), b: novoEscritorio(t, tx)}
	err = tx.QueryRow(t.Context(), `WITH ct AS (INSERT INTO contatos (tenant_id, canal, id_externo)
			VALUES ($1, 'whatsapp', uuidv7()::text) RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@x.com', 'u2', 'atendente', 'h') RETURNING id)
		SELECT ct.id, us.id FROM ct, us`, c.a.tenant).Scan(&c.outroContato, &c.colega)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func (c cenarioLote) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := c.tx.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (c cenarioLote) loteAnalise(t *testing.T, chave pgtype.UUID) db.CriarLoteRow {
	t.Helper()
	l, err := c.q.CriarLote(t.Context(), db.CriarLoteParams{TenantID: c.a.tenant, Tipo: "analise", Titulo: "Análise",
		Instrucao: "riscos", ContatoIds: []pgtype.UUID{c.a.contato, c.outroContato}, Colunas: []string{"risco", "prazo"},
		ChaveIdempotencia: chave, CriadoPor: c.a.usuario})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// documentoPronto põe um documento lido no processo do contato.
func (c cenarioLote) documentoPronto(t *testing.T, contato pgtype.UUID) pgtype.UUID {
	t.Helper()
	arq, err := c.q.CriarArquivo(t.Context(), db.CriarArquivoParams{TenantID: c.a.tenant, ContatoID: contato, Tipo: "processo",
		Origem: origemPDF, NomeArquivo: "p.pdf", Mime: "application/pdf", Tamanho: 1, Sha256: "doc", CriadoPor: c.a.usuario})
	if err != nil {
		t.Fatal(err)
	}
	c.exec(t, "UPDATE arquivos_minuta SET estado = 'pronto' WHERE id = $1", arq.ID)
	return arq.ID
}

// analiseCriada cria o lote de análise e as minutas dele (o contato de A com documento, o outro sem) e devolve as linhas.
func (c cenarioLote) analiseCriada(t *testing.T, chave pgtype.UUID) (db.CriarLoteRow, []db.ListarLinhasAnaliseRow) {
	t.Helper()
	ctx := t.Context()
	l := c.loteAnalise(t, chave)
	if l.Estado != "gerando" || l.Tipo != "analise" || len(l.Colunas) != 2 {
		t.Fatalf("análise nasce gerando com as colunas: %+v", l)
	}
	for i, quer := range []int{2, 0} {
		criadas, err := c.q.CriarMinutasAnaliseLote(ctx, db.CriarMinutasAnaliseLoteParams{TenantID: c.a.tenant, LoteID: l.ID})
		if err != nil || len(criadas) != quer {
			t.Fatalf("uma análise por contato, repetir não duplica (vez %d): %+v %v", i+1, criadas, err)
		}
	}
	linhas, err := c.q.ListarLinhasAnalise(ctx, db.ListarLinhasAnaliseParams{TenantID: c.a.tenant, LoteID: l.ID})
	if err != nil || len(linhas) != 2 {
		t.Fatalf("linhas: %+v %v", linhas, err)
	}
	return l, linhas
}

func TestLoteAnalise_MinutasELinhas(t *testing.T) {
	c := prepararCenarioLote(t)
	doc := c.documentoPronto(t, c.a.contato)
	_, linhas := c.analiseCriada(t, uuid(40))
	if linhas[0].Numero != 1 || linhas[0].ContatoID != c.a.contato || linhas[0].Estado != "gerando" {
		t.Errorf("contato com documento gera: %+v", linhas[0])
	}
	if linhas[1].Numero != 2 || linhas[1].Estado != "falhou" || linhas[1].MotivoFalha != "sem documento lido" {
		t.Errorf("contato sem documento falha: %+v", linhas[1])
	}
	m, err := c.q.AcharMinuta(t.Context(), db.AcharMinutaParams{TenantID: c.a.tenant, ID: linhas[0].MinutaID})
	if err != nil || m.Modo != "analise" || len(m.DocumentoIds) != 1 || m.DocumentoIds[0] != doc || m.CriadaPor != c.a.usuario {
		t.Fatalf("minuta de análise com os documentos do contato: %+v %v", m, err)
	}
}

func TestLoteAnalise_ValoresEConclusao(t *testing.T) {
	c := prepararCenarioLote(t)
	ctx := t.Context()
	c.documentoPronto(t, c.a.contato)
	l, linhas := c.analiseCriada(t, uuid(42))
	id := linhas[0].MinutaID
	gravar := db.GravarValoresColunasParams{TenantID: c.a.tenant, ID: id, ValoresColunas: []byte(`{"risco":"alto"}`)}
	if n, err := c.q.GravarValoresColunas(ctx, gravar); err != nil || n != 1 {
		t.Fatalf("gravar valores: %d %v", n, err)
	}
	if n, err := c.q.ConcluirLote(ctx, db.ConcluirLoteParams{TenantID: c.a.tenant, ID: l.ID}); err != nil || n != 0 {
		t.Fatalf("com uma gerando o lote não fecha: %d %v", n, err)
	}
	if _, err := c.q.ConcluirMinuta(ctx, db.ConcluirMinutaParams{TenantID: c.a.tenant, ID: id, CustoCentavos: centavos(1)}); err != nil {
		t.Fatal(err)
	}
	if n, err := c.q.GravarValoresColunas(ctx, gravar); err != nil || n != 0 {
		t.Fatalf("valores só enquanto gera: %d %v", n, err)
	}
	for i, quer := range []int64{1, 0} {
		if n, err := c.q.ConcluirLote(ctx, db.ConcluirLoteParams{TenantID: c.a.tenant, ID: l.ID}); err != nil || n != quer {
			t.Fatalf("concluir lote (vez %d): %d %v", i+1, n, err)
		}
	}
	linhas, err := c.q.ListarLinhasAnalise(ctx, db.ListarLinhasAnaliseParams{TenantID: c.a.tenant, LoteID: l.ID})
	if err != nil || string(linhas[0].ValoresColunas) != `{"risco": "alto"}` || linhas[0].Estado != "pronta" {
		t.Fatalf("linha pronta com os valores: %+v %v", linhas, err)
	}
}

func TestLoteAnalise_TenantNaoLeOutro(t *testing.T) {
	c := prepararCenarioLote(t)
	ctx := t.Context()
	c.documentoPronto(t, c.a.contato)
	l := c.loteAnalise(t, uuid(41))
	if criadas, err := c.q.CriarMinutasAnaliseLote(ctx, db.CriarMinutasAnaliseLoteParams{TenantID: c.b.tenant, LoteID: l.ID}); err != nil || len(criadas) != 0 {
		t.Fatalf("tenant B criou análises no lote de A: %+v %v", criadas, err)
	}
	criadas, err := c.q.CriarMinutasAnaliseLote(ctx, db.CriarMinutasAnaliseLoteParams{TenantID: c.a.tenant, LoteID: l.ID})
	if err != nil {
		t.Fatal(err)
	}
	if linhas, err := c.q.ListarLinhasAnalise(ctx, db.ListarLinhasAnaliseParams{TenantID: c.b.tenant, LoteID: l.ID}); err != nil || len(linhas) != 0 {
		t.Errorf("tenant B leu as linhas de A: %+v %v", linhas, err)
	}
	gravar := db.GravarValoresColunasParams{TenantID: c.b.tenant, ID: criadas[0].ID, ValoresColunas: []byte(`{}`)}
	if n, err := c.q.GravarValoresColunas(ctx, gravar); err != nil || n != 0 {
		t.Errorf("tenant B gravou valores em A: %d %v", n, err)
	}
	if n, err := c.q.MarcarExportada(ctx, db.MarcarExportadaParams{TenantID: c.b.tenant, ID: criadas[0].ID}); err != nil || n != 0 {
		t.Errorf("tenant B marcou exportada em A: %d %v", n, err)
	}
	if n, err := c.q.MarcarExportada(ctx, db.MarcarExportadaParams{TenantID: c.a.tenant, ID: criadas[0].ID}); err != nil || n != 1 {
		t.Errorf("primeira exportação marca: %d %v", n, err)
	}
	if n, err := c.q.MarcarExportada(ctx, db.MarcarExportadaParams{TenantID: c.a.tenant, ID: criadas[0].ID}); err != nil || n != 0 {
		t.Errorf("exportar de novo não muda a data: %d %v", n, err)
	}
}

// violaCheck tenta criar o lote num savepoint e confere que o CHECK barrou (23514).
func violaCheck(t *testing.T, c cenarioLote, p db.CriarLoteParams) {
	t.Helper()
	sp, err := c.tx.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sp.Rollback(t.Context()) }()
	_, err = db.New(sp).CriarLote(t.Context(), p)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Errorf("%s com %d contatos e %d colunas devia violar o CHECK: %v", p.Tipo, len(p.ContatoIds), len(p.Colunas), err)
	}
}

func TestLote_ChecksPorTipo(t *testing.T) {
	c := prepararCenarioLote(t)
	planilha := c.planilha(t, c.a.usuario, "s1")
	dois := []pgtype.UUID{c.a.contato, c.outroContato}
	base := func(tipo string, chave byte, contatos []pgtype.UUID, colunas []string) db.CriarLoteParams {
		p := db.CriarLoteParams{TenantID: c.a.tenant, Tipo: tipo, Titulo: "L", ContatoIds: contatos, Colunas: colunas,
			ChaveIdempotencia: uuid(chave), CriadoPor: c.a.usuario}
		if tipo == "mala_direta" {
			p.PlanilhaID, p.Linhas = planilha.ID, []byte(`[]`)
		}
		return p
	}
	violaCheck(t, c, base("mala_direta", 50, dois, []string{"nome"}))
	violaCheck(t, c, base("analise", 51, []pgtype.UUID{}, []string{"risco"}))
	violaCheck(t, c, base("analise", 52, dois, nil))
	violaCheck(t, c, base("minuta", 53, []pgtype.UUID{}, nil))
	violaCheck(t, c, base("minuta", 54, dois, []string{"x"}))
	semPlanilha := base("mala_direta", 55, []pgtype.UUID{}, []string{"nome"})
	semPlanilha.PlanilhaID = pgtype.UUID{}
	violaCheck(t, c, semPlanilha)
	mala, err := c.q.CriarLote(t.Context(), base("mala_direta", 56, []pgtype.UUID{}, []string{"nome"}))
	if err != nil || mala.Estado != "concluido" || mala.PlanilhaID != planilha.ID {
		t.Fatalf("mala direta sem contato nasce concluido: %+v %v", mala, err)
	}
	minuta, err := c.q.CriarLote(t.Context(), base("minuta", 57, dois, nil))
	if err != nil || minuta.Estado != "aguardando_molde" {
		t.Fatalf("lote com molde nasce aguardando_molde: %+v %v", minuta, err)
	}
}

func (c cenarioLote) planilha(t *testing.T, dono pgtype.UUID, sha string) db.GuardarPlanilhaRow {
	t.Helper()
	p, err := c.q.GuardarPlanilha(t.Context(), db.GuardarPlanilhaParams{TenantID: c.a.tenant, NomeArquivo: "p.csv",
		Mime: "text/csv", Tamanho: 10, Sha256: sha, CriadoPor: dono,
		Planilha: []byte(`{"colunas":["nome"],"linhas":[["Ana"]]}`)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPlanilha_DonoDedupETenant(t *testing.T) {
	c := prepararCenarioLote(t)
	ctx := t.Context()
	um, dois := c.planilha(t, c.a.usuario, "mesmo"), c.planilha(t, c.a.usuario, "mesmo")
	if um.ID != dois.ID {
		t.Fatalf("mesmo arquivo do mesmo usuário é a mesma planilha: %v %v", um.ID, dois.ID)
	}
	if doColega := c.planilha(t, c.colega, "mesmo"); doColega.ID == um.ID {
		t.Fatal("o mesmo arquivo de outro usuário é outra planilha")
	}
	if p, err := c.q.AcharPlanilha(ctx, db.AcharPlanilhaParams{TenantID: c.a.tenant, ID: um.ID, CriadoPor: c.a.usuario}); err != nil || string(p.Planilha) == "" {
		t.Fatalf("dono acha a planilha: %+v %v", p, err)
	}
	if _, err := c.q.AcharPlanilha(ctx, db.AcharPlanilhaParams{TenantID: c.a.tenant, ID: um.ID, CriadoPor: c.colega}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("colega achou a planilha de outro: %v", err)
	}
	if _, err := c.q.AcharPlanilha(ctx, db.AcharPlanilhaParams{TenantID: c.b.tenant, ID: um.ID, CriadoPor: c.a.usuario}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou a planilha de A: %v", err)
	}
	l, err := c.q.CriarLote(ctx, db.CriarLoteParams{TenantID: c.a.tenant, Tipo: "mala_direta", Titulo: "Mala",
		ContatoIds: []pgtype.UUID{}, Colunas: []string{"nome"}, PlanilhaID: um.ID,
		Linhas: []byte(`[{"numero":1,"estado":"pronta","motivo":"","valores":{"nome":"Ana"}}]`), ChaveIdempotencia: uuid(60),
		CriadoPor: c.a.usuario})
	if err != nil {
		t.Fatal(err)
	}
	if p, err := c.q.AcharPlanilhaDoLote(ctx, db.AcharPlanilhaDoLoteParams{TenantID: c.a.tenant, LoteID: l.ID}); err != nil || p.ID != um.ID {
		t.Fatalf("planilha do lote: %+v %v", p, err)
	}
	if _, err := c.q.AcharPlanilhaDoLote(ctx, db.AcharPlanilhaDoLoteParams{TenantID: c.b.tenant, LoteID: l.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou a planilha do lote de A: %v", err)
	}
}
