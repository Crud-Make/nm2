package contato

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Opcao é um contato no seletor de cliente (spec 038, critério 9).
type Opcao struct {
	ID   pgtype.UUID
	Nome string
}

// Opcoes traz até 500 contatos com nome do tenant, em ordem de nome.
func Opcoes(ctx context.Context, b Banco, tenantID pgtype.UUID) ([]Opcao, error) {
	linhas, err := db.New(b).OpcoesPorNome(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar opcoes de contato: %w", err)
	}
	opcoes := make([]Opcao, len(linhas))
	for i, l := range linhas {
		opcoes[i] = Opcao{ID: l.ID, Nome: l.Nome}
	}
	return opcoes, nil
}

type opcaoJSON struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

func rotaOpcoes(v sessao.Validador, pool *pgxpool.Pool) rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), func(w http.ResponseWriter, r *http.Request) {
		opcoesHTTP(w, r, pool)
	})
	return rota.Rota{Metodo: http.MethodGet, Caminho: "/v1/contatos/opcoes", Handler: h}
}

func opcoesHTTP(w http.ResponseWriter, r *http.Request, pool Banco) {
	tenant, _ := sessao.TenantID(r.Context())
	opcoes, err := Opcoes(r.Context(), pool, tenant)
	if err != nil {
		slog.ErrorContext(r.Context(), "contatos: opcoes", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	itens := make([]opcaoJSON, len(opcoes))
	for i, o := range opcoes {
		itens[i] = opcaoJSON{ID: o.ID.String(), Nome: o.Nome}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"itens": itens}); err != nil {
		slog.Warn("contatos: escrever opcoes", "erro", err) // cliente que já foi embora
	}
}
