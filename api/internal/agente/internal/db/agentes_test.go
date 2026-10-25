package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

const papeis = `[{"papel": "atendimento", "instrucoes": "atenda", "palavras": ["falar com o advogado"]},
	{"papel": "operador", "instrucoes": "organize"}]`

func preparar(t *testing.T) (pgx.Tx, *db.Queries, pgtype.UUID, pgtype.UUID) {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	return tx, db.New(tx), novoTenant(t, tx), novoTenant(t, tx)
}

func novoTenant(t *testing.T, tx pgx.Tx) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := tx.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('agentes') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// gatilho cria uma conversa com uma mensagem recebida e devolve os dois ids.
func gatilho(t *testing.T, tx pgx.Tx, tenant pgtype.UUID) (conversa, mensagem pgtype.UUID) {
	t.Helper()
	err := tx.QueryRow(t.Context(), `WITH ct AS (
			INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, 'whatsapp', uuidv7()::text) RETURNING id),
		cv AS (
			INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT $1, id, 'whatsapp', now() FROM ct
			RETURNING id)
		INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		SELECT $1, id, 'whatsapp', uuidv7()::text, 'entrada', 'text', '{}', 'recebida', now() FROM cv
		RETURNING conversa_id, id`, tenant).Scan(&conversa, &mensagem)
	if err != nil {
		t.Fatal(err)
	}
	return conversa, mensagem
}

func garantir(t *testing.T, q *db.Queries, tenant pgtype.UUID) int64 {
	t.Helper()
	n, err := q.GarantirPapeis(t.Context(), db.GarantirPapeisParams{TenantID: tenant, Papeis: []byte(papeis)})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestGarantirPapeisIdempotente(t *testing.T) {
	_, q, a, _ := preparar(t)
	if n := garantir(t, q, a); n != 2 {
		t.Fatalf("primeira vez cria os dois papéis: %d", n)
	}
	if n := garantir(t, q, a); n != 0 {
		t.Fatalf("segunda vez não cria nada: %d", n)
	}
	lista, err := q.ListarPapeis(t.Context(), a)
	if err != nil || len(lista) != 2 {
		t.Fatalf("dois papéis: %v %v", lista, err)
	}
	for _, p := range lista {
		if p.Ligado || p.VersaoPublicada != 1 {
			t.Fatalf("papel nasce desligado na versão 1: %+v", p)
		}
	}
	papel, err := q.LerPapelParaTurno(t.Context(), db.LerPapelParaTurnoParams{TenantID: a, Papel: "atendimento"})
	if err != nil || papel.Instrucoes != "atenda" || len(papel.PalavrasPassagem) != 1 {
		t.Fatalf("versão publicada do atendimento: %+v %v", papel, err)
	}
	operador, err := q.LerPapelParaTurno(t.Context(), db.LerPapelParaTurnoParams{TenantID: a, Papel: "operador"})
	if err != nil || operador.PalavrasPassagem == nil || len(operador.PalavrasPassagem) != 0 {
		t.Fatalf("operador sem palavras vem com lista vazia: %+v %v", operador, err)
	}
}

func TestAgentesIsolamentoDeTenant(t *testing.T) {
	tx, q, a, b := preparar(t)
	garantir(t, q, a)

	if lista, err := q.ListarPapeis(t.Context(), b); err != nil || len(lista) != 0 {
		t.Fatalf("tenant B não vê os papéis do A: %v %v", lista, err)
	}
	if _, err := q.LerPapelParaTurno(t.Context(), db.LerPapelParaTurnoParams{TenantID: b, Papel: "atendimento"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B não lê o papel do A: %v", err)
	}
	if _, err := q.MudarLigado(t.Context(), db.MudarLigadoParams{TenantID: b, Papel: "atendimento", Ligado: true}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B não liga o papel do A: %v", err)
	}

	conversa, mensagem := gatilho(t, tx, a)
	turno, err := q.AbrirTurno(t.Context(), db.AbrirTurnoParams{TenantID: a, ConversaID: conversa, MensagemGatilhoID: mensagem})
	if err != nil {
		t.Fatal(err)
	}
	if n := fechar(t, q, b, turno); n != 0 {
		t.Fatal("tenant B não fecha o turno do A")
	}
	if n := fechar(t, q, a, turno); n != 1 {
		t.Fatal("tenant A fecha o próprio turno")
	}
}

func fechar(t *testing.T, q *db.Queries, tenant, turno pgtype.UUID) int64 {
	t.Helper()
	n, err := q.FecharTurno(t.Context(), db.FecharTurnoParams{TenantID: tenant, ID: turno, Resultado: "respondeu",
		Vetos: []byte(`[]`), Ferramentas: []byte(`["responder_cliente"]`), Modelo: "m", TokensEntrada: 10, TokensSaida: 5,
		CustoCentavos: 0.42})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMudarLigadoDizSeMudou(t *testing.T) {
	_, q, a, _ := preparar(t)
	garantir(t, q, a)
	for _, c := range []struct{ ligado, mudou bool }{{true, true}, {true, false}, {false, true}} {
		r, err := q.MudarLigado(t.Context(), db.MudarLigadoParams{TenantID: a, Papel: "operador", Ligado: c.ligado})
		if err != nil || r.Ligado != c.ligado || r.Mudou != c.mudou {
			t.Fatalf("ligar %v: %+v %v", c.ligado, r, err)
		}
	}
}

func TestTurnoUmPorGatilhoRetomaEFechaUmaVez(t *testing.T) {
	tx, q, a, _ := preparar(t)
	conversa, mensagem := gatilho(t, tx, a)
	p := db.AbrirTurnoParams{TenantID: a, ConversaID: conversa, MensagemGatilhoID: mensagem}
	turno, err := q.AbrirTurno(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if retomado, err := q.AbrirTurno(t.Context(), p); err != nil || retomado != turno {
		t.Fatalf("turno aberto do mesmo gatilho é retomado: %v %v", retomado, err)
	}
	if fechar(t, q, a, turno) != 1 || fechar(t, q, a, turno) != 0 {
		t.Fatal("o turno fecha uma vez só")
	}
	if _, err := q.AbrirTurno(t.Context(), p); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("gatilho com turno fechado não abre outro: %v", err)
	}
}

func TestTravaDaConversa(t *testing.T) {
	pool := testebanco.Pool(t)
	c1, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer c1.Release()
	c2, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Release()
	var conversa pgtype.UUID
	if err := c1.QueryRow(t.Context(), `SELECT uuidv7()`).Scan(&conversa); err != nil {
		t.Fatal(err)
	}
	q1, q2 := db.New(c1), db.New(c2)
	if ok, err := q1.TravarConversa(t.Context(), conversa); err != nil || !ok {
		t.Fatalf("primeiro trava: %v %v", ok, err)
	}
	if ok, err := q2.TravarConversa(t.Context(), conversa); err != nil || ok {
		t.Fatalf("segundo não trava a mesma conversa: %v %v", ok, err)
	}
	if err := q1.DestravarConversa(t.Context(), conversa); err != nil {
		t.Fatal(err)
	}
	if ok, err := q2.TravarConversa(t.Context(), conversa); err != nil || !ok {
		t.Fatalf("depois de destravar, o outro trava: %v %v", ok, err)
	}
	if err := q2.DestravarConversa(t.Context(), conversa); err != nil {
		t.Fatal(err)
	}
}
