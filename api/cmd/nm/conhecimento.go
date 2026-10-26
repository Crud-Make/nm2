package main

import (
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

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
