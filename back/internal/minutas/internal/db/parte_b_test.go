package db_test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// prepararLote abre a transação com dois escritórios e, em A, um segundo contato (para o lote) e um segundo usuário.
func prepararLote(t *testing.T) (*db.Queries, escritorio, escritorio, pgtype.UUID, pgtype.UUID) {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	a, b := novoEscritorio(t, tx), novoEscritorio(t, tx)
	var outro, outroUsuario pgtype.UUID
	err = tx.QueryRow(t.Context(), `WITH ct AS (INSERT INTO contatos (tenant_id, canal, id_externo)
			VALUES ($1, 'whatsapp', uuidv7()::text) RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@x.com', 'u2', 'atendente', 'h') RETURNING id)
		SELECT ct.id, us.id FROM ct, us`, a.tenant).Scan(&outro, &outroUsuario)
	if err != nil {
		t.Fatal(err)
	}
	return db.New(tx), a, b, outro, outroUsuario
}

// criarLote segue o fluxo do pedir: lote, minuta do molde com lote_id e LigarMolde.
func criarLote(t *testing.T, q *db.Queries, a escritorio, outro pgtype.UUID) (db.CriarLoteRow, db.CriarMinutaRow) {
	t.Helper()
	ctx := t.Context()
	l, err := q.CriarLote(ctx, db.CriarLoteParams{TenantID: a.tenant, Tipo: "minuta", Titulo: "Lote", ContatoIds: []pgtype.UUID{a.contato, outro},
		ChaveIdempotencia: uuid(10), CriadoPor: a.usuario})
	if err != nil {
		t.Fatal(err)
	}
	m, err := q.CriarMinuta(ctx, db.CriarMinutaParams{
		Esforco: "equilibrado", Tamanho: "longo", Planejamento: "instantanea", Modo: "minuta", Aderencia: "rigoroso", TenantID: a.tenant, ContatoID: a.contato, Titulo: "Lote",
		DocumentoIds: []pgtype.UUID{}, ChaveIdempotencia: uuid(11), CriadaPor: a.usuario, LoteID: l.ID})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := q.LigarMolde(ctx, db.LigarMoldeParams{TenantID: a.tenant, LoteID: l.ID, MoldeMinutaID: m.ID}); err != nil || n != 1 {
		t.Fatalf("ligar molde: %d %v", n, err)
	}
	return l, m
}

