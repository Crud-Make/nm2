package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
)

// montarRecrutamento liga os candidatos (spec 048 parte a); a foto fica cifrada no MIDIA_DIR (decisão 008) e a
// análise usa o provedor do agente (decisão 010) dentro do teto do escritório (spec 023).
func montarRecrutamento(cfg config.Config, pool *pgxpool.Pool, modelo ia.Modelo) (*recrutamento.Servico, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, fmt.Errorf("cifra do recrutamento: %w", err)
	}
	s, err := recrutamento.New(pool, c, cfg.MidiaDir)
	if err != nil {
		return nil, fmt.Errorf("montar recrutamento: %w", err)
	}
	s.LigarIA(modelo, recrutamento.Teto{
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "recrutamento", centavos)
		},
	})
	return s, nil
}
