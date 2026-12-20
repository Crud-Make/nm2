// PROVISÓRIO: substituído por atualizacao.go na integração

// Package previdenciario calcula os atrasados do INSS da spec 094 pelo Manual CJF (Res. 990/2026).
package previdenciario

import (
	"context"
	"errors"
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Parcela é uma diferença a atualizar; o 13º tem competência "AAAA-13".
type Parcela struct {
	Competencia string
	Valor       *big.Rat
}

// Regime escolhe a tabela de correção e juros do Manual CJF.
type Regime string

// Regimes do Manual CJF 4.3.1.1 (previdenciário) e 4.2.1 (condenatórias gerais, BPC).
const (
	RegimePrevidenciario      Regime = "previdenciario"
	RegimeCondenatoriasGerais Regime = "condenatorias_gerais"
)

// PosAgosto2025 é a decisão D1.
type PosAgosto2025 string

// Opções da D1.
const (
	PosAgoManual    PosAgosto2025 = "manual"
	PosAgoSELIC     PosAgosto2025 = "selic"
	PosAgoIPCAMais2 PosAgosto2025 = "ipca_mais_2"
)

// OpcoesAtualizacao são os critérios que mudam a correção e os juros.
type OpcoesAtualizacao struct {
	Regime        Regime
	PosAgosto2025 PosAgosto2025
	Citacao       string
	DataConta     string
	SoAposCitacao bool
	Truncar       bool
}

// ParcelaAtualizada é a linha corrigida, com os juros de cada fase.
type ParcelaAtualizada struct {
	Parcela
	Coeficiente, Principal, JurosAte2021Pct, SELICPct, TaxaLegalPct, JurosAte2021, JurosSELIC, JurosTaxaLegal, Total *big.Rat
}

// Atualizar é falso até a integração: devolve o valor nominal como total.
func Atualizar(_ context.Context, _ motor.Leitor, ps []Parcela, o OpcoesAtualizacao) ([]ParcelaAtualizada, []motor.Indice, error) {
	if o.Regime == "" {
		return nil, nil, errors.New("regime vazio")
	}
	out := make([]ParcelaAtualizada, 0, len(ps))
	for _, p := range ps {
		z := new(big.Rat)
		out = append(out, ParcelaAtualizada{Parcela: p, Coeficiente: big.NewRat(1, 1), Principal: p.Valor,
			JurosAte2021Pct: z, SELICPct: z, TaxaLegalPct: z, JurosAte2021: z, JurosSELIC: z, JurosTaxaLegal: z, Total: p.Valor})
	}
	return out, nil, nil
}
