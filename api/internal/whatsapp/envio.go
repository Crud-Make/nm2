package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
)

// GraphURL é a Graph API da Cloud API; a versão segue a dos exemplos da referência salva.
const GraphURL = "https://graph.facebook.com/v26.0"

// tiposDaMeta traduz o tipo da mídia para o type do envio (send-messages).
var tiposDaMeta = map[string]string{"imagem": "image", "video": "video", "audio": "audio", "documento": "document"}

// Enviar manda a mensagem pelo número da conversa; o erro 190 da Meta marca esse número como caído (spec 007).
func (e *Envio) Enviar(ctx context.Context, tenantID pgtype.UUID, envio conversa.Envio) (string, error) {
	canal, err := e.canalDoNumero(ctx, tenantID, envio.CanalWhatsappID)
	if err != nil {
		return "", err
	}
	id, err := e.enviar(ctx, canal, envio)
	e.anotarQueda(ctx, tenantID, canal.id, err)
	return id, err
}

// enviar manda texto, mídia ou template ao wa_id (POST /{phone-number-id}/messages).
func (e *Envio) enviar(ctx context.Context, canal canalEnvio, envio conversa.Envio) (string, error) {
	corpo := map[string]any{"messaging_product": "whatsapp", "recipient_type": "individual", "to": envio.Para}
	switch {
	case envio.Template != nil:
		corpo["type"] = "template"
		corpo["template"] = payloadTemplate(envio.Template)
	case envio.Arquivo == nil:
		corpo["type"] = "text"
		corpo["text"] = map[string]any{"body": envio.Texto, "preview_url": false}
	default:
		if err := e.anexar(ctx, canal, envio.Arquivo, corpo); err != nil {
			return "", err
		}
	}
	var resp struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if err := e.postarJSON(ctx, canal, "/messages", corpo, &resp); err != nil {
		if _, recusou := errors.AsType[*meta.ErroEnvio](err); !recusou {
			err = fmt.Errorf("%w: %w", conversa.ErrSemConfirmacao, err)
		}
		return "", err
	}
	if len(resp.Messages) == 0 || resp.Messages[0].ID == "" {
		return "", fmt.Errorf("whatsapp: resposta de envio sem id: %w", conversa.ErrSemConfirmacao)
	}
	return resp.Messages[0].ID, nil
}

// anexar sobe o arquivo e põe no corpo o objeto da mídia pelo id (media + send-messages).
func (e *Envio) anexar(ctx context.Context, c canalEnvio, a *conversa.Arquivo, corpo map[string]any) error {
	tipo, ok := tiposDaMeta[a.Tipo]
	if !ok {
		return fmt.Errorf("whatsapp: tipo de mídia %q", a.Tipo)
	}
	id, err := e.subir(ctx, c, a)
	if err != nil {
		return fmt.Errorf("%w: %w", conversa.ErrNaoSaiu, err)
	}
	objeto := map[string]any{"id": id}
	switch {
	case tipo == "audio":
		objeto["voice"] = a.Voz // nota de voz: aparece com o play (audio-messages)
	case tipo == "document":
		objeto["filename"] = a.NomeArquivo
		fallthrough
	case a.Legenda != "":
		objeto["caption"] = a.Legenda
	}
	corpo["type"] = tipo
	corpo[tipo] = objeto
	return nil
}

// subir é o POST /{phone-number-id}/media em multipart; devolve o media id.
func (e *Envio) subir(ctx context.Context, c canalEnvio, a *conversa.Arquivo) (string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if err := w.WriteField("messaging_product", "whatsapp"); err != nil {
		return "", fmt.Errorf("montar upload: %w", err)
	}
	if err := w.WriteField("type", a.Mime); err != nil {
		return "", fmt.Errorf("montar upload: %w", err)
	}
	cab := textproto.MIMEHeader{}
	cab.Set("Content-Disposition", multipart.FileContentDisposition("file", nomeOuPadrao(a.NomeArquivo)))
	cab.Set("Content-Type", a.Mime)
	parte, err := w.CreatePart(cab)
	if err != nil {
		return "", fmt.Errorf("montar upload: %w", err)
	}
	if _, err := parte.Write(a.Dados); err != nil {
		return "", fmt.Errorf("montar upload: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", fmt.Errorf("montar upload: %w", err)
	}
	var resp struct {
		ID string `json:"id"`
	}
	ctx, cancelar := context.WithTimeout(ctx, meta.PrazoUpload)
	defer cancelar()
	if err := e.postar(ctx, c, "/media", w.FormDataContentType(), &buf, &resp); err != nil {
		return "", err
	}
	return resp.ID, nil
}

func nomeOuPadrao(nome string) string {
	if nome == "" {
		return "arquivo"
	}
	return nome
}

func (e *Envio) postarJSON(ctx context.Context, c canalEnvio, caminho string, corpo, saida any) error {
	bruto, err := json.Marshal(corpo)
	if err != nil {
		return fmt.Errorf("montar envio: %w", err)
	}
	ctx, cancelar := context.WithTimeout(ctx, meta.PrazoEnvio)
	defer cancelar()
	return e.postar(ctx, c, caminho, "application/json", bytes.NewReader(bruto), saida)
}

func (e *Envio) postar(ctx context.Context, c canalEnvio, caminho, tipo string, corpo io.Reader, saida any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.base+"/"+c.phoneNumberID+caminho, corpo)
	if err != nil {
		return fmt.Errorf("montar requisição: %w", err)
	}
	req.Header.Set("Content-Type", tipo)
	meta.Bearer(req, c.token)
	if err := meta.Chamar(e.http, req, saida); err != nil {
		return fmt.Errorf("whatsapp %s: %w", caminho, err)
	}
	return nil
}
