package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/captacao"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
)

// primeiraMensagem liga a captação ao envio de template do módulo conversa (spec 009).
type primeiraMensagem struct{ conversas *conversa.Modulo }

func (p primeiraMensagem) EnviarPrimeiraMensagem(ctx context.Context, tenantID, conversaID, templateID, chave pgtype.UUID, variaveis map[string]string) error {
	return p.conversas.EnviarTemplateDoSistema(ctx, tenantID, conversaID, templateID, chave, variaveis)
}

func montarCaptacao(cfg config.Config, pool *pgxpool.Pool, conversas *conversa.Modulo) (*captacao.Modulo, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, err
	}
	return captacao.New(pool, c, cfg.APIURLPublica, primeiraMensagem{conversas}), nil
}
