package microsoft

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Codigo é o que a pessoa usa para entrar em outro aparelho (fluxo device code).
type Codigo struct {
	codigoAparelho string
	Mensagem       string // pronta para mostrar: traz a URL e o código
	CodigoUsuario  string // o que a pessoa digita (user_code)
	Link           string // onde digita (verification_uri)
	intervalo      time.Duration
}

// Token é o par de acesso e renovação; vai cifrado para o banco.
type Token struct {
	Acesso    string    `json:"acesso"`
	Renovacao string    `json:"renovacao"`
	ExpiraEm  time.Time `json:"expira_em"`
}

type respostaToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	IDToken      string `json:"id_token"`
	Erro         string `json:"error"`
}

func (r respostaToken) token(agora time.Time) Token {
	return Token{Acesso: r.AccessToken, Renovacao: r.RefreshToken, ExpiraEm: agora.Add(time.Duration(r.ExpiresIn) * time.Second)}
}

// IniciarLogin pede o código que a pessoa digita em microsoft.com/devicelogin.
func (c *Cliente) IniciarLogin(ctx context.Context) (Codigo, error) {
	var r struct {
		DeviceCode string `json:"device_code"`
		Message    string `json:"message"`
		UserCode   string `json:"user_code"`
		VerifyURI  string `json:"verification_uri"`
		Interval   int    `json:"interval"`
		Erro       string `json:"error"`
	}
	form := url.Values{"client_id": {c.clientID}, "scope": {escopos}}
	if err := c.postar(ctx, c.login+"/devicecode", form, &r); err != nil {
		return Codigo{}, err
	}
	if r.Erro != "" || r.DeviceCode == "" {
		return Codigo{}, fmt.Errorf("pedir código de login: %q", r.Erro)
	}
	return Codigo{codigoAparelho: r.DeviceCode, Mensagem: r.Message, CodigoUsuario: r.UserCode, Link: r.VerifyURI, intervalo: time.Duration(r.Interval) * time.Second}, nil
}

// EsperarLogin consulta no intervalo pedido pela Microsoft até a pessoa entrar, recusar ou o código vencer.
func (c *Cliente) EsperarLogin(ctx context.Context, codigo Codigo) (tok Token, endereco string, err error) {
	intervalo := codigo.intervalo
	form := url.Values{
		"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
		"client_id":   {c.clientID},
		"device_code": {codigo.codigoAparelho},
	}
	for {
		select {
		case <-ctx.Done():
			return Token{}, "", ctx.Err()
		case <-time.After(intervalo):
		}
		var r respostaToken
		if err := c.postar(ctx, c.login+"/token", form, &r); err != nil {
			return Token{}, "", err
		}
		switch r.Erro {
		case "":
			endereco, err := enderecoDoIDToken(r.IDToken)
			return r.token(time.Now()), endereco, err
		case "authorization_pending":
		case "slow_down": // RFC 8628: mais 5 s a cada pedido de calma
			intervalo += 5 * time.Second
		default:
			return Token{}, "", fmt.Errorf("login da microsoft: %q", r.Erro)
		}
	}
}

// Renovar troca o refresh token por um novo par; a Microsoft pode girar o refresh token.
func (c *Cliente) Renovar(ctx context.Context, renovacao string) (Token, error) {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {c.clientID},
		"refresh_token": {renovacao},
		"scope":         {escopos},
	}
	var r respostaToken
	if err := c.postar(ctx, c.login+"/token", form, &r); err != nil {
		return Token{}, err
	}
	if r.Erro != "" || r.AccessToken == "" {
		return Token{}, fmt.Errorf("renovar token da microsoft: %q", r.Erro)
	}
	return r.token(time.Now()), nil
}

// O id_token veio direto do /token por TLS, então a assinatura não precisa ser conferida (OpenID Connect Core 3.1.3.7).
func enderecoDoIDToken(idToken string) (string, error) {
	partes := strings.Split(idToken, ".")
	if len(partes) != 3 {
		return "", errors.New("id_token ausente na resposta do login")
	}
	carga, err := base64.RawURLEncoding.DecodeString(partes[1])
	if err != nil {
		return "", fmt.Errorf("ler id_token: %w", err)
	}
	var claims struct {
		PreferredUsername string `json:"preferred_username"`
	}
	if err := json.Unmarshal(carga, &claims); err != nil {
		return "", fmt.Errorf("ler id_token: %w", err)
	}
	if claims.PreferredUsername == "" {
		return "", errors.New("id_token sem preferred_username")
	}
	return claims.PreferredUsername, nil
}
