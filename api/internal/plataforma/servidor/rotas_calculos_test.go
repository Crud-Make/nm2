package servidor

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Cálculos da spec 094: sem motor, sem gerador de verdade e sem pasta; o gate cobra 401, 413, 429 e o 404 entre
// tenants (o cálculo do B é lido antes do formato e do corpo).
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return calculo.RotasCalculos(b.usuarios.Validador(), calculo.NovoServico(b.pool, nil, geradorDoGate{}, anexadorDoGate{}))
	})
	for _, c := range []string{"", "/arquivo", "/anexar"} {
		fabricas["/v1/calculos/{id}"+c] = calculoDoB
	}
}

type geradorDoGate struct{}

func (geradorDoGate) Gerar(context.Context, pgtype.UUID, string, motor.Calculo) ([]byte, string, error) {
	return nil, "", motor.ErrPDFIndisponivel
}

type anexadorDoGate struct{}

func (anexadorDoGate) Anexar(context.Context, sessao.Identidade, pgtype.UUID, pgtype.UUID, string, string, []byte, pgtype.UUID) (pgtype.UUID, error) {
	return pgtype.UUID{}, motor.ErrSemVinculo
}

func calculoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tenantDoBSQL+`INSERT INTO calculos (tenant_id, tipo, versao_regras, formulario, resultado, origem)
		SELECT id, 'previdenciario_atrasados', '2026-12-20', '{}', '{}', 'tela' FROM t RETURNING id`)
}
