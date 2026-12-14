package midia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// graphPadrao é a Graph API da Meta para o GET /{media-id} do WhatsApp (doc "media", v26.0).
const graphPadrao = "https://graph.facebook.com/v26.0"

// tempoConsulta limita o GET /{media-id}; o download do arquivo tem o tempo do job.
const tempoConsulta = 15 * time.Second

// TokenWhatsApp devolve o token de acesso do canal WhatsApp do tenant; quem implementa é o módulo whatsapp.
type TokenWhatsApp func(ctx context.Context, tenant pgtype.UUID) (string, error)

// errDefinitivo é a falha que tentar de novo não resolve: a mídia vira indisponível na hora.
var errDefinitivo = errors.New("mídia não pode ser baixada")

// buscador abre o arquivo na Meta: WhatsApp pelo media id (URL de 5 min com Bearer), Instagram pela payload.url.
type buscador struct {
	cliente   *http.Client
	graph     string
	token     TokenWhatsApp
	evolution BaixarEvolution
}

// BaixarEvolution abre a mídia recebida pela Evolution a partir da chave da mensagem; quem implementa é o módulo evolution.
type BaixarEvolution func(ctx context.Context, tenant pgtype.UUID, origem string) (io.ReadCloser, error)

func (b buscador) abrir(ctx context.Context, tenant pgtype.UUID, canal, origem string) (io.ReadCloser, error) {
	switch canal {
	case CanalWhatsApp:
		token, err := b.token(ctx, tenant)
		if err != nil {
			return nil, fmt.Errorf("token do whatsapp: %w", err)
		}
		endereco, err := b.urlDoWhatsApp(ctx, origem, token)
		if err != nil {
			return nil, err
		}
		return b.get(ctx, endereco, token)
	case CanalInstagram:
		return b.get(ctx, origem, "")
	case CanalEvolution:
		return b.evolution(ctx, tenant, origem)
	default:
		return nil, fmt.Errorf("%w: canal %q", errDefinitivo, canal)
	}
}

// urlDoWhatsApp troca o media id pela URL de download, que vale 5 minutos.
func (b buscador) urlDoWhatsApp(ctx context.Context, mediaID, token string) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, tempoConsulta)
	defer cancelar()
	corpo, err := b.get(ctx, b.graph+"/"+url.PathEscape(mediaID), token)
	if err != nil {
		return "", err
	}
	defer corpo.Close() //nolint:errcheck // só leitura
	var r struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(io.LimitReader(corpo, 1<<16)).Decode(&r); err != nil || r.URL == "" {
		return "", fmt.Errorf("resposta do media id ilegível: %w", err)
	}
	return r.URL, nil
}

// get exige https: a URL vem da Meta, e nada sai para endereço interno por engano.
func (b buscador) get(ctx context.Context, endereco, token string) (io.ReadCloser, error) {
	u, err := url.Parse(endereco)
	if err != nil || u.Scheme != "https" {
		return nil, fmt.Errorf("%w: url sem https", errDefinitivo)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return nil, fmt.Errorf("montar pedido: %w", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := b.cliente.Do(req)
	if err != nil {
		return nil, fmt.Errorf("pedido à meta: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close() // o status já diz o que importa
		return nil, fmt.Errorf("meta respondeu %d", resp.StatusCode)
	}
	return resp.Body, nil
}
