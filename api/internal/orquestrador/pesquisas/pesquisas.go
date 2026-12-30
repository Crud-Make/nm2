// Package pesquisas mostra à direção o que foi pesquisado na internet, ou recusado (spec 115, itens 11 e 12b), e o que foi consultado
// em julgado e em lei (spec 116, item 14), e registra as pesquisas feitas fora do chat.
package pesquisas

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Nomes é a porta do módulo usuario: o nome de cada pessoa pelo id.
type Nomes = func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)

// semPessoa é o nome da pesquisa que ninguém da equipe pediu.
const semPessoa = "Agente de IA"

// Pesquisa é o CacoPesquisa do contrato; o id da do chat é o da pergunta, que tem uma pesquisa só. Onde é só da consulta a julgado e lei.
type Pesquisa struct {
	ID            string    `json:"id"`
	Origem        string    `json:"origem"`
	Quem          string    `json:"quem"`
	Onde          string    `json:"onde,omitempty"`
	Tema          string    `json:"tema,omitempty"`
	Termos        []string  `json:"termos,omitempty"`
	Resultado     string    `json:"resultado"`
	Motivo        string    `json:"motivo,omitempty"`
	Buscas        int32     `json:"buscas"`
	Fontes        []string  `json:"fontes"`
	DurMs         int64     `json:"durMs"`
	CustoCentavos float64   `json:"custoCentavos"`
	CriadaEm      time.Time `json:"criadaEm"`
}

// Listar devolve as 100 mais novas do tenant, de todas as origens juntas, com o nome de quem pediu.
func Listar(ctx context.Context, pool *pgxpool.Pool, nomes Nomes, tenant pgtype.UUID) ([]Pesquisa, error) {
	linhas, err := db.New(pool).ListarPesquisasWeb(ctx, db.ListarPesquisasWebParams{TenantID: tenant, Ferramentas: deTribunal()})
	if err != nil {
		return nil, fmt.Errorf("listar pesquisas na internet: %w", err)
	}
	ids := make([]pgtype.UUID, len(linhas))
	for i, l := range linhas {
		ids[i] = l.UsuarioID
	}
	quem, err := nomes(ctx, tenant, ids)
	if err != nil {
		return nil, fmt.Errorf("nomes de quem pesquisou: %w", err)
	}
	out := make([]Pesquisa, len(linhas))
	for i, l := range linhas {
		out[i] = Pesquisa{ID: l.ID.String(), Origem: l.Origem, Quem: quem[l.UsuarioID], Tema: l.Tema.String, Termos: l.Termos,
			Resultado: l.Resultado, Motivo: l.Motivo.String, Buscas: l.Buscas, Fontes: l.Enderecos, DurMs: int64(l.DurMs),
			CustoCentavos: l.CustoCentavos, CriadaEm: l.CriadaEm.Time}
		if l.Ferramenta != "" {
			out[i].completar(l)
		}
		if !l.UsuarioID.Valid {
			out[i].Quem = semPessoa
		}
	}
	return out, nil
}

// Rotas entrega GET /v1/caco/pesquisas, só para o administrador.
func Rotas(v sessao.Validador, pool *pgxpool.Pool, nomes Nomes) []rota.Rota {
	h := func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		itens, err := Listar(r.Context(), pool, nomes, quem.TenantID)
		if err != nil {
			slog.ErrorContext(r.Context(), "caco: pesquisas na internet", "tenant_id", quem.TenantID.String(), "erro", err)
			sessao.Problema(w, http.StatusInternalServerError, "erro interno")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"itens": itens}); err != nil {
			slog.WarnContext(r.Context(), "caco: escrever pesquisas", "erro", err) // cliente que já foi embora
		}
	}
	return []rota.Rota{{Metodo: http.MethodGet, Caminho: "/v1/caco/pesquisas",
		Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(120, time.Minute), h)}}
}
