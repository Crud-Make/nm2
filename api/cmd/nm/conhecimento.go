package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// montarConhecimento liga a base de conhecimento ao provedor de embedding (decisão 012). Sem OPENAI_API_KEY o servidor
// sobe: as fontes ficam sem_credencial com aviso na Central, e a busca responde 503 (spec 022, cenário 9).
func montarConhecimento(cfg config.Config, pool *pgxpool.Pool) (*conhecimento.Servico, error) {
	// Sem Client.Timeout: o prazo de 60 s é por chamada, pelo contexto (embedding.PrazoChamada).
	s, err := conhecimento.New(pool, embedding.NovoOpenAI(cfg.OpenAIAPIKey, &http.Client{}), cfg.MidiaDir)
	if err != nil {
		return nil, fmt.Errorf("montar conhecimento: %w", err)
	}
	return s, nil
}

// baseDoAgente entrega a busca ao turno do agente no formato dele (agente.Conhecimento).
type baseDoAgente struct{ s *conhecimento.Servico }

func (b baseDoAgente) TemFontes(ctx context.Context, tenant pgtype.UUID, papel string) (bool, error) {
	return b.s.TemFontes(ctx, tenant, papel)
}

func (b baseDoAgente) Buscar(ctx context.Context, tenant pgtype.UUID, papel, pergunta string, limite int) ([]agente.Trecho, error) {
	r, err := b.s.Buscar(ctx, tenant, papel, pergunta, limite)
	if err != nil {
		return nil, err
	}
	trechos := make([]agente.Trecho, 0, len(r.Itens))
	for _, t := range r.Itens {
		trechos = append(trechos, agente.Trecho(t))
	}
	return trechos, nil
}
