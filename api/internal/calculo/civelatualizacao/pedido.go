package civelatualizacao

import (
	"fmt"
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
)

// vigenciaCC é o início do CC/2002 (art. 2.044); antes disso a conta ainda não é feita (regra geral 6).
var vigenciaCC = time.Date(2003, 1, 11, 0, 0, 0, 0, time.UTC)

// parcela é uma verba da condenação com os termos iniciais já escolhidos.
type parcela struct {
	numero         int
	descricao      string
	valor          *big.Rat
	dataBase       time.Time
	inicioCorrecao time.Time
	inicioJuros    time.Time
	correcaoTitulo bool // termo da correção digitado (por força do título)
	jurosDoTitulo  bool // termo dos juros digitado
}

// lancamento é um pagamento ou uma custa.
type lancamento struct {
	data  time.Time
	valor *big.Rat
}

// pedido é o formulário validado.
type pedido struct {
	f          formulario
	natureza   string
	citacao    time.Time
	final      time.Time
	parcelas   []parcela
	pagamentos []lancamento
	imputacao  string
	custas     []lancamento
	honorarios *big.Rat // % ou nil
	baseHon    string
	causa      *lancamento
	multa523   bool
	intimacao  time.Time
	base523    string
	criterios  civel.Criterios
}

// validar confere o formulário e escolhe os termos iniciais; qualquer erro é 422 com o campo (cenário 4).
func validar(f formulario, hoje time.Time) (pedido, error) {
	p := pedido{f: f}
	var err error
	if p.natureza, err = opcao("natureza", f.Natureza, "", contratualLiquida, contratualIliquida, extracontratual,
		danoMoral, tituloExtrajudicial); err != nil {
		return p, err
	}
	if p.natureza == "" {
		return p, erro("natureza", "obrigatório")
	}
	if p.final, err = dataNoPeriodo("dataFinal", f.DataFinal, time.Time{}); err != nil {
		return p, err
	}
	if p.final.IsZero() {
		return p, erro("dataFinal", "obrigatório")
	}
	if p.citacao, err = dataNoPeriodo("dataCitacao", f.DataCitacao, p.final); err != nil {
		return p, err
	}
	for _, passo := range []func(*pedido) error{validarParcelas, validarLancamentos, validarHonorarios, validar523} {
		if err := passo(&p); err != nil {
			return p, err
		}
	}
	p.criterios, err = criteriosDe(f, hoje)
	return p, err
}

// dataNoPeriodo lê a data e recusa as anteriores a 11/01/2003 e as posteriores à data do cálculo (ate zero: sem teto).
func dataNoPeriodo(campo, s string, ate time.Time) (time.Time, error) {
	d, err := dataEm(campo, s)
	switch {
	case err != nil || d.IsZero():
		return d, err
	case d.Before(vigenciaCC):
		return d, erro(campo, "datas anteriores a 11/01/2003 (CC/1916) ainda não são calculadas")
	case !ate.IsZero() && d.After(ate):
		return d, erro(campo, "data depois da data do cálculo ("+ate.Format("02/01/2006")+")")
	}
	return d, nil
}

func criteriosDe(f formulario, hoje time.Time) (civel.Criterios, error) {
	c := civel.Criterios{Regime: f.Regime, CorrecaoAntes: f.CorrecaoAntes, CorrecaoTitulo: f.CorrecaoTitulo,
		JurosTitulo: f.JurosTitulo, Hoje: hoje}
	if c.Regime == civel.RegimeTitulo && c.CorrecaoTitulo == "" {
		c.CorrecaoTitulo = "inpc"
	}
	if c.Regime == civel.RegimeTitulo && c.JurosTitulo == "" {
		c.JurosTitulo = "legal"
	}
	m, err := valorEm("jurosMensal", f.JurosMensal)
	if err != nil {
		return c, fmt.Errorf("juros do título: %w", err)
	}
	c.JurosMensal = m
	return c, nil
}
