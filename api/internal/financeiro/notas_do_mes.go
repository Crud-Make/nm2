package financeiro

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// NotaDoMes é o schema NotaDoMes: um cliente que pagou no mês e precisa de nota fiscal (Thiago, 13/12/2026).
type NotaDoMes struct {
	Contato       Contato `json:"contato"`
	TotalCentavos int64   `json:"totalCentavos"`
	Pagamentos    int32   `json:"pagamentos"`
}

// NotasDoMes lista quem pagou no mês (AAAA-MM, no fuso do escritório): todo pagante precisa de nota.
func NotasDoMes(ctx context.Context, b Banco, tenant pgtype.UUID, mes time.Time) ([]NotaDoMes, error) {
	inicio := time.Date(mes.Year(), mes.Month(), 1, 0, 0, 0, 0, fusoSP)
	linhas, err := db.New(b).NotasDoMes(ctx, db.NotasDoMesParams{
		TenantID: tenant,
		Inicio:   pgtype.Timestamptz{Time: inicio, Valid: true},
		Fim:      pgtype.Timestamptz{Time: inicio.AddDate(0, 1, 0), Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("notas do mês: %w", err)
	}
	notas := make([]NotaDoMes, len(linhas))
	for i, l := range linhas {
		notas[i] = NotaDoMes{Contato: Contato{ID: l.ContatoID.String(), Nome: l.Nome}, TotalCentavos: l.TotalCentavos, Pagamentos: l.Pagamentos}
	}
	return notas, nil
}

func notasDoMesHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mes := time.Now().In(fusoSP)
		if m := r.URL.Query().Get("mes"); m != "" {
			lido, err := time.Parse("2006-01", m)
			if err != nil {
				sessao.Problema(w, http.StatusBadRequest, "Mês inválido: use AAAA-MM")
				return
			}
			mes = lido
		}
		tenant, _ := sessao.TenantID(r.Context())
		notas, err := NotasDoMes(r.Context(), b, tenant, mes)
		if err != nil {
			falhar(w, r, "notas do mês", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": notas})
	}
}