func TestTenantNaoLeHabilidadeNemEstiloDeOutro(t *testing.T) {
	q, a, b, _, _ := prepararLote(t)
	ctx := t.Context()
	h, err := q.CriarHabilidade(ctx, db.CriarHabilidadeParams{TenantID: a.tenant, Nome: "h", Texto: "t"})
	if err != nil {
		t.Fatal(err)
	}
	est, err := q.CriarPecaEstilo(ctx, db.CriarPecaEstiloParams{TenantID: a.tenant, NomeArquivo: "e.docx", Mime: "x",
		Tamanho: 1, Sha256: "e", CriadoPor: a.usuario})
	if err != nil {
		t.Fatal(err)
	}

	if hs, err := q.ListarHabilidades(ctx, b.tenant); err != nil || len(hs) != 0 {
		t.Errorf("tenant B listou habilidades de A: %v %v", hs, err)
	}
	if _, err := q.EditarHabilidade(ctx, db.EditarHabilidadeParams{TenantID: b.tenant, ID: h.ID, Nome: "x", Texto: "x"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B editou habilidade de A: %v", err)
	}
	if n, err := q.DesativarHabilidade(ctx, db.DesativarHabilidadeParams{TenantID: b.tenant, ID: h.ID}); err != nil || n != 0 {
		t.Errorf("tenant B desativou habilidade de A: %d %v", n, err)
	}
	if hs, err := q.AcharHabilidadesPorIds(ctx, db.AcharHabilidadesPorIdsParams{TenantID: b.tenant, Ids: []pgtype.UUID{h.ID}}); err != nil || len(hs) != 0 {
		t.Errorf("tenant B achou habilidade de A: %v %v", hs, err)
	}
	if es, err := q.ListarEstilo(ctx, db.ListarEstiloParams{TenantID: b.tenant, CriadoPor: a.usuario}); err != nil || len(es) != 0 {
		t.Errorf("tenant B listou estilo de A: %v %v", es, err)
	}
	if _, err := q.ApagarEstilo(ctx, db.ApagarEstiloParams{TenantID: b.tenant, ID: est.ID, CriadoPor: a.usuario}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B apagou estilo de A: %v", err)
	}
}

func TestTenantNaoLeLoteDeOutro(t *testing.T) {
	q, a, b, outro, _ := prepararLote(t)
	ctx := t.Context()
	l, m := criarLote(t, q, a, outro)
	if _, err := q.AcharLote(ctx, db.AcharLoteParams{TenantID: b.tenant, ID: l.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou lote de A: %v", err)
	}
	if ms, err := q.ListarMinutasLote(ctx, db.ListarMinutasLoteParams{TenantID: b.tenant, LoteID: l.ID}); err != nil || len(ms) != 0 {
		t.Errorf("tenant B listou minutas do lote de A: %v %v", ms, err)
	}
	if n, err := q.SomarUsoMinuta(ctx, db.SomarUsoMinutaParams{TenantID: b.tenant, ID: m.ID}); err != nil || n != 0 {
		t.Errorf("tenant B somou uso na minuta de A: %d %v", n, err)
	}
	if n, err := q.MarcarEtapa(ctx, db.MarcarEtapaParams{TenantID: b.tenant, ID: m.ID, Etapa: pgtype.Text{String: "fatos", Valid: true}}); err != nil || n != 0 {
		t.Errorf("tenant B marcou etapa na minuta de A: %d %v", n, err)
	}
}

func TestLoteIdempotente(t *testing.T) {
	q, a, _, outro, _ := prepararLote(t)
	ctx := t.Context()
	l, _ := criarLote(t, q, a, outro)
	if deNovo, err := q.CriarLote(ctx, db.CriarLoteParams{TenantID: a.tenant, Tipo: "minuta", Titulo: "Lote", ContatoIds: []pgtype.UUID{a.contato, outro},
		ChaveIdempotencia: uuid(10), CriadoPor: a.usuario}); err != nil || deNovo.Criado || deNovo.ID != l.ID {
		t.Fatalf("mesma chave devolve o mesmo lote: %+v %v", deNovo, err)
	}
}

func TestLoteAprovaMoldeUmaVez(t *testing.T) {
	q, a, _, outro, _ := prepararLote(t)
	ctx := t.Context()
	l, m := criarLote(t, q, a, outro)
	gerando := db.MarcarLoteGerandoParams{TenantID: a.tenant, ID: l.ID}
	if n, err := q.MarcarLoteGerando(ctx, gerando); err != nil || n != 0 {
		t.Fatalf("molde gerando não aprova: %d %v", n, err)
	}
	if _, err := q.ConcluirMinuta(ctx, db.ConcluirMinutaParams{TenantID: a.tenant, ID: m.ID,
		CustoCentavos: pgtype.Numeric{Int: big.NewInt(0), Valid: true}}); err != nil {
		t.Fatal(err)
	}
	if n, err := q.MarcarLoteGerando(ctx, gerando); err != nil || n != 1 {
		t.Fatalf("molde pronta aprova: %d %v", n, err)
	}
	criadas, err := q.CriarMinutasLote(ctx, db.CriarMinutasLoteParams{TenantID: a.tenant, LoteID: l.ID})
	if err != nil || len(criadas) != 1 {
		t.Fatalf("cria só o outro contato: %v %v", criadas, err)
	}
	if again, err := q.CriarMinutasLote(ctx, db.CriarMinutasLoteParams{TenantID: a.tenant, LoteID: l.ID}); err != nil || len(again) != 0 {
		t.Fatalf("repetir não duplica: %v %v", again, err)
	}
	if n, err := q.ConcluirLote(ctx, db.ConcluirLoteParams{TenantID: a.tenant, ID: l.ID}); err != nil || n != 0 {
		t.Fatalf("lote com minuta gerando não fecha: %d %v", n, err)
	}
	ms, err := q.ListarMinutasLote(ctx, db.ListarMinutasLoteParams{TenantID: a.tenant, LoteID: l.ID})
	if err != nil || len(ms) != 2 || ms[0].ID != m.ID {
		t.Fatalf("molde primeiro: %v %v", ms, err)
	}
}

func TestEstiloEDeCadaAdvogado(t *testing.T) {
	q, a, _, _, outroAdvogado := prepararLote(t)
	ctx := t.Context()
	p := db.CriarPecaEstiloParams{TenantID: a.tenant, NomeArquivo: "e.docx", Mime: "x", Tamanho: 1, Sha256: "mesmo",
		CriadoPor: a.usuario}
	um, err1 := q.CriarPecaEstilo(ctx, p)
	repetida, err2 := q.CriarPecaEstilo(ctx, p)
	p.CriadoPor = outroAdvogado
	dele, err3 := q.CriarPecaEstilo(ctx, p)
	if err1 != nil || err2 != nil || err3 != nil || um.ID != repetida.ID || dele.ID == um.ID {
		t.Fatalf("mesma peça: uma por advogado: %v %v %v %v %v %v", um.ID, repetida.ID, dele.ID, err1, err2, err3)
	}
	if es, err := q.ListarEstilo(ctx, db.ListarEstiloParams{TenantID: a.tenant, CriadoPor: outroAdvogado}); err != nil || len(es) != 1 || es[0].ID != dele.ID {
		t.Fatalf("o outro advogado vê só a sua: %v %v", es, err)
	}
}
