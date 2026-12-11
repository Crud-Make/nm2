// Package drive fala com o Google Drive (spec 066-I): OAuth web server, busca, download e envio, por REST com net/http.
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
	// ErrEscopo avisa: a pessoa não concedeu todos os escopos pedidos.
	ErrEscopo = errors.New("drive: escopos não concedidos")
	// ErrIndisponivel cobre timeout, 5xx e cota esgotada.
	ErrIndisponivel = errors.New("drive: google drive indisponível")
	// ErrNaoEncontrado avisa: o arquivo não existe ou não é visível para a conta.
	ErrNaoEncontrado = errors.New("drive: arquivo não encontrado")
	// ErrTipo avisa: o arquivo não é Google Docs, PDF nem texto.
	ErrTipo = errors.New("drive: tipo de arquivo não aceito")
	// ErrGrande avisa: passou do teto de download.
	ErrGrande = errors.New("drive: arquivo grande demais")
)

// Escopos (https://developers.google.com/workspace/drive/api/guides/api-specific-auth): drive.readonly para buscar e
// baixar qualquer arquivo da conta sem o Google Picker; drive.file para criar o .docx exportado.
var escopos = []string{
	"https://www.googleapis.com/auth/drive.readonly",
	"https://www.googleapis.com/auth/drive.file",
}

// Mimes do Drive aceitos como fonte.
const (
	MimeGoogleDocs = "application/vnd.google-apps.document"
	MimePDF        = "application/pdf"
	MimeTexto      = "text/plain"
	mimeDocx       = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
)

const (
	apiDrive  = "https://www.googleapis.com/drive/v3"
	apiUpload = "https://www.googleapis.com/upload/drive/v3"
	timeout   = 30 * time.Second
)

// Config traz o app OAuth do Google Cloud (o mesmo da agenda) e o retorno próprio do Drive.
type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// ConfigDoAmbiente lê GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET e GOOGLE_DRIVE_REDIRECT_URL.
func ConfigDoAmbiente(getenv func(string) string) (Config, error) {
	c := Config{ClientID: getenv("GOOGLE_CLIENT_ID"), ClientSecret: getenv("GOOGLE_CLIENT_SECRET"), RedirectURL: getenv("GOOGLE_DRIVE_REDIRECT_URL")}
	if c.ClientID == "" || c.ClientSecret == "" || c.RedirectURL == "" {
		return Config{}, errors.New("GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET ou GOOGLE_DRIVE_REDIRECT_URL faltando")
	}
	return c, nil
}

// Cliente guarda o app OAuth; uma instância serve todos os tenants.
type Cliente struct {
	oauth  oauth2.Config
	http   *http.Client
	api    string
	upload string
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
		http: &http.Client{Timeout: timeout}, api: apiDrive, upload: apiUpload,
	}
}

// URLAutorizacao leva ao consentimento; offline e consent garantem o refresh token.
func (c *Cliente) URLAutorizacao(state string) string {
	return c.oauth.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
}

// Trocar troca o code, confere os escopos e devolve o token em JSON para cifrar e gravar.
func (c *Cliente) Trocar(ctx context.Context, code string) ([]byte, error) {
	tok, err := c.oauth.Exchange(c.comHTTP(ctx), code)
	if err != nil {
		var re *oauth2.RetrieveError
		if errors.As(err, &re) && re.ErrorCode == "invalid_grant" {
			return nil, ErrRevogado
		}
		return nil, fmt.Errorf("trocar code do drive: %w", err)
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

// Sessao abre o Drive com o token gravado; o access token é renovado sozinho pelo refresh token.
func (c *Cliente) Sessao(ctx context.Context, token []byte) (*Sessao, error) {
	var tok oauth2.Token
	if err := json.Unmarshal(token, &tok); err != nil {
		return nil, fmt.Errorf("ler token do drive: %w", err)
	}
	fonte := c.oauth.TokenSource(c.comHTTP(ctx), &tok)
	return &Sessao{
		http: &http.Client{Timeout: timeout, Transport: &oauth2.Transport{Source: fonte, Base: c.http.Transport}},
		api:  c.api, upload: c.upload,
	}, nil
}

func (c *Cliente) comHTTP(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, c.http)
}
