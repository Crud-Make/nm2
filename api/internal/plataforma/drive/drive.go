// Package drive lê o Google Drive do escritório (spec 076): OAuth web server e Drive API v3 por REST com net/http.
// Referência: https://developers.google.com/workspace/drive/api/reference/rest/v3
package drive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

var (
	// ErrRevogado avisa: o Google respondeu invalid_grant ou 401; o Drive precisa ser conectado de novo.
	ErrRevogado = errors.New("drive: autorização revogada ou vencida")
	// ErrEscopo avisa: o admin não concedeu o drive.readonly.
	ErrEscopo = errors.New("drive: escopo não concedido")
	// ErrNaoEncontrado avisa que o arquivo sumiu entre a listagem e o download.
	ErrNaoEncontrado = errors.New("drive: arquivo não encontrado")
)

// Escopo só de leitura (https://developers.google.com/workspace/drive/api/guides/api-specific-auth).
var escopos = []string{"https://www.googleapis.com/auth/drive.readonly"}

const (
	apiDrive = "https://www.googleapis.com/drive/v3"
	timeout  = 60 * time.Second
)

// Config traz o app OAuth do Google Cloud (o mesmo do Gmail) e o retorno próprio do Drive.
type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// ConfigDoAmbiente lê GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET e GOOGLE_DRIVE_MEMORIA_REDIRECT_URL.
func ConfigDoAmbiente(getenv func(string) string) (Config, error) {
	c := Config{ClientID: getenv("GOOGLE_CLIENT_ID"), ClientSecret: getenv("GOOGLE_CLIENT_SECRET"), RedirectURL: getenv("GOOGLE_DRIVE_MEMORIA_REDIRECT_URL")}
	if c.ClientID == "" || c.ClientSecret == "" || c.RedirectURL == "" {
		return Config{}, errors.New("GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET ou GOOGLE_DRIVE_MEMORIA_REDIRECT_URL faltando")
	}
	return c, nil
}

// Cliente guarda o app OAuth; uma instância serve todos os tenants.
type Cliente struct {
	oauth oauth2.Config
	http  *http.Client
	api   string
}

// Novo monta o cliente com os endpoints do Google.
func Novo(cfg Config) *Cliente {
	return &Cliente{
		oauth: oauth2.Config{
			ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, RedirectURL: cfg.RedirectURL, Scopes: escopos,
			Endpoint: oauth2.Endpoint{ //nolint:gosec // URLs públicas do Google, não são credenciais
				AuthURL:   "https://accounts.google.com/o/oauth2/v2/auth",
				TokenURL:  "https://oauth2.googleapis.com/token",
				AuthStyle: oauth2.AuthStyleInParams,
			},
		},
		http: &http.Client{Timeout: timeout}, api: apiDrive,
	}
}

// URLAutorizacao leva ao consentimento; offline e consent garantem o refresh token.
func (c *Cliente) URLAutorizacao(state string) string {
	return c.oauth.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
}

// Trocar troca o code, confere o escopo e devolve o token em JSON para cifrar e gravar.
func (c *Cliente) Trocar(ctx context.Context, code string) ([]byte, error) {
	tok, err := c.oauth.Exchange(c.comHTTP(ctx), code)
	if err != nil {
		return nil, traduzir(err, "trocar code do drive")
	}
	concedidos, _ := tok.Extra("scope").(string)
	for _, e := range escopos {
		if !slices.Contains(strings.Fields(concedidos), e) {
			return nil, ErrEscopo
		}
	}
	if tok.RefreshToken == "" {
		return nil, errors.New("google não devolveu refresh token")
	}
	b, err := json.Marshal(tok) //nolint:gosec // o chamador grava o JSON cifrado (plataforma/cifra)
	if err != nil {
		return nil, fmt.Errorf("serializar token do drive: %w", err)
	}
	return b, nil
}

// Pasta abre a Drive API com o token gravado; o access token é renovado sozinho pelo refresh token.
func (c *Cliente) Pasta(ctx context.Context, token []byte) (*Pasta, error) {
	var tok oauth2.Token
	if err := json.Unmarshal(token, &tok); err != nil {
		return nil, fmt.Errorf("ler token do drive: %w", err)
	}
	fonte := c.oauth.TokenSource(c.comHTTP(ctx), &tok)
	return &Pasta{
		http: &http.Client{Timeout: timeout, Transport: &oauth2.Transport{Source: fonte, Base: c.http.Transport}},
		api:  c.api,
	}, nil
}

func (c *Cliente) comHTTP(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, c.http)
}

func traduzir(err error, oque string) error {
	var re *oauth2.RetrieveError
	if errors.As(err, &re) && re.ErrorCode == "invalid_grant" {
		return fmt.Errorf("%s: %w", oque, ErrRevogado)
	}
	return fmt.Errorf("%s: %w", oque, err)
}
