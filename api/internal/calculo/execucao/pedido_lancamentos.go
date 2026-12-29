package execucao

import (
	"fmt"
	"slices"
	"time"
)

func lista(nome string, n int) error {
	if n > maxLancamentos {
		return erro(nome, fmt.Sprintf("até %d lançamentos", maxLancamentos))
	}
	return nil
}

func (p *pedido) lerDetracoes() error {
	if err := lista("detracoes", len(p.f.Detracoes)); err != nil {
		return err
	}
	for i, d := range p.f.Detracoes {
		campo := func(k string) string { return fmt.Sprintf("detracoes[%d].%s", i, k) }
		de, err := data(campo("de"), d.De, true)
		if err != nil {
			return err
		}
		ate, err := data(campo("ate"), d.Ate, true)
		if err != nil {
			return err
		}
		if ate.Before(de) {
			return erro(campo("ate"), "fim antes do início")
		}
		if !ate.Before(p.inicio) {
			return erro(campo("ate"), "a detração termina antes do início do cumprimento")
		}
		p.detracoes = append(p.detracoes, periodo{de: de, ate: ate, outroProcesso: d.OutroProcesso})
	}
	return nil
}

func (p *pedido) lerRemicoes() error {
	if err := lista("remicoes", len(p.f.Remicoes)); err != nil {
		return err
	}
	for i, r := range p.f.Remicoes {
		campo := func(k string) string { return fmt.Sprintf("remicoes[%d].%s", i, k) }
		tipo, err := opcao(campo("tipo"), r.Tipo, remicaoDias, remicaoDias, remicaoTrabalho, remicaoEstudo, remicaoLeitura)
		if err != nil {
			return err
		}
		qtd, err := inteiro(campo("quantidade"), r.Quantidade)
		if err != nil {
			return err
		}
		if qtd == 0 {
			return erro(campo("quantidade"), "obrigatório")
		}
		if tipo == remicaoLeitura && qtd > 12 {
			return erro(campo("quantidade"), "até 12 obras por período de 12 meses (Res. CNJ 391/2021)")
		}
		d, err := data(campo("data"), r.Data, false)
		if err != nil {
			return err
		}
		if d.After(p.hoje) || (!d.IsZero() && d.Before(p.inicio)) {
			return erro(campo("data"), "fora do cumprimento")
		}
		p.remicoes = append(p.remicoes, remicao{tipo: tipo, qtd: qtd, data: d})
	}
	slices.SortStableFunc(p.remicoes, func(a, b remicao) int { return a.data.Compare(b.data) })
	return nil
}

func (p *pedido) lerFaltas() error {
	if err := lista("faltasGraves", len(p.f.FaltasGraves)); err != nil {
		return err
	}
	for i, x := range p.f.FaltasGraves {
		campo := func(k string) string { return fmt.Sprintf("faltasGraves[%d].%s", i, k) }
		d, err := data(campo("data"), x.Data, true)
		if err != nil {
			return err
		}
		if d.Before(p.inicio) {
			return erro(campo("data"), "falta antes do início do cumprimento")
		}
		perda, err := opcao(campo("perdaRemicao"), x.PerdaRemicao, perdaUmTerco, perdaUmTerco, perdaNenhuma, perdaInformada)
		if err != nil {
			return err
		}
		dias, err := inteiro(campo("diasPerdidos"), x.DiasPerdidos)
		if err != nil {
			return err
		}
		p.faltas = append(p.faltas, falta{ordem: i, data: d, perda: perda, dias: dias})
	}
	slices.SortStableFunc(p.faltas, func(a, b falta) int { return a.data.Compare(b.data) })
	return nil
}

func (p *pedido) lerFugas() error {
	if err := lista("fugas", len(p.f.Fugas)); err != nil {
		return err
	}
	for i, x := range p.f.Fugas {
		campo := func(k string) string { return fmt.Sprintf("fugas[%d].%s", i, k) }
		ev, err := p.dataNoCumprimento(campo("evasao"), x.Evasao)
		if err != nil {
			return err
		}
		rec, err := p.dataNoCumprimento(campo("recaptura"), x.Recaptura)
		if err != nil {
			return err
		}
		if !rec.After(ev) {
			return erro(campo("recaptura"), "recaptura depois da evasão")
		}
		p.fugas = append(p.fugas, periodo{de: ev, ate: rec})
	}
	slices.SortFunc(p.fugas, func(a, b periodo) int { return a.de.Compare(b.de) })
	for i := 1; i < len(p.fugas); i++ {
		if p.fugas[i].de.Before(p.fugas[i-1].ate) {
			return erro("fugas", "períodos de fuga sobrepostos")
		}
	}
	return nil
}

func (p *pedido) lerProgressoes() error {
	if len(p.f.Progressoes) > progressoesDoRegime(p.regime) {
		return erro("progressoes", "mais progressões do que o regime inicial permite")
	}
	for i, x := range p.f.Progressoes {
		d, err := p.dataNoCumprimento(fmt.Sprintf("progressoes[%d].data", i), x.Data)
		if err != nil {
			return err
		}
		if i > 0 && !d.After(p.progressoes[i-1]) {
			return erro(fmt.Sprintf("progressoes[%d].data", i), "progressões em ordem de data")
		}
		p.progressoes = append(p.progressoes, d)
	}
	return nil
}

// dataNoCumprimento é uma data obrigatória entre o início do cumprimento e hoje.
func (p *pedido) dataNoCumprimento(campo, s string) (time.Time, error) {
	d, err := data(campo, s, true)
	if err != nil {
		return d, err
	}
	if d.Before(p.inicio) || d.After(p.hoje) {
		return d, erro(campo, "data fora do cumprimento (entre o início e hoje)")
	}
	return d, nil
}

// progressoesDoRegime: fechado → semiaberto → aberto, sem saltos (Súmula 491 STJ).
func progressoesDoRegime(regime string) int {
	return map[string]int{regimeFechado: 2, regimeSemiaberto: 1, regimeAberto: 0}[regime]
}
