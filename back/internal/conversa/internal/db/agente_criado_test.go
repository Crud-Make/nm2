package db_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// Spec 029: o agente criado da conversa, o filtro "Agente" da caixa e o arquivar que solta as conversas.

func agenteCriado(t *testing.T, tx pgx.Tx, tenant pgtype.UUID, nome string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := tx.QueryRow(t.Context(), `INSERT INTO agentes (tenant_id, papel, nome, assunto, exemplos)
		VALUES ($1, 'criado', $2, 'assunto', '{a,b,c}') RETURNING id`, tenant, nome).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func listarDoAgente(t *testing.T, q *db.Queries, tenant, agente pgtype.UUID) []db.ListarConversasRow {
	t.Helper()
	linhas, err := q.ListarConversas(t.Context(), db.ListarConversasParams{
		TenantID: tenant, Agente: agente, Janela: pgtype.Interval{Microseconds: time.Hour.Microseconds(), Valid: true},
		CursorEm: pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true},
		CursorID: pgtype.UUID{Bytes: [16]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, Valid: true},
		Limite:   50,
	})
	if err != nil {
		t.Fatal(err)
	}
	return linhas
}

func grudar(t *testing.T, q *db.Queries, tenant, conversa, agente pgtype.UUID) int64 {
	t.Helper()
	n, err := q.GrudarAgente(t.Context(), db.GrudarAgenteParams{TenantID: tenant, ID: conversa, AgenteID: agente})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAgenteDaConversa(t *testing.T) {
	tx, q := preparar(t)
	a, c1 := conversaComEntrada(t, tx)
	b, cb := conversaComEntrada(t, tx)
	c2 := comConsulta(t, tx, a, "")
	prev, outro := agenteCriado(t, tx, a, "Previdência"), agenteCriado(t, tx, a, "Família")
	doB := agenteCriado(t, tx, b, "do B")

	if n := grudar(t, q, b, c1, doB); n != 0 {
		t.Fatal("B não gruda agente na conversa do A")
	}
	if n := grudar(t, q, a, c1, prev); n != 1 {
		t.Fatal("conversa sem agente gruda no escolhido")
	}
	if n := grudar(t, q, a, c1, outro); n != 0 {
		t.Fatal("conversa com agente não troca sozinha")
	}
	grudar(t, q, a, c2, outro)
	grudar(t, q, b, cb, doB)

	l := listarDoAgente(t, q, a, prev)
	if len(l) != 1 || l[0].ID != c1 || l[0].AgenteID != prev || l[0].AgenteNome.String != "Previdência" {
		t.Fatalf("o filtro e o nome do agente na linha: %+v", l)
	}
	if l := listarDoAgente(t, q, a, doB); len(l) != 0 {
		t.Fatalf("o filtro com agente do B não mostra nada do A: %+v", l)
	}
	n, err := q.ContarConversas(t.Context(), db.ContarConversasParams{TenantID: a, Agente: prev,
		Janela: pgtype.Interval{Microseconds: time.Hour.Microseconds(), Valid: true}})
	if err != nil || n.Todas != 1 {
		t.Fatalf("a contagem segue o filtro: %+v %v", n, err)
	}
	contexto, err := q.ContextoDoAgente(t.Context(), db.ContextoDoAgenteParams{TenantID: a, ID: c1})
	if err != nil || contexto.AgenteID != prev {
		t.Fatalf("o turno lê o agente da conversa: %+v %v", contexto, err)
	}
	soltar(t, q, a, b, c1, c2, prev, outro, doB)
}

// soltar: o arquivar solta as conversas do agente, o trocar_de_agente solta uma; o B não solta nada do A.
func soltar(t *testing.T, q *db.Queries, a, b, c1, c2, prev, outro, doB pgtype.UUID) {
	t.Helper()
	if _, err := q.SoltarAgente(t.Context(), db.SoltarAgenteParams{TenantID: b, ID: c1}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B não solta a conversa do A: %v", err)
	}
	if n, err := q.SoltarConversasDoAgente(t.Context(), db.SoltarConversasDoAgenteParams{TenantID: b, AgenteID: prev}); err != nil || n != 0 {
		t.Fatalf("B não solta as conversas do agente do A: %d %v", n, err)
	}
	if n, err := q.SoltarConversasDoAgente(t.Context(), db.SoltarConversasDoAgenteParams{TenantID: a, AgenteID: prev}); err != nil || n != 1 {
		t.Fatalf("arquivar solta as conversas do agente: %d %v", n, err)
	}
	if l := listarDoAgente(t, q, a, outro); len(l) != 1 || l[0].ID != c2 {
		t.Fatalf("as do outro agente seguem com ele: %+v", l)
	}
	if _, err := q.SoltarAgente(t.Context(), db.SoltarAgenteParams{TenantID: a, ID: c2}); err != nil {
		t.Fatal(err)
	}
	if l := listarDoAgente(t, q, a, outro); len(l) != 0 {
		t.Fatalf("trocar_de_agente solta a conversa: %+v", l)
	}
	if l := listarDoAgente(t, q, b, doB); len(l) != 1 {
		t.Fatalf("a conversa do B segue com o agente dele: %+v", l)
	}
}
