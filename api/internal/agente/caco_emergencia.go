package agente

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// TextoCacoSuspenso é o que o chat do Caco responde enquanto a administração o mantém suspenso (spec 092).
const TextoCacoSuspenso = "Caco suspenso pela administração"

// CacoSuspenso diz se a administração suspendeu o Caco no tenant (interrupção de emergência, spec 092).
func CacoSuspenso(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) (bool, error) {
	c, err := db.New(pool).LerCacoConfig(ctx, tenant)
	if err != nil {
		return false, fmt.Errorf("ler suspensao do caco: %w", err)
	}
	return c.Suspenso, nil
}

// CacoTetoNivel devolve o teto de autonomia do Caco no tenant (1 a 4; sem config, 2).
func CacoTetoNivel(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) (int16, error) {
	c, err := db.New(pool).LerCacoConfig(ctx, tenant)
	if err != nil {
		return 0, fmt.Errorf("ler teto do caco: %w", err)
	}
	return c.TetoNivel, nil
}

// RotasCacoEmergencia são POST /v1/caco/suspender e POST /v1/caco/retomar, só admin, 10/min (spec 092).
func RotasCacoEmergencia(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	p := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.LimitarCorpo(1<<10, sessao.Proteger(v, sessao.Admin, limite.Novo(10, time.Minute), h))
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/caco/suspender", Handler: p(cacoSuspender(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/caco/retomar", Handler: p(cacoRetomar(pool))},
	}
}

func cacoSuspender(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		if err := db.New(pool).SuspenderCaco(r.Context(), db.SuspenderCacoParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID}); err != nil {
			falhar(w, r, "suspender caco", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func cacoRetomar(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Motivo string `json:"motivo"`
		}
		if !lerCorpo(w, r, 1<<10, &c) {
			return
		}
		c.Motivo = strings.TrimSpace(c.Motivo)
		if c.Motivo == "" || len([]rune(c.Motivo)) > 500 {
			sessao.Problema(w, http.StatusBadRequest, "motivo obrigatorio")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := db.New(pool).RetomarCaco(r.Context(), db.RetomarCacoParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID,
			Motivo: pgtype.Text{String: c.Motivo, Valid: true}}); err != nil {
			falhar(w, r, "retomar caco", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// TenantsDoCacoAtivo são os tenants com o Caco ligado e não suspenso (job do Bom dia, spec 093).
func TenantsDoCacoAtivo(ctx context.Context, pool *pgxpool.Pool) ([]pgtype.UUID, error) {
	ts, err := db.New(pool).ListarTenantsCacoLigado(ctx)
	if err != nil {
		return nil, fmt.Errorf("tenants do caco ativo: %w", err)
	}
	out := make([]pgtype.UUID, len(ts))
	for i, t := range ts {
		out[i] = t.TenantID
	}
	return out, nil
}
