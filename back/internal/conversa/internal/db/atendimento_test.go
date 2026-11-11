package db_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// Spec 024: as mensagens de um turno e o nome do contato da lista, só do próprio tenant.

// mensagem grava uma mensagem com a hora dada; autor vazio = nulo.
func mensagem(t *testing.T, tx pgx.Tx, tenant, conversa pgtype.UUID, direcao, autor string, em time.Time, automacao bool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := tx.QueryRow(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo,
			conteudo, status, enviada_em, autor, da_automacao)
		VALUES ($1, $2, 'whatsapp', 'wamid.' || uuidv7(), $3, 'text', '{"text": {"body": "x"}}', 'enviada', $4,
			NULLIF($5, ''), $6)
		RETURNING id`, tenant, conversa, direcao, em, autor, automacao).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestMensagensDoTurno(t *testing.T) {
	tx, q := preparar(t)
	a, conversa := conversaComEntrada(t, tx) // entrada de 1 min atrás: depois do gatilho, fica fora
	b, _ := conversaComEntrada(t, tx)
	agora := time.Now().Truncate(time.Microsecond) // a precisão do timestamptz
	em := func(minutos float64) time.Time { return agora.Add(time.Duration(minutos * float64(time.Minute))) }

	mensagem(t, tx, a, conversa, "entrada", "cliente", em(-10), false) // antes da última saída: outra rajada
	mensagem(t, tx, a, conversa, "saida", "humano", em(-8), false)
	mensagem(t, tx, a, conversa, "entrada", "cliente", em(-5), false)
	gat := mensagem(t, tx, a, conversa, "entrada", "cliente", em(-4), false)
	mensagem(t, tx, a, conversa, "saida", "ia", em(-3), false)
	mensagem(t, tx, a, conversa, "saida", "ia", em(-2.5), true) // da automação, não do agente
	mensagem(t, tx, a, conversa, "saida", "ia", em(-1.5), false)

	ler := func(tenant pgtype.UUID, ate pgtype.Timestamptz) []time.Time {
		t.Helper()
		linhas, err := q.MensagensDoTurno(t.Context(), db.MensagensDoTurnoParams{TenantID: tenant, ConversaID: conversa,
			MensagemGatilhoID: gat, IniciadoEm: pgtype.Timestamptz{Time: em(-3.5), Valid: true}, TerminadoEm: ate})
		if err != nil {
			t.Fatal(err)
		}
		var horas []time.Time
		for _, l := range linhas {
			horas = append(horas, l.EnviadaEm.Time)
		}
		return horas
	}
	confere := func(onde string, veio, quer []time.Time) {
		t.Helper()
		if len(veio) != len(quer) {
			t.Fatalf("%s: %d mensagens, quer %d", onde, len(veio), len(quer))
		}
		for i := range quer {
			if !veio[i].Equal(quer[i]) {
				t.Fatalf("%s: posição %d é %v, quer %v", onde, i, veio[i], quer[i])
			}
		}
	}

	confere("turno fechado", ler(a, pgtype.Timestamptz{Time: em(-2), Valid: true}), []time.Time{em(-5), em(-4), em(-3)})
	confere("em andamento, até agora", ler(a, pgtype.Timestamptz{}), []time.Time{em(-5), em(-4), em(-3), em(-1.5)})
	confere("tenant B não lê as mensagens do A", ler(b, pgtype.Timestamptz{}), nil)

	// Spec 028: o turno do retorno não tem gatilho; aparecem só as respostas da IA, sem rajada do cliente.
	linhas, err := q.MensagensDoTurno(t.Context(), db.MensagensDoTurnoParams{TenantID: a, ConversaID: conversa,
		IniciadoEm: pgtype.Timestamptz{Time: em(-3.5), Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	var horas []time.Time
	for _, l := range linhas {
		horas = append(horas, l.EnviadaEm.Time)
	}
	confere("turno do retorno, sem gatilho", horas, []time.Time{em(-3), em(-1.5)})
}

func TestContatosDasConversas(t *testing.T) {
	tx, q := preparar(t)
	a, conversa := conversaComEntrada(t, tx)
	b, _ := conversaComEntrada(t, tx)
	ids := []pgtype.UUID{conversa, uuid(t, tx)}

	linhas, err := q.ContatosDasConversas(t.Context(), db.ContatosDasConversasParams{TenantID: a, Ids: ids})
	if err != nil || len(linhas) != 1 || linhas[0].ID != conversa || linhas[0].Nome != "Ana" {
		t.Fatalf("o nome do contato da conversa, e nada da que não existe: %+v %v", linhas, err)
	}
	if linhas, err := q.ContatosDasConversas(t.Context(), db.ContatosDasConversasParams{TenantID: b, Ids: ids}); err != nil || len(linhas) != 0 {
		t.Fatalf("tenant B não lê o contato do A: %+v %v", linhas, err)
	}
}
