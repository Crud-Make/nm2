package jornada

import (
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func itoa64(n int64) string { return strconv.FormatInt(n, 10) }

// recorte valida um período informado e o limita ao pedido; zero vale o pedido.
func (p *pedido) recorte(chave string, per Periodo) (time.Time, time.Time, error) {
	de, ate := p.de, p.ate
	if !per.Inicio.IsZero() {
		de = dia(per.Inicio)
	}
	if !per.Fim.IsZero() {
		ate = dia(per.Fim)
	}
	if ate.Before(de) {
		return de, ate, campo(chave+".fim", "antes do início")
	}
	if de.Before(p.de) {
		de = p.de
	}
	if ate.After(p.ate) {
		ate = p.ate
	}
	if ate.Before(de) {
		return de, ate, campo(chave+".inicio", "fora do período do pedido")
	}
	return de, ate, nil
}

func (p *pedido) validarAdicionais() error {
	if err := p.validarInsalubridade(); err != nil {
		return err
	}
	if err := p.validarPericulosidade(); err != nil {
		return err
	}
	if p.insal != nil && p.peric != nil && !p.insal.ate.Before(p.peric.de) && !p.peric.ate.Before(p.insal.de) {
		return campo("periculosidade", "não cumula com a insalubridade no mesmo período (CLT 193 §2º): escolha um")
	}
	return p.salarioMinimoPresente()
}

func (p *pedido) validarInsalubridade() error {
	in := p.e.Insalubridade
	if in == nil {
		return nil
	}
	if in.Grau != 10 && in.Grau != 20 && in.Grau != 40 {
		return campo("insalubridade.grau", "use 10, 20 ou 40 (CLT 192)")
	}
	if in.Base != "" && in.Base != BaseSalarioMinimo && in.Base != BaseSalarioBase {
		return campo("insalubridade.base", "use salario_minimo ou salario_base")
	}
	de, ate, err := p.recorte("insalubridade", in.Periodo)
	if err != nil {
		return err
	}
	sm := in.Base != BaseSalarioBase
	p.insal = &adicional{de: de, ate: ate, pct: rat(int64(in.Grau)), sobreSM: sm, rubrica: "adicional_insalubridade",
		rotulo: "Adicional de insalubridade " + strconv.Itoa(in.Grau) + "%", fonte: "CLT art. 192"}
	escolha, fonte := "salário mínimo do mês", "CLT art. 192; SV 4 STF; Rcl 6.266 MC"+naoConferido
	if !sm {
		escolha, fonte = "salário-base", "trabalhista.md §8 item 10 (título ou norma)"
	}
	p.criterio("jornada.insalubridade", "Base da insalubridade", escolha, fonte, sm)
	return nil
}

func (p *pedido) validarPericulosidade() error {
	if p.e.Periculosidade == nil {
		return nil
	}
	de, ate, err := p.recorte("periculosidade", *p.e.Periculosidade)
	if err != nil {
		return err
	}
	p.peric = &adicional{de: de, ate: ate, pct: rat(30), rubrica: "adicional_periculosidade",
		rotulo: "Adicional de periculosidade 30%", fonte: "CLT art. 193 §1º; Súm. 191 TST"}
	p.criterio("jornada.periculosidade", "Periculosidade", "30% do salário-base, sem gratificações",
		"CLT art. 193 §1º; Súm. 191 TST"+naoConferido, true)
	return nil
}

// salarioMinimoPresente recusa a conta se falta o salário mínimo de um mês da insalubridade (regra geral 4).
func (p *pedido) salarioMinimoPresente() error {
	if p.insal == nil || !p.insal.sobreSM {
		return nil
	}
	var faltam []string
	for m := mesDe(p.insal.de); m <= mesDe(p.insal.ate); m++ {
		if v := p.e.SalarioMinimo[m.String()]; v == nil || v.Sign() <= 0 {
			faltam = append(faltam, m.String())
		}
	}
	if len(faltam) > 0 {
		return &motor.ErroDeIndices{Faltando: []motor.Faltando{{Serie: motor.SerieSalarioMinimo, Meses: faltam}}}
	}
	return nil
}
