package whatsapp

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// Digitando marca a mensagem recebida como lida e mostra "digitando" ao cliente, que some na resposta ou em 25 s
// (POST /{phone-number-id}/messages, typing-indicators); o erro 190 marca o canal como caído, como no envio.
func (e *Envio) Digitando(ctx context.Context, tenantID, canalWhatsappID pgtype.UUID, mensagemIDExterno string) error {
	err := e.digitando(ctx, tenantID, canalWhatsappID, mensagemIDExterno)
	e.anotarQueda(ctx, tenantID, err)
	return err
}

func (e *Envio) digitando(ctx context.Context, tenantID, canalWhatsappID pgtype.UUID, mensagemIDExterno string) error {
	canal, err := e.canalDoNumero(ctx, tenantID, canalWhatsappID)
	if err != nil {
		return err
	}
	corpo := map[string]any{
		"messaging_product": "whatsapp", "status": "read", "message_id": mensagemIDExterno,
		"typing_indicator": map[string]string{"type": "text"},
	}
	var resp struct {
		Success bool `json:"success"`
	}
	if err := e.postarJSON(ctx, canal, "/messages", corpo, &resp); err != nil {
		return err
	}
	if !resp.Success {
		return fmt.Errorf("whatsapp: digitando sem success")
	}
	return nil
}
