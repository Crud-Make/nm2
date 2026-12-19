package caco

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// LimiteVozPadraoCentavos vale para o escritório sem limite próprio (US$ 5 por dia).
const LimiteVozPadraoCentavos = 500

var fusoVoz = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("BRT", -3*60*60)
	}
	return l
}()

// bancoLimiteVoz é ligado por RotasLimiteVoz; nil (testes) não confere o limite.
var bancoLimiteVoz *pgxpool.Pool

// LimiteVoz é o gasto de voz ao vivo de hoje (São Paulo) e o limite diário, em centavos de dólar; limite 0 = sem limite.
type LimiteVoz struct {
	GastoHojeCentavos float64 `json:"gastoHojeCentavos"`
	LimiteCentavos    float64 `json:"limiteCentavos"`
}

// LerLimiteVoz lê o gasto de voz ao vivo de hoje e o limite do escritório.
func LerLimiteVoz(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) (LimiteVoz, error) {
	hoje := time.Now().In(fusoVoz).Format(time.DateOnly)
	var l LimiteVoz
	err := pool.QueryRow(ctx, `SELECT
		COALESCE((SELECT centavos FROM consumo_ia_diario WHERE tenant_id = $1 AND dia = $2::date AND funcao = 'voz_ao_vivo'), 0),
		COALESCE((SELECT limite_centavos::float8 FROM limites_voz_ia WHERE tenant_id = $1), $3)`,
		tenant, hoje, float64(LimiteVozPadraoCentavos)).Scan(&l.GastoHojeCentavos, &l.LimiteCentavos)
	if err != nil {
		return l, fmt.Errorf("ler limite de voz: %w", err)
	}
	return l, nil
}

// ErrLimiteVozInvalido vira 400.
var ErrLimiteVozInvalido = errors.New("limite de voz inválido")

// DefinirLimiteVoz grava o limite diário em dólares (0 = sem limite).
func DefinirLimiteVoz(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, dolares float64) error {
	if dolares < 0 || dolares > 10000 {
		return ErrLimiteVozInvalido
	}
	_, err := pool.Exec(ctx, `INSERT INTO limites_voz_ia (tenant_id, limite_centavos) VALUES ($1, $2)
		ON CONFLICT (tenant_id) DO UPDATE SET limite_centavos = EXCLUDED.limite_centavos`, tenant, dolares*100)
	if err != nil {
		return fmt.Errorf("gravar limite de voz: %w", err)
	}
	return nil
}

// limiteVozAtingido responde 429 quando o gasto de voz de hoje alcançou o limite; erro de leitura não bloqueia.
func limiteVozAtingido(w http.ResponseWriter, r *http.Request, tenant pgtype.UUID) bool {
	if bancoLimiteVoz == nil {
		return false
	}
	l, err := LerLimiteVoz(r.Context(), bancoLimiteVoz, tenant)
	if err != nil {
		slog.WarnContext(r.Context(), "caco.limite_voz", "tenant_id", tenant.String(), "erro", err)
		return false
	}
	if l.LimiteCentavos == 0 || l.GastoHojeCentavos < l.LimiteCentavos {
		return false
	}
	sessao.Problema(w, http.StatusTooManyRequests, "Limite diário de voz atingido")
	return true
}

// RotasLimiteVoz liga a checagem na abertura da sessão e serve GET/PUT /v1/caco/voz/limite (gestor).
func RotasLimiteVoz(val sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	bancoLimiteVoz = pool
	ler := func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		l, err := LerLimiteVoz(r.Context(), pool, quem.TenantID)
		if err != nil {
			slog.ErrorContext(r.Context(), "caco.limite_voz.ler", "erro", err)
			sessao.Problema(w, http.StatusInternalServerError, "Erro interno")
			return
		}
		responderJSON(w, http.StatusOK, l)
	}
	gravar := func(w http.ResponseWriter, r *http.Request) {
		var e struct {
			LimiteDolares *float64 `json:"limiteDolares"`
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256))
		d.DisallowUnknownFields()
		if err := d.Decode(&e); err != nil || e.LimiteDolares == nil {
			sessao.Problema(w, http.StatusBadRequest, "Corpo inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		err := DefinirLimiteVoz(r.Context(), pool, quem.TenantID, *e.LimiteDolares)
		if errors.Is(err, ErrLimiteVozInvalido) {
			sessao.Problema(w, http.StatusBadRequest, "Limite inválido")
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "caco.limite_voz.gravar", "erro", err)
			sessao.Problema(w, http.StatusInternalServerError, "Erro interno")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
	gravarProtegido := sessao.Proteger(val, sessao.Gestor, limite.Novo(30, time.Minute), gravar)
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/caco/voz/limite", Handler: sessao.Proteger(val, sessao.Gestor, limite.Novo(60, time.Minute), ler)},
		{Metodo: http.MethodPut, Caminho: "/v1/caco/voz/limite", Handler: sessao.LimitarCorpo(256, gravarProtegido)},
	}
}
