package main

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
)

// montarRecrutamento liga os candidatos (spec 048 parte a); a foto fica cifrada no MIDIA_DIR (decisão 008).
func montarRecrutamento(cfg config.Config, pool *pgxpool.Pool) (*recrutamento.Servico, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, fmt.Errorf("cifra do recrutamento: %w", err)
	}
	s, err := recrutamento.New(pool, c, cfg.MidiaDir)
	if err != nil {
		return nil, fmt.Errorf("montar recrutamento: %w", err)
	}
	return s, nil
}
