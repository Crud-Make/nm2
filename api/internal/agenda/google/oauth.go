package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"golang.org/x/oauth2"
)

// URLAutorizacao leva o admin ao consentimento; offline e consent garantem o refresh token.
func (c *Cliente) URLAutorizacao(state string) string {
	return c.oauth.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
}

// Trocar troca o code pelo token, confere os escopos concedidos e devolve o token em JSON para cifrar e gravar.
func (c *Cliente) Trocar(ctx context.Context, code string) ([]byte, error) {
	tok, err := c.oauth.Exchange(c.comHTTP(ctx), code)
	if err != nil {
		return nil, traduzirOAuth(err, "trocar code do google")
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
		return nil, fmt.Errorf("serializar token do google: %w", err)
	}
	return b, nil
}

// Agenda abre a sessão REST com o token gravado; o access token é renovado sozinho pelo refresh token.
func (c *Cliente) Agenda(ctx context.Context, token []byte) (*Agenda, error) {
	var tok oauth2.Token
	if err := json.Unmarshal(token, &tok); err != nil {
		return nil, fmt.Errorf("ler token do google: %w", err)
	}
	fonte := c.oauth.TokenSource(c.comHTTP(ctx), &tok)
	return &Agenda{
		http:   &http.Client{Timeout: timeout, Transport: &oauth2.Transport{Source: fonte, Base: c.http.Transport}},
		api:    c.api,
		espera: c.espera,
	}, nil
}

// comHTTP faz o oauth2 usar o HTTP com timeout no endpoint de token.
func (c *Cliente) comHTTP(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, c.http)
}

func traduzirOAuth(err error, oque string) error {
	var re *oauth2.RetrieveError
	if errors.As(err, &re) && re.ErrorCode == "invalid_grant" {
		return fmt.Errorf("%s: %w", oque, ErrRevogado)
	}
	return fmt.Errorf("%s: %w", oque, err)
}
