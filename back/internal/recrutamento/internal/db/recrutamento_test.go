package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

type escritorio struct{ tenant, usuario pgtype.UUID }

func preparar(t *testing.T) (*db.Queries, escritorio, escritorio) {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	return db.New(tx), novoEscritorio(t, tx), novoEscritorio(t, tx)
}

func novoEscritorio(t *testing.T, tx pgx.Tx) escritorio {
	t.Helper()
	var e escritorio
	err := tx.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('recrutamento') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@x.com', 'u', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&e.tenant, &e.usuario)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func novoCandidato(t *testing.T, q *db.Queries, e escritorio) db.Candidato {
	t.Helper()
	c, err := q.CriarCandidato(t.Context(), db.CriarCandidatoParams{TenantID: e.tenant, Nome: "Ana",
		WhatsappE164: "+5511999998888", Vaga: "Estágio", CriadoPor: e.usuario})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTenantNaoLeOutro(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	c := novoCandidato(t, q, a)
	if _, err := q.CriarLinkCandidato(ctx, db.CriarLinkCandidatoParams{TenantID: a.tenant, CandidatoID: c.ID,
		TokenHash: []byte("h-a")}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GravarAssinatura(ctx, db.GravarAssinaturaParams{TenantID: a.tenant, CandidatoID: c.ID,
		MidiaID: c.ID, Mime: "image/png"}); err != nil {
		t.Fatal(err)
	}

	if _, err := q.AcharCandidato(ctx, db.AcharCandidatoParams{TenantID: b.tenant, ID: c.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B achou candidato de A: %v", err)
	}
	if l, err := q.ListarCandidatos(ctx, db.ListarCandidatosParams{TenantID: b.tenant, Limite: 10}); err != nil || len(l) != 0 {
		t.Errorf("B listou %d candidatos de A (%v)", len(l), err)
	}
	if _, err := q.AcharAssinatura(ctx, db.AcharAssinaturaParams{TenantID: b.tenant, CandidatoID: c.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B achou assinatura de A: %v", err)
	}
	if err := q.FecharLinks(ctx, db.FecharLinksParams{TenantID: b.tenant, CandidatoID: c.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.AcharLinkValido(ctx, []byte("h-a")); err != nil {
		t.Errorf("B fechou link de A: %v", err)
	}
	if _, err := q.MudarStatusCandidato(ctx, db.MudarStatusCandidatoParams{TenantID: b.tenant, ID: c.ID,
		Esperado: "registrado", Novo: "agendado"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B mudou status de A: %v", err)
	}
	if n, err := q.ApagarCandidato(ctx, db.ApagarCandidatoParams{TenantID: b.tenant, ID: c.ID}); err != nil || n != 0 {
		t.Errorf("B apagou candidato de A: %d %v", n, err)
	}
	if _, err := q.CriarLinkCandidato(ctx, db.CriarLinkCandidatoParams{TenantID: b.tenant, CandidatoID: c.ID,
		TokenHash: []byte("h-b")}); err == nil {
		t.Error("B criou link para candidato de A")
	}
}

func TestStatusELinkUnicos(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	c := novoCandidato(t, q, a)
	p := db.MudarStatusCandidatoParams{TenantID: a.tenant, ID: c.ID, Esperado: "registrado", Novo: "rejeitado",
		DecididoPor: a.usuario}
	r, err := q.MudarStatusCandidato(ctx, p)
	if err != nil || !r.DecididoEm.Valid || r.DecididoPor != a.usuario {
		t.Fatalf("decisão não gravada: %+v %v", r, err)
	}
	if _, err := q.MudarStatusCandidato(ctx, p); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("status mudou duas vezes: %v", err)
	}

	if _, err := q.CriarLinkCandidato(ctx, db.CriarLinkCandidatoParams{TenantID: a.tenant, CandidatoID: c.ID,
		TokenHash: []byte("t")}); err != nil {
		t.Fatal(err)
	}
	if err := q.FecharLinks(ctx, db.FecharLinksParams{TenantID: a.tenant, CandidatoID: c.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.AcharLinkValido(ctx, []byte("t")); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("link fechado ainda válido: %v", err)
	}
}

func TestAssinaturaAnaliseEDecisao(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	c := novoCandidato(t, q, a)
	foto := db.GravarAssinaturaParams{TenantID: a.tenant, CandidatoID: c.ID, MidiaID: c.ID, Mime: "image/jpeg"}
	if _, err := q.GravarAssinatura(ctx, foto); err != nil {
		t.Fatal(err)
	}
	an := db.GravarAnaliseParams{TenantID: a.tenant, CandidatoID: c.ID, MidiaID: c.ID, Situacao: "pronta",
		Analise: []byte(`{"nome_legivel":true}`)}
	if _, err := q.GravarAnalise(ctx, an); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GravarAnalise(ctx, an); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("análise gravada duas vezes: %v", err)
	}
	d := db.DecidirAssinaturaParams{TenantID: a.tenant, CandidatoID: c.ID, Decisao: "aceita", DecididoPor: a.usuario}
	foto.MidiaID = a.usuario // reenvio antes da decisão substitui e zera a análise
	if r, err := q.GravarAssinatura(ctx, foto); err != nil || r.SituacaoAnalise != "pendente" || r.Analise != nil {
		t.Fatalf("reenvio não zerou: %+v %v", r, err)
	}
	if _, err := q.DecidirAssinatura(ctx, d); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GravarAssinatura(ctx, foto); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("reenvio trocou assinatura já decidida: %v", err)
	}
}
