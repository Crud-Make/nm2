package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/captacao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// primeiraMensagem liga a captação ao envio de template. Ainda sem o caso de uso de envio de template da
// conversa (spec 009) neste branch, falha de propósito: o lead fica com um humano e o motivo diz por quê.
type primeiraMensagem struct{}

func (primeiraMensagem) EnviarPrimeiraMensagem(context.Context, pgtype.UUID, pgtype.UUID, pgtype.UUID, map[string]string) error {
	return errors.New("envio de template indisponível")
}

func montarCaptacao(cfg config.Config, pool *pgxpool.Pool) (*captacao.Modulo, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, err
	}
	return captacao.New(pool, c, cfg.APIURLPublica, primeiraMensagem{}), nil
}
