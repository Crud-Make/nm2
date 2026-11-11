package db_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// Spec 021, filtro "Com consulta aberta": só as conversas do tenant com consulta aguardando a equipe ou o cliente.

// comConsulta cria no tenant uma conversa e, com status não vazio, uma consulta nesse status.
func comConsulta(t *testing.T, tx pgx.Tx, tenant pgtype.UUID, status string) pgtype.UUID {
	t.Helper()
	var conversa pgtype.UUID
	err := tx.QueryRow(t.Context(), `WITH ct AS (
			INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, 'whatsapp', uuidv7()::text) RETURNING id)
		INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT $1, id, 'whatsapp', now() FROM ct
		RETURNING id`, tenant).Scan(&conversa)
	if err != nil {
		t.Fatal(err)
	}
	if status == "" {
		return conversa
	}
	if _, err := tx.Exec(t.Context(), `INSERT INTO consultas (tenant_id, conversa_id, status, tipo, titulo, situacao, falta,
			origem, fechada_em)
		VALUES ($1, $2, $3, 'duvida', 't', 's', 'f', 'agente',
			CASE WHEN $3 IN ('resolvida', 'assumida', 'cancelada') THEN now() END)`, tenant, conversa, status); err != nil {
		t.Fatal(err)
	}
	return conversa
}

func TestListarConversasComConsulta(t *testing.T) {
	tx, q := preparar(t)
	a, _ := conversaComEntrada(t, tx)
	b, _ := conversaComEntrada(t, tx)
	equipe := comConsulta(t, tx, a, "aguardando_equipe")
	cliente := comConsulta(t, tx, a, "aguardando_cliente")
	comConsulta(t, tx, a, "resolvida")
	comConsulta(t, tx, a, "")
	comConsulta(t, tx, b, "aguardando_equipe")
	listar := func(tenant pgtype.UUID, so bool) map[pgtype.UUID]bool {
		linhas, err := q.ListarConversas(t.Context(), db.ListarConversasParams{
			TenantID: tenant, ComConsulta: so, Janela: pgtype.Interval{Microseconds: time.Hour.Microseconds(), Valid: true},
			CursorEm: pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true},
			CursorID: pgtype.UUID{Bytes: [16]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, Valid: true},
			Limite:   50,
		})
		if err != nil {
			t.Fatal(err)
		}
		ids := map[pgtype.UUID]bool{}
		for _, l := range linhas {
			ids[l.ID] = true
		}
		return ids
	}
	if ids := listar(a, true); len(ids) != 2 || !ids[equipe] || !ids[cliente] {
		t.Fatalf("só as duas com consulta aberta do A: %v", ids)
	}
	if ids := listar(a, false); len(ids) != 5 {
		t.Fatalf("sem o filtro, todas as do A: %v", ids)
	}
	n, err := q.ContarConversas(t.Context(), db.ContarConversasParams{
		TenantID: a, ComConsulta: true, Janela: pgtype.Interval{Microseconds: time.Hour.Microseconds(), Valid: true},
	})
	if err != nil || n.Todas != 2 {
		t.Fatalf("a contagem das abas segue o filtro: %+v %v", n, err)
	}
}
