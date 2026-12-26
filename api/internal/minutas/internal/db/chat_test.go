package db_test

import (
	"crypto/rand"
	"errors"
	"math/big"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// prepararTx é o preparar com a transação à mão, para provar violação dentro de um savepoint.
func prepararTx(t *testing.T) (pgx.Tx, escritorio, escritorio) {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	return tx, novoEscritorio(t, tx), novoEscritorio(t, tx)
}

// violacao roda f num savepoint e devolve o código do erro do Postgres ("" se passou).
func violacao(t *testing.T, tx pgx.Tx, f func(q *db.Queries) error) string {
	t.Helper()
	sp, err := tx.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sp.Rollback(t.Context()) }()
	var pgErr *pgconn.PgError
	if err := f(db.New(sp)); errors.As(err, &pgErr) {
		return pgErr.Code
	} else if err != nil {
		t.Fatal(err)
	}
	return ""
}

func minutaModo(t *testing.T, q *db.Queries, e escritorio, modo string, origem pgtype.UUID) db.CriarMinutaRow {
	t.Helper()
	m, err := q.CriarMinuta(t.Context(), db.CriarMinutaParams{
		Esforco: "rapido", Tamanho: "curto", Planejamento: "instantanea", Modo: modo, Aderencia: "rigoroso", OrigemID: origem,
		TenantID: e.tenant, ContatoID: e.contato, Titulo: "Conversa", Instrucao: "oi", DocumentoIds: []pgtype.UUID{},
		ChaveIdempotencia: novaChave(), CriadaPor: e.usuario,
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func novaChave() pgtype.UUID {
	c := pgtype.UUID{Valid: true}
	_, _ = rand.Read(c.Bytes[:]) // crypto/rand.Read nunca falha (documentado)
	return c
}

// conversaCom cria a minuta de chat, a conversa e a primeira mensagem do usuário.
func conversaCom(t *testing.T, q *db.Queries, e escritorio, chave pgtype.UUID) (db.CriarMinutaRow, db.ConversasMinutum, db.MensagensConversaMinutum) {
	t.Helper()
	ctx := t.Context()
	m := minutaModo(t, q, e, "chat", pgtype.UUID{})
	c, err := q.CriarConversa(ctx, db.CriarConversaParams{TenantID: e.tenant, MinutaID: m.ID})
	if err != nil {
		t.Fatal(err)
	}
	msg, err := q.InserirMensagemUsuario(ctx, db.InserirMensagemUsuarioParams{TenantID: e.tenant, ConversaID: c.ID,
		Texto: "Qual o prazo?", ChaveIdempotencia: chave, CriadaPor: e.usuario})
	if err != nil {
		t.Fatal(err)
	}
	return m, c, msg
}

func TestChatNasceProntaComUmaConversa(t *testing.T) {
	q, a, _ := preparar(t)
	m, c, _ := conversaCom(t, q, a, uuid(15))
	if m.Modo != "chat" || m.Estado != "pronta" || m.VersaoAtual != 0 {
		t.Fatalf("chat nasce pronta sem versão: %s %s %d", m.Modo, m.Estado, m.VersaoAtual)
	}
	if de2, err := q.CriarConversa(t.Context(), db.CriarConversaParams{TenantID: a.tenant, MinutaID: m.ID}); err != nil || de2.ID != c.ID {
		t.Fatalf("uma conversa por minuta: %v %v", de2.ID, err)
	}
}

func TestConversaIsolaTenant(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	m, c, msg := conversaCom(t, q, a, uuid(10))
	if _, err := q.AcharConversaDaMinuta(ctx, db.AcharConversaDaMinutaParams{TenantID: b.tenant, MinutaID: m.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou conversa de A: %v", err)
	}
	if _, err := q.AcharMensagem(ctx, db.AcharMensagemParams{TenantID: b.tenant, ID: msg.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou mensagem de A: %v", err)
	}
	if l, err := q.ListarMensagensConversa(ctx, db.ListarMensagensConversaParams{TenantID: b.tenant, ConversaID: c.ID}); err != nil || len(l) != 0 {
		t.Errorf("tenant B listou mensagens de A: %v %v", l, err)
	}
	if n, err := q.ContarMensagensConversa(ctx, db.ContarMensagensConversaParams{TenantID: b.tenant, ConversaID: c.ID}); err != nil || n != 0 {
		t.Errorf("tenant B contou mensagens de A: %d %v", n, err)
	}
	r, err := q.InserirResposta(ctx, db.InserirRespostaParams{TenantID: a.tenant, ConversaID: c.ID})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := q.ResponderMensagem(ctx, db.ResponderMensagemParams{TenantID: b.tenant, ID: r.ID, Texto: "x"}); err != nil || n != 0 {
		t.Errorf("tenant B respondeu por A: %d %v", n, err)
	}
	if n, err := q.FalharMensagem(ctx, db.FalharMensagemParams{TenantID: b.tenant, ID: r.ID, MotivoFalha: "x"}); err != nil || n != 0 {
		t.Errorf("tenant B falhou resposta de A: %d %v", n, err)
	}
}

func TestMensagemChaveRepetidaNaoDuplica(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	_, c, msg := conversaCom(t, q, a, uuid(11))
	_, err := q.InserirMensagemUsuario(ctx, db.InserirMensagemUsuarioParams{TenantID: a.tenant, ConversaID: c.ID,
		Texto: "Qual o prazo?", ChaveIdempotencia: uuid(11), CriadaPor: a.usuario})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("mesma chave não grava de novo: %v", err)
	}
	l, err := q.ListarMensagensConversa(ctx, db.ListarMensagensConversaParams{TenantID: a.tenant, ConversaID: c.ID})
	if err != nil || len(l) != 1 || l[0].ID != msg.ID || l[0].Estado != "enviada" {
		t.Fatalf("uma mensagem só: %+v %v", l, err)
	}
}

func TestUmaRespostaPorVez(t *testing.T) {
	tx, a, _ := prepararTx(t)
	q, ctx := db.New(tx), t.Context()
	_, c, msg := conversaCom(t, q, a, uuid(12))
	r, err := q.InserirResposta(ctx, db.InserirRespostaParams{TenantID: a.tenant, ConversaID: c.ID})
	if err != nil || r.Estado != "respondendo" {
		t.Fatalf("resposta nasce respondendo: %+v %v", r, err)
	}
	segunda := func(q *db.Queries) error {
		_, err := q.InserirResposta(ctx, db.InserirRespostaParams{TenantID: a.tenant, ConversaID: c.ID})
		return err
	}
	if cod := violacao(t, tx, segunda); cod != "23505" {
		t.Fatalf("segunda resposta respondendo barra no índice único: %q", cod)
	}
	p := db.ResponderMensagemParams{TenantID: a.tenant, ID: r.ID, Texto: "Quinze dias.", TokensEntrada: 10, TokensSaida: 5,
		CustoCentavos: pgtype.Numeric{Int: big.NewInt(3), Exp: -2, Valid: true}, Modelo: ia.ModeloConversa}
	if n, err := q.ResponderMensagem(ctx, p); err != nil || n != 1 {
		t.Fatalf("respondendo -> respondida: %d %v", n, err)
	}
	if n, err := q.ResponderMensagem(ctx, p); err != nil || n != 0 {
		t.Fatalf("responder de novo não sobrescreve: %d %v", n, err)
	}
	if cod := violacao(t, tx, segunda); cod != "" {
		t.Fatalf("respondida libera a próxima resposta: %q", cod)
	}
	l, err := q.ListarMensagensConversa(ctx, db.ListarMensagensConversaParams{TenantID: a.tenant, ConversaID: c.ID})
	if err != nil || len(l) != 2 || l[0].ID != msg.ID || l[1].ID != r.ID || l[1].Texto != "Quinze dias." {
		t.Fatalf("mensagens em ordem: %+v %v", l, err)
	}
}

func TestApagarMinutaZeraOrigemEApagaConversa(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	origem, c, msg := conversaCom(t, q, a, uuid(13))
	derivada := minutaModo(t, q, a, "minuta", origem.ID)
	if derivada.OrigemID != origem.ID || derivada.Estado != "gerando" {
		t.Fatalf("minuta derivada guarda a origem: %+v", derivada)
	}
	if _, err := q.ApagarMinuta(ctx, db.ApagarMinutaParams{TenantID: a.tenant, ID: origem.ID}); err != nil {
		t.Fatal(err)
	}
	if m, err := q.AcharMinuta(ctx, db.AcharMinutaParams{TenantID: a.tenant, ID: derivada.ID}); err != nil || m.OrigemID.Valid {
		t.Fatalf("apagar a origem zera origem_id e mantém a derivada: %+v %v", m.OrigemID, err)
	}
	if _, err := q.AcharConversaDaMinuta(ctx, db.AcharConversaDaMinutaParams{TenantID: a.tenant, MinutaID: origem.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("conversa vai com a minuta: %v", err)
	}
	if _, err := q.AcharMensagem(ctx, db.AcharMensagemParams{TenantID: a.tenant, ID: msg.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("mensagens vão com a conversa %v: %v", c.ID, err)
	}
}

func TestPapelEEstadoDaMensagem(t *testing.T) {
	tx, a, _ := prepararTx(t)
	_, c, _ := conversaCom(t, db.New(tx), a, uuid(14))
	casos := map[string]string{
		"usuario respondendo":   `INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, texto, estado, chave_idempotencia) VALUES ($1, $2, 'usuario', 'oi', 'respondendo', uuidv7())`,
		"assistente enviada":    `INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, estado) VALUES ($1, $2, 'assistente', 'enviada')`,
		"usuario sem chave":     `INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, texto, estado) VALUES ($1, $2, 'usuario', 'oi', 'enviada')`,
		"usuario sem texto":     `INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, estado, chave_idempotencia) VALUES ($1, $2, 'usuario', 'enviada', uuidv7())`,
		"assistente com chave":  `INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, estado, chave_idempotencia) VALUES ($1, $2, 'assistente', 'respondida', uuidv7())`,
		"texto acima de 60 mil": `INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, texto, estado) VALUES ($1, $2, 'assistente', repeat('a', 60001), 'respondida')`,
	}
	for nome, sql := range casos {
		cod := violacao(t, tx, func(*db.Queries) error {
			_, err := tx.Exec(t.Context(), sql, a.tenant, c.ID)
			return err
		})
		if cod != "23514" {
			t.Errorf("%s: CHECK barra (23514), veio %q", nome, cod)
		}
	}
}
