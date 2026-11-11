package db_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

func novaEntrevista(t *testing.T, q *db.Queries, e escritorio, c db.Candidato) db.Entrevista {
	t.Helper()
	ini := time.Now().Add(24 * time.Hour)
	en, err := q.CriarEntrevista(t.Context(), db.CriarEntrevistaParams{TenantID: e.tenant, CandidatoID: c.ID,
		Inicio: pgtype.Timestamptz{Time: ini, Valid: true}, Fim: pgtype.Timestamptz{Time: ini.Add(time.Hour), Valid: true},
		LinkReuniao: "https://meet.example/x", CriadoPor: e.usuario})
	if err != nil {
		t.Fatal(err)
	}
	return en
}

func TestEntrevistaTenantNaoLeOutro(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	c := novoCandidato(t, q, a)
	en := novaEntrevista(t, q, a, c)
	if _, err := q.CriarConvite(ctx, db.CriarConviteParams{TenantID: a.tenant, EntrevistaID: en.ID, Template: "convite"}); err != nil {
		t.Fatal(err)
	}

	if _, err := q.AcharEntrevista(ctx, db.AcharEntrevistaParams{TenantID: b.tenant, ID: en.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B achou entrevista de A: %v", err)
	}
	if l, err := q.ListarEntrevistasCandidato(ctx, db.ListarEntrevistasCandidatoParams{TenantID: b.tenant,
		CandidatoID: c.ID}); err != nil || len(l) != 0 {
		t.Errorf("B listou %d entrevistas de A (%v)", len(l), err)
	}
	if _, err := q.GravarTranscricao(ctx, db.GravarTranscricaoParams{TenantID: b.tenant, ID: en.ID,
		Transcricao: pgtype.Text{String: "x", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B gravou transcrição de A: %v", err)
	}
	if _, err := q.AcharConvite(ctx, db.AcharConviteParams{TenantID: b.tenant, EntrevistaID: en.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B achou convite de A: %v", err)
	}
	if l, err := q.ListarConvitesCandidato(ctx, db.ListarConvitesCandidatoParams{TenantID: b.tenant,
		CandidatoID: c.ID}); err != nil || len(l) != 0 {
		t.Errorf("B listou %d convites de A (%v)", len(l), err)
	}
	if _, err := q.MarcarConviteEnviado(ctx, db.MarcarConviteEnviadoParams{TenantID: b.tenant, EntrevistaID: en.ID,
		MensagemIDMeta: pgtype.Text{String: "m", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B marcou convite de A: %v", err)
	}
	if _, err := q.MudarStatusCandidatoDe(ctx, db.MudarStatusCandidatoDeParams{TenantID: b.tenant, ID: c.ID,
		Novo: "agendado", Esperados: []string{"registrado"}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B mudou status de A: %v", err)
	}
	if _, err := q.CriarEntrevista(ctx, db.CriarEntrevistaParams{TenantID: b.tenant, CandidatoID: c.ID, Inicio: en.Inicio,
		Fim: en.Fim, LinkReuniao: en.LinkReuniao, CriadoPor: b.usuario}); err == nil {
		t.Error("B criou entrevista para candidato de A")
	}
}

func TestAvaliacaoENota(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	c := novoCandidato(t, q, a)
	en := novaEntrevista(t, q, a, c)
	if _, err := q.MarcarAvaliacaoPendente(ctx, db.MarcarAvaliacaoPendenteParams{TenantID: a.tenant, ID: en.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("avaliação pedida sem transcrição: %v", err)
	}
	if _, err := q.GravarTranscricao(ctx, db.GravarTranscricaoParams{TenantID: a.tenant, ID: en.ID,
		Transcricao: pgtype.Text{String: "texto", Valid: true}}); err != nil {
		t.Fatal(err)
	}
	var nota pgtype.Numeric
	if err := nota.Scan("8.5"); err != nil {
		t.Fatal(err)
	}
	av := db.GravarAvaliacaoParams{TenantID: a.tenant, ID: en.ID, Situacao: "pronta", NotaGeral: nota,
		Avaliacao: []byte(`{"notaGeral":8.5}`)}
	if _, err := q.GravarAvaliacao(ctx, av); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GravarAvaliacao(ctx, av); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("avaliação gravada duas vezes: %v", err)
	}
	n, err := q.NotasCandidatos(ctx, db.NotasCandidatosParams{TenantID: a.tenant, CandidatoIds: []pgtype.UUID{c.ID}})
	if err != nil || len(n) != 1 || n[0].CandidatoID != c.ID {
		t.Fatalf("nota não veio: %+v %v", n, err)
	}
}

func TestConviteIdempotente(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	en := novaEntrevista(t, q, a, novoCandidato(t, q, a))
	p := db.CriarConviteParams{TenantID: a.tenant, EntrevistaID: en.ID, Template: "convite"}
	if _, err := q.CriarConvite(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := q.CriarConvite(ctx, p); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("segundo convite criado: %v", err)
	}
	if _, err := q.MarcarConviteFalhou(ctx, db.MarcarConviteFalhouParams{TenantID: a.tenant, EntrevistaID: en.ID,
		Motivo: pgtype.Text{String: "fora da janela", Valid: true}}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.MarcarConviteEnviado(ctx, db.MarcarConviteEnviadoParams{TenantID: a.tenant, EntrevistaID: en.ID,
		MensagemIDMeta: pgtype.Text{String: "m", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("convite falho virou enviado: %v", err)
	}
}
