package calculo

import (
	"errors"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Séries de índice do Bacen da spec 035 (tabela indices_economicos); as da 094 estão em motor.
const (
	indiceINPC          = "inpc"
	indiceSELIC         = "selic"
	indicePoupanca      = "poupanca"
	indiceSalarioMinimo = "salario_minimo"
)

// seriesDoCalculo são as quatro séries da spec 035, sempre importadas.
var seriesDoCalculo = []string{indiceINPC, indiceSELIC, indicePoupanca, indiceSalarioMinimo}

func minData(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

// exato converte o numeric do Postgres (Int × 10^Exp) em racional, sem passar por float.
func exato(n pgtype.Numeric) (*big.Rat, error) {
	if !n.Valid || n.NaN || n.InfinityModifier != pgtype.Finite {
		return nil, errors.New("numeric não finito")
	}
	escala := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(n.Exp, -n.Exp))), nil)
	if n.Exp >= 0 {
		return new(big.Rat).SetInt(new(big.Int).Mul(n.Int, escala)), nil
	}
	return new(big.Rat).SetFrac(n.Int, escala), nil
}
