package instagram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
)

// GraphURL é a API com Login do Instagram (messaging-api-enviar.md:119).
const GraphURL = "https://graph.instagram.com/v26.0"

// tiposDaMeta: no Login do Instagram o arquivo vai só por payload.url (messaging-api-enviar.md:187, :290).
var tiposDaMeta = map[string]string{"imagem": "image", "video": "video", "audio": "audio", "documento": "file"}

// ErrSemURL é o anexo sem a URL pública que a Meta busca.
var ErrSemURL = errors.New("instagram: anexo sem url pública")

// Enviar manda a mensagem; o erro 190 da Meta marca o canal como caído (spec 007).
func (e *Envio) Enviar(ctx context.Context, tenantID pgtype.UUID, envio conversa.Envio) (string, error) {
	id, err := e.enviar(ctx, tenantID, envio)
	e.anotarQueda(ctx, tenantID, err)
	return id, err
}

// enviar manda texto ou anexo ao IGSID pela conta do escritório (POST /{ig-id}/messages).
func (e *Envio) enviar(ctx context.Context, tenantID pgtype.UUID, envio conversa.Envio) (string, error) {
	mensagem, err := corpoDaMensagem(envio)
	if err != nil {
		return "", err
	}
	c, err := e.canal(ctx, tenantID)
	if err != nil {
		return "", err
	}
	bruto, err := json.Marshal(map[string]any{"recipient": map[string]string{"id": envio.Para}, "message": mensagem})
	if err != nil {
		return "", fmt.Errorf("montar envio: %w", err)
	}
	ctx, cancelar := context.WithTimeout(ctx, meta.PrazoEnvio)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.base+"/"+c.igContaID+"/messages", bytes.NewReader(bruto))
	if err != nil {
		return "", fmt.Errorf("montar requisição: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	meta.Bearer(req, c.token)
	var resp struct {
		MessageID string `json:"message_id"`
	}
	if err := meta.Chamar(e.http, req, &resp); err != nil {
		return "", fmt.Errorf("instagram /messages: %w", err)
	}
	if resp.MessageID == "" {
		return "", errors.New("instagram: resposta de envio sem message_id")
	}
	return resp.MessageID, nil
}

func corpoDaMensagem(envio conversa.Envio) (map[string]any, error) {
	a := envio.Arquivo
	if a == nil {
		return map[string]any{"text": envio.Texto}, nil
	}
	tipo, ok := tiposDaMeta[a.Tipo]
	if !ok {
		return nil, fmt.Errorf("instagram: tipo de mídia %q", a.Tipo)
	}
	if a.URL == "" {
		return nil, ErrSemURL
	}
	return map[string]any{"attachment": map[string]any{"type": tipo, "payload": map[string]string{"url": a.URL}}}, nil
}
