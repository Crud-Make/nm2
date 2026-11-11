package conversa

import (
	"bytes"
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 017, item 15: reenviar leva o nome atual do contato, com o mesmo idEntrega.
func TestReenviarWebhookLevaONomeAtual(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	var destino string
	err := e.pool.QueryRow(t.Context(), `INSERT INTO destinos_webhook (tenant_id, nome, url, eventos, segredo_cifrado)
		VALUES ($1, 'Planilha', 'https://example.com', '{mensagem.recebida}', '\x00') RETURNING id::text`, e.tenant).Scan(&destino)
	if err != nil {
		t.Fatal(err)
	}
	e.receber(t, "whatsapp", "5511900000001", "w1", base)
	if _, err := e.pool.Exec(t.Context(), "UPDATE contatos SET nome = 'Beatriz' WHERE tenant_id = $1", e.tenant); err != nil {
		t.Fatal(err)
	}
	var entrega pgtype.UUID
	var idAntes string
	err = e.pool.QueryRow(t.Context(), "SELECT id, id_entrega::text FROM entregas_webhook WHERE destino_id = $1", destino).Scan(&entrega, &idAntes)
	if err != nil {
		t.Fatal(err)
	}
	c, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	recarregar := func(ctx context.Context, t pgtype.UUID, d map[string]any) (map[string]any, error) {
		return RecarregarParaWebhook(ctx, e.pool, t, d)
	}
	m := webhook.New(e.pool, c, map[webhook.Evento]webhook.Recarregador{webhook.MensagemRecebida: recarregar})
	r, err := m.Reenviar(t.Context(), e.tenant, entrega)
	if err != nil || r.IDEntrega.String() != idAntes || r.UltimoErro != "" {
		t.Fatalf("reenviar = %+v, %v", r, err)
	}
	var corpo string
	if err := e.pool.QueryRow(t.Context(), "SELECT corpo::text FROM entregas_webhook WHERE id = $1", entrega).Scan(&corpo); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(corpo, `"nome": "Beatriz"`) || !strings.Contains(corpo, idAntes) {
		t.Errorf("corpo reenviado = %s; quero o nome novo e o mesmo idEntrega", corpo)
	}
}
