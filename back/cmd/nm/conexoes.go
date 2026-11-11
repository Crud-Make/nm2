package main

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/agenda"
	"github.com/Crud-Make/nm2/back/internal/conexao"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// montarConexoes liga a tela Conexões (spec 007) aos módulos donos de cada conexão.
// Sem MICROSOFT_CLIENT_ID o servidor sobe e as rotas de login do Outlook respondem 503.
func montarConexoes(cfg config.Config, pool *pgxpool.Pool, e envio, conversas *conversa.Modulo, ag *agenda.Modulo) (*conexao.Modulo, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, err
	}
	ms := microsoft.New(cfg.MicrosoftClientID)
	dep := conexao.Dependencias{
		WhatsApp: e.wa, Instagram: e.ig, Conversas: conversas, Agenda: ag,
		Email: processo.New(pool, c, ms),
	}
	if cfg.MicrosoftClientID != "" {
		dep.Login = ms
	}
	return conexao.New(dep), nil
}
