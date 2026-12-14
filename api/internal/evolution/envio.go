package evolution

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/evolution/internal/db"
)

// ErrSemInstancia é o escritório sem número conectado pela Evolution.
var ErrSemInstancia = errors.New("evolution: escritório sem instância conectada")

// tiposEvo: o mediatype do sendMedia (image, video, audio, document).
var tiposEvo = map[string]string{"imagem": "image", "video": "video", "audio": "audio", "documento": "document"}

// Enviar manda texto (POST /message/sendText/{instance}) ou mídia em base64 (POST /message/sendMedia/{instance});
// a resposta traz key.id, que vira o id externo da mensagem.
func (m *Modulo) Enviar(ctx context.Context, tenantID pgtype.UUID, e conversa.Envio) (string, error) {
	nome, err := m.instancia(ctx, tenantID)
	if err != nil {
		return "", err
	}
	caminho, corpo := "/message/sendText/"+nome, map[string]any{"number": e.Para, "text": e.Texto}
	if a := e.Arquivo; a != nil {
		tipo, ok := tiposEvo[a.Tipo]
		if !ok {
			return "", fmt.Errorf("evolution: tipo de mídia %q", a.Tipo)
		}
		caminho = "/message/sendMedia/" + nome
		corpo = map[string]any{
			"number": e.Para, "mediatype": tipo, "mimetype": a.Mime, "media": base64.StdEncoding.EncodeToString(a.Dados),
			"fileName": a.NomeArquivo, "caption": a.Legenda,
		}
	}
	var resp struct {
		Key struct {
			ID string `json:"id"`
		} `json:"key"`
	}
	if err := m.chamar(ctx, http.MethodPost, caminho, corpo, &resp); err != nil {
		return "", err
	}
	if resp.Key.ID == "" {
		return "", errors.New("evolution: resposta de envio sem key.id")
	}
	return resp.Key.ID, nil
}

// Baixar abre a mídia recebida pela chave da mensagem (POST /chat/getBase64FromMediaMessage/{instance}).
func (m *Modulo) Baixar(ctx context.Context, tenantID pgtype.UUID, origem string) (io.ReadCloser, error) {
	nome, err := m.instancia(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var chave json.RawMessage = []byte(origem)
	var resp struct {
		Base64 string `json:"base64"`
	}
	if err := m.chamar(ctx, http.MethodPost, "/chat/getBase64FromMediaMessage/"+nome, map[string]any{"message": map[string]any{"key": chave}}, &resp); err != nil {
		return nil, err
	}
	dados, err := base64.StdEncoding.DecodeString(resp.Base64)
	if err != nil {
		return nil, fmt.Errorf("evolution: base64 da mídia: %w", err)
	}
	return io.NopCloser(bytes.NewReader(dados)), nil
}

func (m *Modulo) instancia(ctx context.Context, tenantID pgtype.UUID) (string, error) {
	inst, err := db.New(m.pool).Instancia(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrSemInstancia
	}
	if err != nil {
		return "", fmt.Errorf("ler instância: %w", err)
	}
	return url.PathEscape(inst.NomeInstancia), nil
}
