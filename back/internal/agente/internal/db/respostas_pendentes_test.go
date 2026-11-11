package db_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// Spec 053: um pendente por conversa, a decisão vale uma vez só e o tenant A nunca lê nem decide o do B.

func rascunho(t *testing.T, tx pgx.Tx, q *db.Queries, tenant pgtype.UUID) db.RespostasPendente {
	t.Helper()
	conversa, mensagem := gatilho(t, tx, tenant)
	turno, err := q.AbrirTurno(t.Context(), db.AbrirTurnoParams{TenantID: tenant, ConversaID: conversa, MensagemGatilhoID: mensagem})
	if err != nil {
		t.Fatal(err)
	}
	r, err := q.CriarRascunhoPendente(t.Context(), db.CriarRascunhoPendenteParams{
		TenantID: tenant, ConversaID: conversa, TurnoID: turno, TextoOriginal: "oi\ntudo bem?",
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestUmRascunhoPendentePorConversa(t *testing.T) {
	tx, q, a, _ := preparar(t)
	r := rascunho(t, tx, q, a)
	var mensagem pgtype.UUID
	if err := tx.QueryRow(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		VALUES ($1, $2, 'whatsapp', uuidv7()::text, 'entrada', 'text', '{}', 'recebida', now()) RETURNING id`, a, r.ConversaID).Scan(&mensagem); err != nil {
		t.Fatal(err)
	}
	turno, err := q.AbrirTurno(t.Context(), db.AbrirTurnoParams{TenantID: a, ConversaID: r.ConversaID, MensagemGatilhoID: mensagem})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.CriarRascunhoPendente(t.Context(), db.CriarRascunhoPendenteParams{
		TenantID: a, ConversaID: r.ConversaID, TurnoID: turno, TextoOriginal: "outro",
	}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("segundo pendente na conversa: %v", err)
	}
	n, err := q.DescartarPendenteDaConversa(t.Context(), db.DescartarPendenteDaConversaParams{TenantID: a, ConversaID: r.ConversaID})
	if err != nil || n != 1 {
		t.Fatalf("mensagem nova descarta o antigo: %d %v", n, err)
	}
	if _, err := q.VerRascunhoPendente(t.Context(), db.VerRascunhoPendenteParams{TenantID: a, ConversaID: r.ConversaID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("descartado ainda pendente: %v", err)
	}
	novo, err := q.CriarRascunhoPendente(t.Context(), db.CriarRascunhoPendenteParams{
		TenantID: a, ConversaID: r.ConversaID, TurnoID: turno, TextoOriginal: "outro",
	})
	if err != nil {
		t.Fatalf("descartado o antigo, o turno novo cria o dele: %v", err)
	}
	pendente, err := q.VerRascunhoPendente(t.Context(), db.VerRascunhoPendenteParams{TenantID: a, ConversaID: r.ConversaID})
	if err != nil || pendente.ID != novo.ID || pendente.TextoOriginal != "outro" {
		t.Fatalf("o pendente é o do turno novo: %+v %v", pendente, err)
	}
}

func TestRascunhoEditadoEnviadoUmaVez(t *testing.T) {
	tx, q, a, _ := preparar(t)
	r := rascunho(t, tx, q, a)
	if _, err := q.EditarRascunho(t.Context(), db.EditarRascunhoParams{
		TenantID: a, ID: r.ID, TextoEditado: pgtype.Text{String: "oi, tudo certo?", Valid: true},
	}); err != nil {
		t.Fatal(err)
	}
	quem := admin(t, tx, a)
	enviado, err := q.MarcarRascunhoEnviado(t.Context(), db.MarcarRascunhoEnviadoParams{TenantID: a, ID: r.ID, DecididoPorID: quem})
	if err != nil || enviado.Estado != "editada_e_enviada" || enviado.TextoOriginal != "oi\ntudo bem?" || enviado.DecididoPorID != quem {
		t.Fatalf("enviado guarda original e editado: %+v %v", enviado, err)
	}
	if _, err := q.MarcarRascunhoEnviado(t.Context(), db.MarcarRascunhoEnviadoParams{TenantID: a, ID: r.ID, DecididoPorID: quem}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("segundo clique em Enviar: %v", err)
	}
	if _, err := q.DescartarRascunho(t.Context(), db.DescartarRascunhoParams{TenantID: a, ID: r.ID, DecididoPorID: quem}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("descarta o já enviado: %v", err)
	}
}

func TestRascunhoIsoladoPorTenant(t *testing.T) {
	tx, q, a, b := preparar(t)
	r := rascunho(t, tx, q, a)
	if _, err := q.VerRascunhoPendente(t.Context(), db.VerRascunhoPendenteParams{TenantID: b, ConversaID: r.ConversaID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B lê o rascunho do A: %v", err)
	}
	if _, err := q.EditarRascunho(t.Context(), db.EditarRascunhoParams{
		TenantID: b, ID: r.ID, TextoEditado: pgtype.Text{String: "x", Valid: true},
	}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B edita o do A: %v", err)
	}
	if _, err := q.MarcarRascunhoEnviado(t.Context(), db.MarcarRascunhoEnviadoParams{TenantID: b, ID: r.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B envia o do A: %v", err)
	}
	if _, err := q.DescartarRascunho(t.Context(), db.DescartarRascunhoParams{TenantID: b, ID: r.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B descarta o do A: %v", err)
	}
	if n, err := q.DescartarPendenteDaConversa(t.Context(), db.DescartarPendenteDaConversaParams{TenantID: b, ConversaID: r.ConversaID}); err != nil || n != 0 {
		t.Fatalf("B descarta pela conversa do A: %d %v", n, err)
	}
	if n, err := q.MarcarTurnoRespondido(t.Context(), db.MarcarTurnoRespondidoParams{TenantID: b, ID: r.TurnoID}); err != nil || n != 0 {
		t.Fatalf("B marca o turno do A: %d %v", n, err)
	}
	if _, err := q.DefinirModoAssistido(t.Context(), db.DefinirModoAssistidoParams{TenantID: b, ID: r.ID, ModoAssistido: true}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B liga o modo com id alheio: %v", err)
	}
}

func TestRascunhosPendentesVencidos(t *testing.T) {
	tx, q, a, _ := preparar(t)
	r := rascunho(t, tx, q, a)
	vencidos, err := q.RascunhosPendentesVencidos(t.Context(), pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true})
	if err != nil || !contem(vencidos, r.ID) {
		t.Fatalf("pendente antes do prazo entra: %v", err)
	}
	vencidos, err = q.RascunhosPendentesVencidos(t.Context(), pgtype.Timestamptz{Time: time.Now().Add(-2 * time.Hour), Valid: true})
	if err != nil || contem(vencidos, r.ID) {
		t.Fatalf("recente não entra: %v", err)
	}
}

func contem(rs []db.RascunhosPendentesVencidosRow, id pgtype.UUID) bool {
	for _, r := range rs {
		if r.ID == id {
			return true
		}
	}
	return false
}
