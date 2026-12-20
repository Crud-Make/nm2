// Package civel faz a correção e os juros das dívidas civis (Lei 14.905/2024, Tema 1.368), usados pelo cível e pelos alimentos.
package civel

import (
	"context"
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Regimes de correção e juros (spec 094, regra geral 3).
const (
	RegimeLegal  = "legal"  // SELIC até 29/08/2024; depois IPCA + taxa legal (padrão)
	RegimeTitulo = "titulo" // o índice e os juros fixados no título valem no período todo
)

// Criterios diz como corrigir e com que juros.
type Criterios struct {
	Regime         string
	CorrecaoAntes  string    // índice antes do termo inicial dos juros, até 29/08/2024 (inpc, ipca, ipcae)
	CorrecaoTitulo string    // com RegimeTitulo: inpc, ipca, ipcae, tr ou nenhuma
	JurosTitulo    string    // com RegimeTitulo: selic, legal, um_por_cento ou mensal
	JurosMensal    *big.Rat  // % ao mês quando JurosTitulo = mensal
	Hoje           time.Time // dia da conta: a SELIC (SGS 4390) do mês de Hoje em diante sai parcial e conta como faltando
}

// Saldo é um valor a atualizar, com os termos iniciais da correção e dos juros.
type Saldo struct {
	Descricao      string
	Valor          *big.Rat
	InicioCorrecao time.Time
	InicioJuros    time.Time
}

// Atualizado é o saldo levado até uma data: Corrigido + Juros = Total, juros simples sobre o corrigido.
type Atualizado struct {
	Saldo           Saldo
	Ate             time.Time
	Fator           *big.Rat
	Corrigido       *big.Rat
	JurosPercentual *big.Rat
	Juros           *big.Rat
	Total           *big.Rat
	Criterios       []motor.Criterio
}

// Tabela guarda as séries do período, lidas uma vez; Atualizar não faz I/O.
type Tabela struct {
	criterios Criterios
	valores   map[string]map[mes]*big.Rat
}

// Carregar lê do Leitor as séries de de até ate que os Criterios pedem; falta de mês volta *motor.ErroDeIndices.
func Carregar(ctx context.Context, l motor.Leitor, de, ate time.Time, c Criterios) (*Tabela, error) {
	c, err := normalizar(c)
	if err != nil {
		return nil, err
	}
	if err := antesDoCC("dataInicial", de); err != nil {
		return nil, err
	}
	t := &Tabela{criterios: c, valores: map[string]map[mes]*big.Rat{}}
	if !de.Before(ate) {
		return t, nil
	}
	if err := t.ler(ctx, l, pedidos(c, de, ate)); err != nil {
		return nil, err
	}
	return t, nil
}

// Atualizar leva o saldo até a data ate (correção mês cheio, juros pro rata nos meses parciais).
// Período vazio (ate no início ou antes) devolve o valor sem encargos; InicioJuros zero é saldo sem juros.
func (t *Tabela) Atualizar(s Saldo, ate time.Time) (Atualizado, error) {
	if err := validarSaldo(s); err != nil {
		return Atualizado{}, err
	}
	c := &consulta{t: t, falta: faltas{}, usou: map[string]bool{}}
	fator := t.fator(c, s, ate)
	pct := new(big.Rat)
	if !s.InicioJuros.IsZero() {
		pct = t.juros(c, intervalo{s.InicioJuros, ate})
	}
	if err := c.falta.erro(); err != nil {
		return Atualizado{}, err
	}
	corrigido := new(big.Rat).Mul(s.Valor, fator)
	juros := new(big.Rat).Mul(corrigido, pct)
	juros.Quo(juros, ratCem)
	a := Atualizado{Saldo: s, Ate: ate, Fator: fator, Corrigido: centavos(corrigido), JurosPercentual: pct,
		Juros: centavos(juros), Criterios: t.criteriosDe(c, s, ate)}
	a.Total = new(big.Rat).Add(a.Corrigido, a.Juros)
	return a, nil
}

func validarSaldo(s Saldo) error {
	switch {
	case s.Valor == nil:
		return &motor.ErroDeCampo{Campo: "valor", Motivo: "valor vazio"}
	case s.InicioCorrecao.IsZero():
		return &motor.ErroDeCampo{Campo: "inicioCorrecao", Motivo: "termo inicial da correção vazio"}
	}
	if err := antesDoCC("inicioCorrecao", s.InicioCorrecao); err != nil {
		return err
	}
	if s.InicioJuros.IsZero() {
		return nil
	}
	return antesDoCC("inicioJuros", s.InicioJuros)
}

// antesDoCC recusa o período do CC/1916: os juros de 0,5% a.m. (art. 1.062) estão marcados "conferir" (regra geral 6).
func antesDoCC(campo string, d time.Time) error {
	if d.Before(vigenciaCC) {
		return &motor.ErroDeCampo{Campo: campo, Motivo: "datas anteriores a 11/01/2003 (CC/1916) ainda não são calculadas: " +
			"a regra daquele período ainda não foi conferida na fonte oficial"}
	}
	return nil
}
