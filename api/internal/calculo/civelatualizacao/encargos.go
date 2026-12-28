package civelatualizacao

import (
	"fmt"
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/calendario"
)

// prazo523 são os 15 dias úteis do art. 523, caput.
const prazo523 = 15

// encargos são as custas, os honorários e o art. 523 sobre o subtotal das parcelas.
type encargos struct {
	custas      []civel.Atualizado
	totalCustas *big.Rat
	baseHon     *big.Rat
	causa       *civel.Atualizado
	honorarios  *big.Rat
	vencimento  time.Time // fim do prazo do 523; zero sem multa pedida
	aplica523   bool
	base523     *big.Rat
	foraDoPrazo *big.Rat // pagamentos depois do prazo do 523, corrigidos: não reduzem a base (§2º)
	multa       *big.Rat
	hon523      *big.Rat
	avisos      []string
}

// calcularEncargos corrige as custas desde o desembolso, aplica os honorários (CPC 85) e, com o prazo escoado, o 523.
func calcularEncargos(p pedido, tab *civel.Tabela, subtotal *big.Rat, abatidos []lancamento) (encargos, error) {
	e := encargos{totalCustas: new(big.Rat), honorarios: new(big.Rat), multa: new(big.Rat), hon523: new(big.Rat),
		base523: new(big.Rat), foraDoPrazo: new(big.Rat), baseHon: subtotal}
	for _, cu := range p.custas {
		a, err := tab.Atualizar(civel.Saldo{Descricao: "Custas de " + dataBR(cu.data), Valor: cu.valor, InicioCorrecao: cu.data}, p.final)
		if err != nil {
			return e, fmt.Errorf("custas: %w", err)
		}
		e.custas = append(e.custas, a)
		e.totalCustas.Add(e.totalCustas, a.Total)
	}
	if p.causa != nil {
		a, err := tab.Atualizar(civel.Saldo{Descricao: "Valor da causa", Valor: p.causa.valor, InicioCorrecao: p.causa.data}, p.final)
		if err != nil {
			return e, fmt.Errorf("valor da causa: %w", err)
		}
		e.causa, e.baseHon = &a, a.Total
	}
	if p.honorarios != nil {
		e.honorarios = pct(e.baseHon, p.honorarios)
	}
	if !p.multa523 {
		return e, nil
	}
	return e, e.aplicar523(p, tab, subtotal, abatidos)
}

// aplicar523: multa e honorários de 10% só depois de escoados os 15 dias úteis da intimação (CPC 523 §1º), sobre o
// débito que restou no prazo (§2º: só o pago até o vencimento reduz a base) mais custas; os honorários sucumbenciais só
// entram na base se o advogado escolher (A.8).
func (e *encargos) aplicar523(p pedido, tab *civel.Tabela, subtotal *big.Rat, abatidos []lancamento) error {
	r, err := calculo.CalcularPrazo(calculo.EntradaPrazo{Data: p.intimacao, Forma: "termo_inicial_direto", Dias: prazo523,
		EmDiasUteis: true, Beneficio: "nenhum", ProcessoEletronico: true, Calendario: calendario.Opcoes{Suspensao: true}})
	if err != nil {
		return fmt.Errorf("prazo do art. 523: %w", err)
	}
	if e.vencimento, err = time.Parse(time.DateOnly, r.Vencimento); err != nil {
		return fmt.Errorf("vencimento do art. 523: %w", err)
	}
	e.avisos = r.Avisos
	if !p.final.After(e.vencimento) {
		return nil
	}
	e.aplica523 = true
	for _, pg := range abatidos {
		if !pg.data.After(e.vencimento) {
			continue
		}
		a, err := tab.Atualizar(civel.Saldo{Descricao: "Pagamento de " + dataBR(pg.data), Valor: pg.valor, InicioCorrecao: pg.data}, p.final)
		if err != nil {
			return fmt.Errorf("pagamento fora do prazo do art. 523: %w", err)
		}
		e.foraDoPrazo.Add(e.foraDoPrazo, a.Total)
	}
	e.base523 = soma(subtotal, e.foraDoPrazo, e.totalCustas)
	if p.base523 == comHonorarios {
		e.base523.Add(e.base523, e.honorarios)
	}
	e.multa, e.hon523 = pct(e.base523, ratDez), pct(e.base523, ratDez)
	return nil
}

// total é subtotal + honorários + multa + honorários do 523 + custas.
func (e encargos) total(subtotal *big.Rat) *big.Rat {
	return soma(subtotal, e.honorarios, e.multa, e.hon523, e.totalCustas)
}
