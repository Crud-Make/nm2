package db_test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

var zero = pgtype.Numeric{Int: big.NewInt(0), Valid: true}

func novoProcesso(t *testing.T, q *db.Queries, e escritorio, sha string) db.ArquivoMinuta {
	t.Helper()
	a, err := q.CriarArquivo(t.Context(), db.CriarArquivoParams{TenantID: e.tenant, ContatoID: e.contato, Tipo: "processo",
		Origem: origemPDF, NomeArquivo: "p.pdf", Mime: "application/pdf", Tamanho: 1, Sha256: sha, CriadoPor: e.usuario})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestSigiloNaoCruzaTenantNemUsuario(t *testing.T) {
	q, a, b, _, outroUsuario := prepararLote(t)
	ctx := t.Context()
	doc := novoProcesso(t, q, a, "s")

	if _, err := q.MarcarSigiloDocumento(ctx, db.MarcarSigiloDocumentoParams{TenantID: b.tenant, ID: doc.ID, Sigiloso: true}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B marcou sigilo em A: %v", err)
	}
	if _, err := q.MarcarSigiloDocumento(ctx, db.MarcarSigiloDocumentoParams{TenantID: a.tenant, ID: doc.ID, Sigiloso: true}); err != nil {
		t.Fatal(err)
	}
	m, err := q.CriarMinuta(ctx, db.CriarMinutaParams{
		Esforco: "equilibrado", Tamanho: "longo", Planejamento: "instantanea", Modo: "minuta", Aderencia: "rigoroso", TenantID: a.tenant, ContatoID: a.contato, Titulo: "S",
		DocumentoIds: []pgtype.UUID{doc.ID}, ChaveIdempotencia: uuid(20), CriadaPor: a.usuario})
	if err != nil || !m.Sigilosa {
		t.Fatalf("minuta com documento sigiloso não nasceu sigilosa: %v %v", m.Sigilosa, err)
	}

	if l, err := q.ListarMinutas(ctx, db.ListarMinutasParams{TenantID: a.tenant, UsuarioID: outroUsuario, Limite: 10}); err != nil || len(l) != 0 {
		t.Errorf("outro usuário viu minuta sigilosa: %d %v", len(l), err)
	}
	if l, err := q.ListarMinutasContato(ctx, db.ListarMinutasContatoParams{TenantID: a.tenant, ContatoID: a.contato,
		UsuarioID: a.usuario, Limite: 10}); err != nil || len(l) != 1 {
		t.Errorf("quem criou não viu a sigilosa: %d %v", len(l), err)
	}
	if l, err := q.ListarMinutas(ctx, db.ListarMinutasParams{TenantID: b.tenant, Admin: true, Limite: 10}); err != nil || len(l) != 0 {
		t.Errorf("tenant B listou minuta de A: %d %v", len(l), err)
	}
}

// minutaFalhaComDocumento cria um PDF do processo e uma minuta que o usa, já fora de gerando (apagável).
func minutaFalhaComDocumento(t *testing.T, q *db.Queries, a escritorio) (db.ArquivoMinuta, db.CriarMinutaRow) {
	t.Helper()
	doc := novoProcesso(t, q, a, "s")
	m, err := q.CriarMinuta(t.Context(), db.CriarMinutaParams{
		Esforco: "equilibrado", Tamanho: "longo", Planejamento: "instantanea", Modo: "minuta", Aderencia: "rigoroso", TenantID: a.tenant, ContatoID: a.contato, Titulo: "S",
		DocumentoIds: []pgtype.UUID{doc.ID}, ChaveIdempotencia: uuid(21), CriadaPor: a.usuario})
	if err != nil {
		t.Fatal(err)
	}
	n, err := q.FalharMinuta(t.Context(), db.FalharMinutaParams{TenantID: a.tenant, ID: m.ID, MotivoFalha: "x", CustoCentavos: zero})
	if err != nil || n != 1 {
		t.Fatalf("falhar: %d %v", n, err)
	}
	return doc, m
}

func TestApagarMinutaNaoCruzaTenant(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	doc, m := minutaFalhaComDocumento(t, q, a)
	if _, err := q.ApagarMinuta(ctx, db.ApagarMinutaParams{TenantID: b.tenant, ID: m.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B apagou minuta de A: %v", err)
	}
	if o, err := q.ApagarDocumentosOrfaos(ctx, db.ApagarDocumentosOrfaosParams{TenantID: b.tenant, Ids: []pgtype.UUID{doc.ID}}); err != nil || len(o) != 0 {
		t.Errorf("tenant B apagou documento de A: %v %v", o, err)
	}
	if o, err := q.ApagarDocumentosOrfaos(ctx, db.ApagarDocumentosOrfaosParams{TenantID: a.tenant, Ids: []pgtype.UUID{doc.ID}}); err != nil || len(o) != 0 {
		t.Errorf("apagou documento ainda usado: %v %v", o, err)
	}
	r, err := q.ApagarMinuta(ctx, db.ApagarMinutaParams{TenantID: a.tenant, ID: m.ID})
	if err != nil || r.Molde || r.Estado != "falhou" || len(r.DocumentoIds) != 1 {
		t.Fatalf("apagar: %+v %v", r, err)
	}
	if err := q.TravarDocumentos(ctx, db.TravarDocumentosParams{TenantID: a.tenant, Ids: r.DocumentoIds}); err != nil {
		t.Fatal(err)
	}
	if o, err := q.ApagarDocumentosOrfaos(ctx, db.ApagarDocumentosOrfaosParams{TenantID: a.tenant, Ids: r.DocumentoIds}); err != nil || len(o) != 1 {
		t.Errorf("documento órfão ficou: %v %v", o, err)
	}
	if _, err := q.ApagarMinuta(ctx, db.ApagarMinutaParams{TenantID: a.tenant, ID: m.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("apagar de novo deveria não achar: %v", err)
	}
	if _, err := q.CriarMinuta(ctx, db.CriarMinutaParams{
		Esforco: "equilibrado", Tamanho: "longo", Planejamento: "instantanea", Modo: "minuta", Aderencia: "rigoroso", TenantID: a.tenant, ContatoID: a.contato, Titulo: "S",
		DocumentoIds: []pgtype.UUID{doc.ID}, ChaveIdempotencia: uuid(22), CriadaPor: a.usuario}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("criou minuta com documento apagado: %v", err)
	}
}

func TestMoldeDeLoteNaoSeApaga(t *testing.T) {
	q, a, _, outro, _ := prepararLote(t)
	_, molde := criarLote(t, q, a, outro)
	r, err := q.ApagarMinuta(t.Context(), db.ApagarMinutaParams{TenantID: a.tenant, ID: molde.ID})
	if err != nil || !r.Molde {
		t.Fatalf("molde: %+v %v", r, err)
	}
	if _, err := q.AcharMinuta(t.Context(), db.AcharMinutaParams{TenantID: a.tenant, ID: molde.ID}); err != nil {
		t.Errorf("molde sumiu: %v", err)
	}
}

func novaRevisao(t *testing.T, q *db.Queries, e escritorio) db.CriarRevisaoRow {
	t.Helper()
	arq, err := q.CriarPecaRevisao(t.Context(), db.CriarPecaRevisaoParams{TenantID: e.tenant, NomeArquivo: "p.docx", Mime: "x",
		Tamanho: 1, Sha256: "r", CriadoPor: e.usuario})
	if err != nil {
		t.Fatal(err)
	}
	r, err := q.CriarRevisao(t.Context(), db.CriarRevisaoParams{TenantID: e.tenant, ArquivoID: arq.ID,
		ChaveIdempotencia: uuid(30), CriadoPor: e.usuario})
	if err != nil || !r.Criada {
		t.Fatalf("criar: %v %v", r.Criada, err)
	}
	return r
}

func TestRevisaoSoDeQuemEnviou(t *testing.T) {
	q, a, b, _, outroUsuario := prepararLote(t)
	ctx := t.Context()
	r := novaRevisao(t, q, a)
	p := db.CriarRevisaoParams{TenantID: a.tenant, ArquivoID: r.ArquivoID, ChaveIdempotencia: uuid(30), CriadoPor: a.usuario}
	if r2, err := q.CriarRevisao(ctx, p); err != nil || r2.Criada || r2.ID != r.ID {
		t.Errorf("repetir duplicou: %v %v", r2.Criada, err)
	}

	for _, quem := range []struct {
		tenant, usuario pgtype.UUID
	}{{b.tenant, b.usuario}, {a.tenant, outroUsuario}} {
		if l, err := q.ListarRevisoes(ctx, db.ListarRevisoesParams{TenantID: quem.tenant, CriadoPor: quem.usuario, Limite: 10}); err != nil || len(l) != 0 {
			t.Errorf("outro listou revisão: %d %v", len(l), err)
		}
		if _, err := q.AcharRevisao(ctx, db.AcharRevisaoParams{TenantID: quem.tenant, ID: r.ID, CriadoPor: quem.usuario}); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("outro achou revisão: %v", err)
		}
	}
	if n, err := q.FalharRevisao(ctx, db.FalharRevisaoParams{TenantID: b.tenant, ID: r.ID, Motivo: "x", CustoCentavos: zero}); err != nil || n != 0 {
		t.Errorf("tenant B falhou revisão de A: %d %v", n, err)
	}
}

func TestRevisaoFalhaRetomaEConclui(t *testing.T) {
	q, a, _, _, outroUsuario := prepararLote(t)
	ctx := t.Context()
	r := novaRevisao(t, q, a)
	if n, err := q.FalharRevisao(ctx, db.FalharRevisaoParams{TenantID: a.tenant, ID: r.ID, Motivo: "ia fora", CustoCentavos: zero}); err != nil || n != 1 {
		t.Fatalf("falhar: %d %v", n, err)
	}
	if _, err := q.RetomarRevisao(ctx, db.RetomarRevisaoParams{TenantID: a.tenant, ID: r.ID, CriadoPor: outroUsuario}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("outro usuário retomou: %v", err)
	}
	if _, err := q.RetomarRevisao(ctx, db.RetomarRevisaoParams{TenantID: a.tenant, ID: r.ID, CriadoPor: a.usuario}); err != nil {
		t.Fatal(err)
	}
	if n, err := q.ConcluirRevisao(ctx, db.ConcluirRevisaoParams{TenantID: a.tenant, ID: r.ID, Apontamentos: []byte(`[]`), CustoCentavos: zero}); err != nil || n != 1 {
		t.Fatalf("concluir: %d %v", n, err)
	}
	l, err := q.ListarRevisoes(ctx, db.ListarRevisoesParams{TenantID: a.tenant, CriadoPor: a.usuario, Limite: 10})
	if err != nil || len(l) != 1 || l[0].RevisoesPeca.Estado != "pronta" {
		t.Errorf("listar de quem enviou: %v %v", l, err)
	}
}

func TestMinutaGerandoNaoSeApaga(t *testing.T) {
	q, a, _ := preparar(t)
	m := novaMinuta(t, q, a, uuid(23))
	if r, err := q.ApagarMinuta(t.Context(), db.ApagarMinutaParams{TenantID: a.tenant, ID: m.ID}); err != nil || r.Estado != "gerando" {
		t.Fatalf("apagar gerando: %+v %v", r, err)
	}
	if _, err := q.AcharMinuta(t.Context(), db.AcharMinutaParams{TenantID: a.tenant, ID: m.ID}); err != nil {
		t.Errorf("minuta gerando sumiu: %v", err)
	}
}
