package db_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

const modelo = "text-embedding-3-small"

type escritorio struct{ tenant, usuario, agente pgtype.UUID }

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
	err := tx.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('conhecimento') RETURNING id),
		ag AS (INSERT INTO agentes (tenant_id, papel) SELECT id, 'atendimento' FROM tn RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@x.com', 'u', 'admin', 'h' FROM tn RETURNING tenant_id, id)
		SELECT us.tenant_id, us.id, ag.id FROM us, ag`).Scan(&e.tenant, &e.usuario, &e.agente)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// vetor de 1536 dimensões com o valor v na primeira e 1 na segunda.
func vetor(v string) string {
	partes := make([]string, 1536)
	for i := range partes {
		partes[i] = "0"
	}
	partes[0], partes[1] = v, "1"
	return "[" + strings.Join(partes, ",") + "]"
}

// fontePronta cria a fonte, indexa um trecho, ativa e vincula ao agente de atendimento.
func fontePronta(t *testing.T, q *db.Queries, e escritorio, nome string) db.FontesConhecimento {
	t.Helper()
	ctx := t.Context()
	f, err := q.CriarFonte(ctx, db.CriarFonteParams{TenantID: e.tenant, Nome: nome, Tipo: "faq", Texto: "t",
		HashConteudo: "h", CriadaPor: e.usuario})
	if err != nil {
		t.Fatal(err)
	}
	v, err := q.AbrirVersao(ctx, db.AbrirVersaoParams{TenantID: e.tenant, FonteID: f.ID, ModeloEmbedding: modelo,
		HashConteudo: "h"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.InserirTrechos(ctx, db.InserirTrechosParams{TenantID: e.tenant, VersaoID: v.ID, FonteID: f.ID,
		Posicoes: []int32{0}, Conteudos: []string{"conteudo " + nome}, Embeddings: []string{vetor("1")}}); err != nil {
		t.Fatal(err)
	}
	n, err := q.AtivarVersao(ctx, db.AtivarVersaoParams{TenantID: e.tenant, FonteID: f.ID, VersaoID: v.ID, Trechos: 1})
	if err != nil || n != 1 {
		t.Fatalf("ativar: %d %v", n, err)
	}
	if _, err := q.VincularFontesAgente(ctx, db.VincularFontesAgenteParams{TenantID: e.tenant, AgenteID: e.agente,
		FonteIds: []pgtype.UUID{f.ID}}); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestTenantNaoLeOutro(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	fa := fontePronta(t, q, a, "Honorários")

	if _, err := q.LerFonte(ctx, db.LerFonteParams{TenantID: b.tenant, ID: fa.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B leu fonte de A: %v", err)
	}
	if l, err := q.ListarFontes(ctx, db.ListarFontesParams{TenantID: b.tenant, IncluirArquivadas: true}); err != nil || len(l) != 0 {
		t.Errorf("B listou fontes de A: %v %v", l, err)
	}
	for _, ag := range []pgtype.UUID{{}, b.agente, a.agente} {
		r, err := q.BuscarTrechos(ctx, db.BuscarTrechosParams{TenantID: b.tenant, Embedding: vetor("1"),
			ModeloEmbedding: modelo, AgenteID: ag, K: 5})
		if err != nil || len(r) != 0 {
			t.Errorf("B achou trecho de A (agente %v): %v %v", ag, r, err)
		}
	}
	if ids, err := q.LerFontesAgente(ctx, db.LerFontesAgenteParams{TenantID: b.tenant, AgenteID: a.agente}); err != nil || len(ids) != 0 {
		t.Errorf("B leu fontes_agente de A: %v %v", ids, err)
	}
}

func TestTenantNaoVinculaFonteDoOutro(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	fa := fontePronta(t, q, a, "Honorários")
	n, err := q.VincularFontesAgente(ctx, db.VincularFontesAgenteParams{TenantID: b.tenant, AgenteID: b.agente,
		FonteIds: []pgtype.UUID{fa.ID}})
	if err != nil || n != 0 {
		t.Errorf("B vinculou fonte de A: %d %v", n, err)
	}
}

func TestBuscaUsaAAtivaEnquantoReindexa(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	fa := fontePronta(t, q, a, "Honorários")
	if _, err := q.EditarFonte(ctx, db.EditarFonteParams{TenantID: a.tenant, ID: fa.ID,
		Texto: pgtype.Text{String: "novo", Valid: true}, HashConteudo: pgtype.Text{String: "h2", Valid: true}}); err != nil {
		t.Fatal(err)
	}

	r, err := q.BuscarTrechos(ctx, db.BuscarTrechosParams{TenantID: a.tenant, Embedding: vetor("1"), ModeloEmbedding: modelo,
		AgenteID: a.agente, K: 5})
	if err != nil || len(r) != 1 || r[0].Nota < 0.99 {
		t.Errorf("A não achou o próprio trecho: %v %v", r, err)
	}
}

func TestAtivacaoSoComAnteriorIgual(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	f := fontePronta(t, q, a, "Prazos")
	ativa, err := q.LerFonte(ctx, db.LerFonteParams{TenantID: a.tenant, ID: f.ID})
	if err != nil {
		t.Fatal(err)
	}
	v, err := q.AbrirVersao(ctx, db.AbrirVersaoParams{TenantID: a.tenant, FonteID: f.ID, ModeloEmbedding: modelo, HashConteudo: "h2"})
	if err != nil || v.Numero != 2 {
		t.Fatalf("abrir versão 2: %v %v", v.Numero, err)
	}
	// A versão 2 é do conteúdo h2; enquanto a fonte está em h, ela não entra no ar.
	if n, err := q.AtivarVersao(ctx, db.AtivarVersaoParams{TenantID: a.tenant, FonteID: f.ID, VersaoID: v.ID,
		AnteriorID: ativa.VersaoAtivaID}); err != nil || n != 0 {
		t.Errorf("ativou versão de conteúdo que a fonte não tem: %d %v", n, err)
	}
	if _, err := q.EditarFonte(ctx, db.EditarFonteParams{TenantID: a.tenant, ID: f.ID,
		HashConteudo: pgtype.Text{String: "h2", Valid: true}}); err != nil {
		t.Fatal(err)
	}
	// Quem ainda acha que a ativa é nenhuma perde.
	if n, err := q.AtivarVersao(ctx, db.AtivarVersaoParams{TenantID: a.tenant, FonteID: f.ID, VersaoID: v.ID}); err != nil || n != 0 {
		t.Errorf("ativou com anterior errada: %d %v", n, err)
	}
	if n, err := q.AtivarVersao(ctx, db.AtivarVersaoParams{TenantID: a.tenant, FonteID: f.ID, VersaoID: v.ID,
		AnteriorID: ativa.VersaoAtivaID}); err != nil || n != 1 {
		t.Errorf("não ativou com a anterior certa: %d %v", n, err)
	}
	if n, err := q.AtivarVersao(ctx, db.AtivarVersaoParams{TenantID: a.tenant, FonteID: f.ID, VersaoID: v.ID,
		AnteriorID: ativa.VersaoAtivaID}); err != nil || n != 0 {
		t.Errorf("segunda ativação com a mesma anterior passou: %d %v", n, err)
	}
}
