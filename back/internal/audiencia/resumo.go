package audiencia

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// fuso do "hoje": tenants ainda não guarda fuso; os escritórios de hoje são de Brasília, sem horário de verão desde 2019.
var fuso = time.FixedZone("BRT", -3*60*60)

// Resumo são os números do topo (cenário 10).
type Resumo struct {
	Hoje                    int `json:"hoje"`
	Proximas                int `json:"proximas"`
	EmPreparacao            int `json:"emPreparacao"`
	ComPendencias           int `json:"comPendencias"`
	SemClienteConfirmado    int `json:"semClienteConfirmado"`
	ComTestemunhasPendentes int `json:"comTestemunhasPendentes"`
	PreparacaoConcluida     int `json:"preparacaoConcluida"`
}

// Resumir conta as agendadas de hoje (no fuso do escritório) e as de agora em diante numa consulta só.
func Resumir(ctx context.Context, b Banco, tenantID pgtype.UUID, agora time.Time) (Resumo, error) {
	local := agora.In(fuso)
	inicio := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, fuso)
	linhas, err := db.New(b).LinhasDoResumo(ctx, db.LinhasDoResumoParams{
		TenantID: tenantID, Desde: pgtype.Timestamptz{Time: inicio, Valid: true},
	})
	if err != nil {
		return Resumo{}, fmt.Errorf("resumo das audiências: %w", err)
	}
	var r Resumo
	amanha := inicio.AddDate(0, 0, 1)
	for _, l := range linhas {
		if l.DataHora.Time.Before(amanha) {
			r.Hoje++
		}
		if l.DataHora.Time.Before(agora) {
			continue
		}
		r.contar(l, agora)
	}
	return r, nil
}

func (r *Resumo) contar(l db.LinhasDoResumoRow, agora time.Time) {
	pct := preparo(l.TotalItens, l.ItensFeitos)
	r.Proximas++
	switch semaforo("agendada", l.DataHora.Time, agora, pct, l.TestemunhasPendentes).Cor {
	case "azul", "amarelo", "laranja":
		r.EmPreparacao++
	}
	if pct < 100 {
		r.ComPendencias++
	}
	if l.ClienteCientePendente {
		r.SemClienteConfirmado++
	}
	if l.TestemunhasPendentes > 0 {
		r.ComTestemunhasPendentes++
	}
	if pct == 100 && l.TestemunhasPendentes == 0 {
		r.PreparacaoConcluida++
	}
}

func resumoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		res, err := Resumir(r.Context(), b, tenant, time.Now())
		if err != nil {
			falhar(w, r, "resumo das audiências", err)
			return
		}
		responder(w, http.StatusOK, res)
	}
}
