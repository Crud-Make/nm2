package minutas

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// minutaPlanejada cria, direto pelas queries, uma minuta Planejada gerando do escritório.
func minutaPlanejada(t *testing.T, q *db.Queries, e escritorio) pgtype.UUID {
	t.Helper()
	m, err := q.CriarMinuta(t.Context(), db.CriarMinutaParams{TenantID: e.tenant, ContatoID: e.contato, Titulo: "Inicial",
		DocumentoIds: []pgtype.UUID{}, ChaveIdempotencia: pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
		Esforco: "profundo", Tamanho: "curto", Planejamento: "planejada", Modo: ModoMinuta, Aderencia: AderenciaRigoroso})
	if err != nil {
		t.Fatal(err)
	}
	return m.ID
}

func TestRoteiroQueriesIsolamTenantEExigemVersao(t *testing.T) {
	e := novoAmbiente(t)
	q := db.New(e.pool)
	ctx := t.Context()
	id := minutaPlanejada(t, q, e.a)
	roteiro := []byte(`[{"secao":"Dos fatos","tese":"","pedido":"","fonte":""}]`)
	uso := db.GravarRoteiroParams{Roteiro: roteiro, CustoCentavos: numerico(0.25), ID: id}

	uso.TenantID = e.b.tenant
	if _, err := q.GravarRoteiro(ctx, uso); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B gravou o roteiro de A: %v", err)
	}
	uso.TenantID = e.a.tenant
	if v, err := q.GravarRoteiro(ctx, uso); err != nil || v != 1 {
		t.Fatalf("gravar roteiro: versão %d, %v", v, err)
	}
	if _, err := q.GravarRoteiro(ctx, uso); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("gravar de novo devia não achar (não está mais gerando): %v", err)
	}
	editarRoteiroPorVersao(t, q, e, id, roteiro)
	aprovarRoteiroUmaVez(t, q, e, id, roteiro)
}

func editarRoteiroPorVersao(t *testing.T, q *db.Queries, e ambiente, id pgtype.UUID, roteiro []byte) {
	t.Helper()
	ctx := t.Context()
	editar := db.EditarRoteiroParams{Roteiro: roteiro, TenantID: e.b.tenant, ID: id, RoteiroVersao: 1}
	if _, err := q.EditarRoteiro(ctx, editar); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B editou o roteiro de A: %v", err)
	}
	editar.TenantID, editar.RoteiroVersao = e.a.tenant, 7
	if _, err := q.EditarRoteiro(ctx, editar); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("versão velha devia não achar (409): %v", err)
	}
	editar.RoteiroVersao = 1
	m, err := q.EditarRoteiro(ctx, editar)
	if err != nil || m.RoteiroVersao != 2 || m.Estado != "aguardando_roteiro" || m.Esforco != "profundo" {
		t.Fatalf("editar roteiro: %+v, %v", m, err)
	}
}

func aprovarRoteiroUmaVez(t *testing.T, q *db.Queries, e ambiente, id pgtype.UUID, roteiro []byte) {
	t.Helper()
	ctx := t.Context()
	aprovar := db.AprovarRoteiroParams{TenantID: e.b.tenant, ID: id, RoteiroVersao: 2}
	if _, err := q.AprovarRoteiro(ctx, aprovar); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B aprovou o roteiro de A: %v", err)
	}
	aprovar.TenantID = e.a.tenant
	for i, agora := range []bool{true, false} {
		r, err := q.AprovarRoteiro(ctx, aprovar)
		if err != nil || r.AprovadaAgora != agora || r.Estado != "gerando" || !r.RoteiroAprovadoEm.Valid {
			t.Fatalf("aprovar %d: %+v, %v", i+1, r, err)
		}
	}
	if _, err := q.EditarRoteiro(ctx, db.EditarRoteiroParams{Roteiro: roteiro, TenantID: e.a.tenant, ID: id,
		RoteiroVersao: 2}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("editar depois de aprovado devia não achar: %v", err)
	}
}
