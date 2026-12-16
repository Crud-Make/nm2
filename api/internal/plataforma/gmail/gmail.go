// Package gmail lê a caixa do Gmail do escritório (spec 067): OAuth web server e Gmail API por REST com net/http.
package gmail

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
	// ErrRevogado avisa: o Google respondeu invalid_grant ou 401; o Gmail precisa ser conectado de novo.
	ErrRevogado = errors.New("gmail: autorização revogada ou vencida")
	// ErrEscopo avisa: o admin não concedeu o gmail.readonly.
	ErrEscopo = errors.New("gmail: escopo não concedido")
	// ErrHistoricoVencido avisa que o historyId saiu da janela do Gmail (404 no history.list).
	ErrHistoricoVencido = errors.New("gmail: historyId vencido")
	// ErrCota avisa 429 ou 403 de limite de uso (https://developers.google.com/workspace/gmail/api/guides/handle-errors).
	ErrCota = errors.New("gmail: cota de uso estourada")
	// ErrNaoEncontrado avisa que a mensagem foi apagada entre o history.list e o messages.get.
	ErrNaoEncontrado = errors.New("gmail: mensagem não encontrada")
)

// Escopo só de leitura (https://developers.google.com/gmail/api/auth/scopes).
var escopos = []string{"https://www.googleapis.com/auth/gmail.readonly"}

const (
	apiGmail = "https://gmail.googleapis.com/gmail/v1/users/me"
	timeout  = 20 * time.Second
)

// Config traz o app OAuth do Google Cloud (o mesmo da agenda e do Drive) e o retorno próprio do Gmail.
type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// ConfigDoAmbiente lê GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET e GOOGLE_GMAIL_REDIRECT_URL.
func ConfigDoAmbiente(getenv func(string) string) (Config, error) {
	c := Config{ClientID: getenv("GOOGLE_CLIENT_ID"), ClientSecret: getenv("GOOGLE_CLIENT_SECRET"), RedirectURL: getenv("GOOGLE_GMAIL_REDIRECT_URL")}
	if c.ClientID == "" || c.ClientSecret == "" || c.RedirectURL == "" {
		return Config{}, errors.New("GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET ou GOOGLE_GMAIL_REDIRECT_URL faltando")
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
		http: &http.Client{Timeout: timeout}, api: apiGmail,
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
		return nil, traduzir(err, "trocar code do gmail")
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
		return nil, fmt.Errorf("serializar token do gmail: %w", err)
	}
	return b, nil
}

// Caixa abre a Gmail API com o token gravado; o access token é renovado sozinho pelo refresh token.
// shortcut: o access token renovado não volta ao banco, então cada rodada acima de 1 h renova de novo; gravar se a cota do token apertar.
func (c *Cliente) Caixa(ctx context.Context, token []byte) (*Caixa, error) {
	var tok oauth2.Token
	if err := json.Unmarshal(token, &tok); err != nil {
		return nil, fmt.Errorf("ler token do gmail: %w", err)
	}
	fonte := c.oauth.TokenSource(c.comHTTP(ctx), &tok)
	return &Caixa{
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

// ApontarPara troca o endereço da Gmail API; só o teste de outro pacote usa (servidor HTTP falso).
func (c *Cliente) ApontarPara(api string) { c.api = api }
