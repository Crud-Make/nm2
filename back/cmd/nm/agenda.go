package main

import (
	"context"
	"crypto/sha256"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/agenda"
	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
)

// montarAgenda liga o módulo da agenda (spec 006). Sem GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET e GOOGLE_REDIRECT_URL
// o servidor sobe e as rotas do Google respondem 503; o resto do sistema não depende da agenda.
func montarAgenda(cfg config.Config, pool *pgxpool.Pool) (*agenda.Modulo, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, err
	}
	var g agenda.Google = semGoogle{}
	if gcfg, err := google.ConfigDoAmbiente(os.Getenv); err != nil {
		slog.Warn("agenda do Google desligada", "erro", err)
	} else {
		g = agenda.NovoGoogle(google.Novo(gcfg))
	}
	chaveState := sha256.Sum256([]byte("agenda-state:" + cfg.ChaveCifra))
	return agenda.New(pool, c, g, chaveState[:])
}

// semGoogle responde "fora do ar" a tudo: é o Google sem credenciais configuradas.
type semGoogle struct{}

func (semGoogle) URLAutorizacao(string) string { return "/agenda?conexao=erro" }

func (semGoogle) Trocar(context.Context, string) ([]byte, error) { return nil, google.ErrIndisponivel }

func (semGoogle) Agenda(context.Context, []byte) (agenda.Calendario, error) {
	return nil, google.ErrIndisponivel
}
