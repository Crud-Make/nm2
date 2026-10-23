// Package google fala com o Google Agenda: OAuth web server, freeBusy e eventos, por REST com net/http.
package google

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

var (
	// ErrRevogado avisa que o Google respondeu invalid_grant: a agenda precisa ser conectada de novo.
	ErrRevogado = errors.New("google: autorização revogada ou vencida")
	// ErrEscopo avisa que o admin não concedeu todos os escopos pedidos.
	ErrEscopo = errors.New("google: escopos da agenda não concedidos")
	// ErrIndisponivel cobre timeout, erro 5xx e cota esgotada depois das tentativas.
	ErrIndisponivel = errors.New("google: agenda indisponível")
	// ErrNaoEncontrado avisa que o evento não existe mais no Google.
	ErrNaoEncontrado = errors.New("google: evento não encontrado")
)

// Escopos mínimos da spec 006: eventos dos calendários da própria conta e leitura de livre/ocupado.
var escopos = []string{
	"https://www.googleapis.com/auth/calendar.events.owned",
	"https://www.googleapis.com/auth/calendar.freebusy",
}

const (
	apiCalendar = "https://www.googleapis.com/calendar/v3"
	timeout     = 10 * time.Second
	tentativas  = 3
)

// Config traz as credenciais do app OAuth registrado no Google Cloud.
type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// ConfigDoAmbiente lê GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET e GOOGLE_REDIRECT_URL; getenv é injetado para o teste.
func ConfigDoAmbiente(getenv func(string) string) (Config, error) {
	c := Config{
		ClientID:     getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:  getenv("GOOGLE_REDIRECT_URL"),
	}
	var faltando []string
	for _, v := range [][2]string{{"GOOGLE_CLIENT_ID", c.ClientID}, {"GOOGLE_CLIENT_SECRET", c.ClientSecret}, {"GOOGLE_REDIRECT_URL", c.RedirectURL}} {
		if v[1] == "" {
			faltando = append(faltando, v[0])
		}
	}
	if len(faltando) > 0 {
		return Config{}, fmt.Errorf("variáveis de ambiente do Google faltando: %s", strings.Join(faltando, ", "))
	}
	return c, nil
}

// Cliente guarda o app OAuth e o HTTP com timeout; uma instância serve todos os tenants.
type Cliente struct {
	oauth  oauth2.Config
	http   *http.Client
	api    string
	espera time.Duration // primeira espera do backoff; dobra a cada tentativa
}

// Novo monta o cliente com os endpoints do Google.
func Novo(cfg Config) *Cliente {
	return &Cliente{
		oauth: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       escopos,
			Endpoint: oauth2.Endpoint{ //nolint:gosec // URLs públicas do Google, não são credenciais
				AuthURL:   "https://accounts.google.com/o/oauth2/v2/auth",
				TokenURL:  "https://oauth2.googleapis.com/token",
				AuthStyle: oauth2.AuthStyleInParams,
			},
		},
		http:   &http.Client{Timeout: timeout},
		api:    apiCalendar,
		espera: 200 * time.Millisecond,
	}
}
