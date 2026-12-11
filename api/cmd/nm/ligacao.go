package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/ligacao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
	"github.com/Crud-Make/nm2/api/nicho/advocacia"
)

// montarLigacao liga o parecer de ligação (spec 050): áudio cifrado no MIDIA_DIR (decisão 008), transcrição pela
// chave da OpenAI da Central (decisão 018, spec 025), parecer pelo provedor do agente (decisão 010) no teto (spec 023).
// A pauta da audiência (spec 033-D) usa a mesma cifra e o mesmo MIDIA_DIR.
func montarLigacao(cfg config.Config, pool *pgxpool.Pool, modelo ia.Modelo, f *chaves.Fonte) (*ligacao.Servico, *audiencia.Pautas, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, nil, fmt.Errorf("cifra da ligação: %w", err)
	}
	// Sem Client.Timeout: o prazo é por chamada, pelo contexto (transcricao.PrazoChamada).
	s, err := ligacao.New(pool, c, cfg.MidiaDir, ligacao.IA{
		Transcritor: transcricao.NovoOpenAI(f.De(chaves.OpenAI), &http.Client{}),
		Modelo:      modelo,
		Publico:     advocacia.Ligacao,
		Teto: ligacao.Teto{
			Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
				return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
			},
			Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
				agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "ligacao", centavos)
			},
		},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("montar ligação: %w", err)
	}
	p, err := audiencia.NovoPautas(pool, c, cfg.MidiaDir)
	if err != nil {
		return nil, nil, fmt.Errorf("montar pautas: %w", err)
	}
	return s, p, nil
}
