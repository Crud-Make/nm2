// Package previdenciario calcula os atrasados do INSS da spec 094 pelo Manual CJF (Res. 990/2026).
package previdenciario

import (
	"context"
	"fmt"
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Parcela: Competencia "AAAA-MM" (o 13º é "AAAA-13" e corrige como dezembro); Valor é a diferença já descontada, exata.
type Parcela struct {
	Competencia string
	Valor       *big.Rat
}

// Regime escolhe os índices e a taxa legal (Manual 4.2 ou 4.3).
type Regime string

// Regimes de atualização.
const (
	// RegimePrevidenciario: INPC; juros pela taxa legal com dedução do INPC desde set./2025 (Manual 4.3).
	RegimePrevidenciario Regime = "previdenciario"
	// RegimeCondenatoriasGerais: IPCA-E até nov./2021, IPCA-15 + taxa legal SGS 29543 desde set./2025; BPC/LOAS e o
	// exemplo do Manual (4.2.1).
	RegimeCondenatoriasGerais Regime = "condenatorias_gerais"
)

// PosAgosto2025 é a decisão D1: o regime depois da última SELIC (ago./2025).
type PosAgosto2025 string

// Opções da D1.
const (
	// PosAgoManual é o padrão D1(a): índice do regime + taxa legal.
	PosAgoManual PosAgosto2025 = "manual"
	// PosAgoSELIC é a D1(b): a SELIC continua somada até o mês anterior ao da conta.
	PosAgoSELIC PosAgosto2025 = "selic"
	// PosAgoIPCAMais2 é a D1(c): IPCA + 2% a.a. simples, limitado à SELIC do mesmo período (EC 136/2025).
	PosAgoIPCAMais2 PosAgosto2025 = "ipca_mais_2"
)

// OpcoesAtualizacao são os critérios da conta.
type OpcoesAtualizacao struct {
	Regime        Regime
	PosAgosto2025 PosAgosto2025 // "" vale PosAgoManual
	Citacao       string        // "AAAA-MM"; "" = sem juros (Súmula 204)
	DataConta     string        // "AAAA-MM", mês da conta
	SoAposCitacao bool          // D7: SELIC/taxa legal em parcela anterior à citação só após a citação (padrão true)
	Truncar       bool          // D11: true = truncar como o Manual (padrão); false = meio para cima
}

// ParcelaAtualizada é a linha do cálculo resumido do Manual (4.2.1, Nota 6, colunas A a L).
type ParcelaAtualizada struct {
	Parcela
	Coeficiente                                     *big.Rat // B do Manual
	Principal                                       *big.Rat // C = A×B
	JurosAte2021Pct, SELICPct, TaxaLegalPct         *big.Rat // D, E, F em %
	JurosAte2021, JurosSELIC, JurosTaxaLegal, Total *big.Rat // G, H, I e C+G+H+I, em reais
}

// conta são as opções já lidas.
type conta struct {
	o        OpcoesAtualizacao
	x        int
	citacao  int
	comJuros bool
}

// Atualizar corrige e aplica juros a cada parcela até o mês da conta. Lê as séries de uma vez: mês sem índice volta
// como *motor.ErroDeIndices com todos os meses que faltam; opção inválida, como *motor.ErroDeCampo.
func Atualizar(ctx context.Context, l motor.Leitor, ps []Parcela, o OpcoesAtualizacao) ([]ParcelaAtualizada, []motor.Indice, error) {
	c, err := lerOpcoes(o)
	if err != nil {
		return nil, nil, err
	}
	meses, err := c.lerParcelas(ps)
	if err != nil {
		return nil, nil, err
	}
	t := novaTabelaSeries()
	if _, err := c.atualizarTodas(t, ps, meses); err != nil {
		return nil, nil, err
	}
	if err := t.carregar(ctx, l); err != nil {
		return nil, nil, err
	}
	out, err := c.atualizarTodas(t, ps, meses)
	if err != nil {
		return nil, nil, err
	}
	return out, t.indices(), nil
}

func lerOpcoes(o OpcoesAtualizacao) (conta, error) {
	if o.Regime != RegimePrevidenciario && o.Regime != RegimeCondenatoriasGerais {
		return conta{}, &motor.ErroDeCampo{Campo: "regime", Motivo: "use previdenciario ou condenatorias_gerais"}
	}
	switch o.PosAgosto2025 {
	case "":
		o.PosAgosto2025 = PosAgoManual
	case PosAgoManual, PosAgoSELIC, PosAgoIPCAMais2:
	default:
		return conta{}, &motor.ErroDeCampo{Campo: "posAgosto2025", Motivo: "use manual, selic ou ipca_mais_2"}
	}
	x, err := lerMesConta(o.DataConta, false)
	if err != nil {
		return conta{}, &motor.ErroDeCampo{Campo: "dataConta", Motivo: err.Error()}
	}
	c := conta{o: o, x: x, citacao: semCitacaoMes}
	if o.Citacao != "" {
		if c.citacao, err = lerMesConta(o.Citacao, false); err != nil {
			return conta{}, &motor.ErroDeCampo{Campo: "citacao", Motivo: err.Error()}
		}
		c.comJuros = true
	}
	return c, nil
}

func (c conta) lerParcelas(ps []Parcela) ([]int, error) {
	meses := make([]int, len(ps))
	for i, p := range ps {
		campo := fmt.Sprintf("parcelas[%d]", i)
		m, err := lerMesConta(p.Competencia, true)
		switch {
		case err != nil:
			return nil, &motor.ErroDeCampo{Campo: campo + ".competencia", Motivo: err.Error()}
		case m < mSet2006:
			return nil, &motor.ErroDeCampo{Campo: campo + ".competencia", Motivo: "competência antes de set./2006 fora da v1 (índices antigos do Manual 4.3.1.1)"}
		case m > c.x:
			return nil, &motor.ErroDeCampo{Campo: campo + ".competencia", Motivo: "competência depois do mês da conta"}
		case p.Valor == nil || p.Valor.Sign() < 0:
			return nil, &motor.ErroDeCampo{Campo: campo + ".valor", Motivo: "valor ausente ou negativo"}
		}
		meses[i] = m
	}
	return meses, nil
}

func (c conta) atualizarTodas(t *tabelaSeries, ps []Parcela, meses []int) ([]ParcelaAtualizada, error) {
	out := make([]ParcelaAtualizada, len(ps))
	for i, p := range ps {
		a, err := c.atualizar(t, p, meses[i])
		if err != nil {
			return nil, err
		}
		out[i] = a
	}
	return out, nil
}
