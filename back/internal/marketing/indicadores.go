package marketing

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Indicador é uma linha do ranking "Quem indica o escritório" (cenário 8).
type Indicador struct {
	IndicadorContatoID string    `json:"indicadorContatoId,omitempty"`
	Nome               string    `json:"nome"`
	TipoIndicador      string    `json:"tipoIndicador"`
	Indicacoes         int64     `json:"indicacoes"`
	Fecharam           int64     `json:"fecharam"`
	Ultima             time.Time `json:"ultima"`
}

// Ranking é a resposta do ranking: até 50 indicadores, do maior para o menor.
type Ranking struct {
	Itens []Indicador `json:"itens"`
}

// QuemMaisIndica lista os indicadores dos últimos dias com quantas indicações e quantas fecharam (cenário 8).
func QuemMaisIndica(ctx context.Context, b Banco, tenant pgtype.UUID, dias int32) (Ranking, error) {
	linhas, err := db.New(b).QuemMaisIndica(ctx, db.QuemMaisIndicaParams{TenantID: tenant, Dias: dias})
	if err != nil {
		return Ranking{}, fmt.Errorf("quem mais indica: %w", err)
	}
	r := Ranking{Itens: make([]Indicador, 0, len(linhas))}
	for _, l := range linhas {
		r.Itens = append(r.Itens, Indicador{
			IndicadorContatoID: idOuVazio(l.IndicadorContatoID), Nome: l.Nome, TipoIndicador: l.TipoIndicador,
			Indicacoes: l.Indicacoes, Fecharam: l.Fecharam, Ultima: l.Ultima.Time,
		})
	}
	return r, nil
}

func indicadoresHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dias, ok := diasDaURL(r, 365)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Período inválido")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		ranking, err := QuemMaisIndica(r.Context(), b, tenant, dias)
		if err != nil {
			falhar(w, r, "quem mais indica", err)
			return
		}
		responder(w, http.StatusOK, ranking)
	}
}
