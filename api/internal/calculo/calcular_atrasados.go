package calculo

import (
	"fmt"
	"math/big"
	"time"
)

var nomeDoMes = [...]string{"Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho", "Julho", "Agosto", "Setembro",
	"Outubro", "Novembro", "Dezembro"}

// CalcularAtrasados monta a planilha de atrasados (spec 035, A1-A16). Função pura: mesma entrada e mesmos índices,
// mesmo resultado. Mês sem índice devolve *ErroDeIndices com todos os que faltam.
func CalcularAtrasados(e EntradaAtrasados, s Series) (ResultadoAtrasados, error) {
	if err := validarAtrasados(e); err != nil {
		return ResultadoAtrasados{}, err
	}
	c := novaConta(e, s)
	corte := e.DataAjuizamento.AddDate(-5, 0, 0)
	valores := c.valoresMensais()
	parcelas := make([]Parcela, 0, len(valores)+len(valores)/12+1)
	for m := competenciaDe(e.DIB); m <= competenciaDe(e.DataFinal); m++ {
		valor := centavos(valores[m-competenciaDe(e.DIB)])
		desc := fmt.Sprintf("%s/%d", nomeDoMes[m.mesDoAno()-1], m.ano())
		parcelas = append(parcelas, c.parcela(m.String(), desc, valor, (m+1).primeiroDia(), corte))
		if e.IncluirDecimoTerceiro && m.mesDoAno() == time.December {
			parcelas = append(parcelas, c.decimoTerceiro(m, valor, corte))
		}
	}
	if err := c.erroDeIndices(); err != nil {
		return ResultadoAtrasados{}, err
	}
	minimo, err := salarioMinimo(e, s)
	if err != nil {
		return ResultadoAtrasados{}, err
	}
	return c.fechar(parcelas, minimo), nil
}

// parcela corrige a linha; vencida antes de ajuizamento − 5 anos sai zerada e marcada (A6).
func (c *conta) parcela(comp, desc string, valor int64, venc, corte time.Time) Parcela {
	p := Parcela{Competencia: comp, Descricao: desc, ValorOriginalCentavos: valor, ValorAtualizadoCentavos: valor}
	if venc.Before(corte) {
		p.Prescrita = true
		return p
	}
	p.CorrecaoCentavos, p.JurosCentavos = c.corrigir(valor, venc)
	p.ValorAtualizadoCentavos = valor + p.CorrecaoCentavos + p.JurosCentavos
	return p
}

// decimoTerceiro vence em 20/12; no ano da DIB vale os meses de benefício do ano, sem olhar o dia (A7).
func (c *conta) decimoTerceiro(dez competencia, valorDeDezembro int64, corte time.Time) Parcela {
	avos := 12
	if dez.ano() == c.e.DIB.Year() {
		avos = 13 - int(c.e.DIB.Month())
	}
	desc := fmt.Sprintf("13º de %d", dez.ano())
	if avos < 12 {
		desc += fmt.Sprintf(" (%d/12)", avos)
	}
	valor := centavos(big.NewRat(valorDeDezembro*int64(avos), 12))
	venc := time.Date(dez.ano(), time.December, 20, 0, 0, 0, 0, time.UTC)
	return c.parcela(fmt.Sprintf("%d-13", dez.ano()), desc, valor, venc, corte)
}

// valoresMensais é o valor de cada competência desde a DIB, sem arredondar: o reajuste de janeiro acumula sobre o
// valor cheio e só a linha arredonda (A2, A4).
func (c *conta) valoresMensais() []*big.Rat {
	ini, fim := competenciaDe(c.e.DIB), competenciaDe(c.e.DataFinal)
	valores := make([]*big.Rat, 0, fim-ini+1)
	atual := rat(c.e.RMICentavos)
	for m := ini; m <= fim; m++ {
		if m != ini && m.mesDoAno() == time.January {
			atual = produto(atual, c.reajuste(m.ano()))
		}
		valores = append(valores, atual)
	}
	return valores
}

// reajuste de janeiro do ano: INPC acumulado de jan a dez do ano anterior (Lei 8.213/91, art. 41-A); no piso, a razão
// entre o salário mínimo de janeiro do ano e o do ano anterior (A3, spec 035, item 6).
func (c *conta) reajuste(ano int) *big.Rat {
	janeiro := competenciaDe(time.Date(ano, time.January, 1, 0, 0, 0, 0, time.UTC))
	if c.e.NoSalarioMinimo {
		anterior := c.indice(indiceSalarioMinimo, janeiro-12)
		atual := c.indice(indiceSalarioMinimo, janeiro)
		if anterior.Sign() == 0 {
			return rat(1) // o mês faltante já foi anotado e vira 422
		}
		return new(big.Rat).Quo(atual, anterior)
	}
	return c.fator(indiceINPC, janeiro-13, janeiro-1)
}
