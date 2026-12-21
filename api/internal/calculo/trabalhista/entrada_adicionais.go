package trabalhista

import (
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/jornada"
)

func (p *pedido) lerFeriados() error {
	for i, x := range p.f.FeriadosMunicipais {
		d, err := data(item("feriadosMunicipais", i, "data"), x.Data, true)
		if err != nil {
			return err
		}
		p.jornada.FeriadosLocais = append(p.jornada.FeriadosLocais, d)
	}
	return nil
}

// lerAdicionais lê insalubridade e periculosidade; a cumulação no mesmo período a jornada recusa (CLT 193 §2º).
func (p *pedido) lerAdicionais() error {
	f := p.f
	if f.PedidoInsalubridade {
		grau, err := opcao("grauInsalubridade", f.GrauInsalubridade, "", opcoesGrau)
		if err != nil {
			return err
		}
		if grau == "" {
			return erro("grauInsalubridade", "obrigatório")
		}
		base, err := escolha("baseInsalubridade", f.BaseInsalubridade)
		if err != nil {
			return err
		}
		periodo, err := p.periodo("inicioInsalubridade", f.InicioInsalubridade, "fimInsalubridade", f.FimInsalubridade)
		if err != nil {
			return err
		}
		g, _ := strconv.Atoi(grau)
		p.jornada.Insalubridade = &jornada.Insalubridade{Grau: g, Periodo: periodo, Base: base}
	}
	if !f.PedidoPericulosidade {
		return nil
	}
	periodo, err := p.periodo("inicioPericulosidade", f.InicioPericulosidade, "fimPericulosidade", f.FimPericulosidade)
	p.jornada.Periculosidade = &periodo
	return err
}

// periodo lê início e fim de um adicional, dentro do contrato; vazio vale a admissão ou a dispensa.
func (p *pedido) periodo(campoInicio, inicio, campoFim, fim string) (jornada.Periodo, error) {
	var out jornada.Periodo
	var err error
	if out.Inicio, err = data(campoInicio, inicio, false); err != nil {
		return out, err
	}
	if out.Fim, err = data(campoFim, fim, false); err != nil {
		return out, err
	}
	c := p.contrato
	fora := func(d time.Time) bool { return !d.IsZero() && (d.Before(c.Admissao) || d.After(c.Dispensa)) }
	switch {
	case fora(out.Inicio):
		return out, erro(campoInicio, "fora do contrato")
	case fora(out.Fim):
		return out, erro(campoFim, "fora do contrato")
	case !out.Inicio.IsZero() && !out.Fim.IsZero() && out.Fim.Before(out.Inicio):
		return out, erro(campoFim, "fim antes do início")
	}
	return out, nil
}
