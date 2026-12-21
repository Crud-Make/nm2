// Package liquidacao faz a liquidação trabalhista: prescrição, correção, juros, INSS, IRRF e honorários (spec 094, etapa 4).
package liquidacao

import (
	"context"
	"fmt"
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Liquidar atualiza as parcelas até c.DataCalculo e desconta INSS e IRRF; mês sem índice devolve *motor.ErroDeIndices
// e opção inválida *motor.ErroDeCampo.
func Liquidar(ctx context.Context, l motor.Leitor, c verba.Contrato, ps []verba.Parcela, o Opcoes) (Resultado, error) {
	o, err := normalizar(o)
	if err != nil {
		return Resultado{}, err
	}
	if err := validarEntrada(c, ps); err != nil {
		return Resultado{}, err
	}
	ls, s, err := atualizarTodas(ctx, l, c, ps, o)
	if err != nil {
		return Resultado{}, err
	}
	r := Resultado{Avisos: []string{}}
	if bienalVencida(c) {
		r.Avisos = append(r.Avisos, fmt.Sprintf("prescrição bienal: ação ajuizada em %s, mais de 2 anos depois do fim do contrato "+
			"com o aviso projetado (%s); confira (CF art. 7º XXIX)", c.Ajuizamento.Format("02/01/2006"), fimProjetado(c).Format("02/01/2006")))
	}
	bruto := new(big.Rat)
	for _, x := range ls {
		bruto.Add(bruto, x.total)
	}
	r.Totais = Totais{Bruto: bruto, INSS: new(big.Rat), IRRF: new(big.Rat)}
	if o.DeduzirINSS {
		var aviso string
		r.INSS, aviso = descontarINSS(c, ls)
		r.Totais.INSSAplicou = aviso == ""
		r.Avisos = anexar(r.Avisos, aviso)
	}
	if o.IRRF == IRRFRRA {
		var aviso string
		r.IRRF, aviso = descontarIRRF(c, ls, o, bruto)
		r.Totais.IRRFAplicou = aviso == ""
		r.Avisos = anexar(r.Avisos, aviso)
	}
	fechar(&r, c, ls, o)
	r.Criterios = criterios(c, o, r.Totais)
	r.Indices = s.indices()
	return r, nil
}

func validarEntrada(c verba.Contrato, ps []verba.Parcela) error {
	switch {
	case c.DataCalculo.IsZero():
		return &motor.ErroDeCampo{Campo: "dataCalculo", Motivo: "informe a data do cálculo"}
	case c.Ajuizamento.IsZero():
		return &motor.ErroDeCampo{Campo: "ajuizamento", Motivo: "informe a data do ajuizamento"}
	}
	for i, p := range ps {
		if p.Valor == nil || p.Vencimento.IsZero() || len(p.Competencia) != len("aaaa-mm") {
			return &motor.ErroDeCampo{Campo: fmt.Sprintf("parcelas[%d]", i), Motivo: "parcela sem valor, vencimento ou competência aaaa-mm"}
		}
	}
	return nil
}

// atualizarTodas marca as prescritas, lê as séries do período e atualiza as demais; falta de índice volta junta.
func atualizarTodas(ctx context.Context, l motor.Leitor, c verba.Contrato, ps []verba.Parcela, o Opcoes) ([]linha, *series, error) {
	ls := make([]linha, len(ps))
	de := mesDe(c.Ajuizamento)
	for i, p := range ps {
		ls[i] = linha{p: p, fator: new(big.Rat).Set(ratUm), corrigido: new(big.Rat), juros: new(big.Rat), total: new(big.Rat),
			inss: new(big.Rat), irrf: new(big.Rat)}
		ls[i].prescrita, ls[i].motivo = prescrita(c, p, o)
		if !ls[i].prescrita {
			de = min(de, mesDe(p.Vencimento))
		}
	}
	// um mês antes: a taxa legal substituta usa SELIC e IPCA-15 do mês anterior
	s, err := carregar(ctx, l, seriesDo(o), de-1, mesDe(c.DataCalculo), o.Hoje)
	if err != nil {
		return nil, nil, fmt.Errorf("liquidar: %w", err)
	}
	k := &conta{s: s, c: c, o: o}
	for i := range ls {
		if ls[i].prescrita {
			continue
		}
		a := k.atualizar(ls[i].p)
		ls[i].fator, ls[i].corrigido, ls[i].juros = a.fator, centavos(a.corrigido), centavos(a.juros)
		ls[i].total = soma(ls[i].corrigido, ls[i].juros)
	}
	return ls, s, s.erro()
}

// seriesDo lista as séries que o regime pode usar.
func seriesDo(o Opcoes) []string {
	if o.Regime != RegimeTitulo {
		return []string{motor.SerieIPCAE, motor.SerieIPCA, motor.SerieTR, motor.SerieSELIC, motor.SerieTaxaLegal, motor.SerieIPCA15}
	}
	var out []string
	if n := serieDoIndice[o.Titulo.Correcao]; n != "" {
		out = append(out, n)
	}
	switch o.Titulo.Juros {
	case JurosSELIC:
		out = append(out, motor.SerieSELIC)
	case JurosLegal:
		out = append(out, motor.SerieSELIC, motor.SerieTaxaLegal, motor.SerieIPCA15)
	}
	return out
}

func anexar(avisos []string, a string) []string {
	if a == "" {
		return avisos
	}
	return append(avisos, a)
}
