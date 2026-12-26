package trabalhista

import (
	"slices"
	"strconv"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/jornada"
)

// lerJornada monta a entrada da jornada com os pedidos ligados; sem nenhum, a jornada não é chamada.
func (p *pedido) lerJornada() error {
	f := p.f
	p.temJornada = f.PedidoHorasExtras || f.PedidoIntervalo || f.PedidoAdicionalNoturno || f.PedidoInsalubridade ||
		f.PedidoPericulosidade
	e := &p.jornada
	var err error
	if e.ParcelasHabituais, err = lerParcelasHabituais(f); err != nil {
		return err
	}
	if err = p.lerHorasExtras(); err != nil {
		return err
	}
	if f.PedidoIntervalo {
		if e.IntervaloMinutos, err = inteiro("intervaloMinutos", f.IntervaloMinutos, true); err != nil {
			return err
		}
	}
	if f.PedidoAdicionalNoturno {
		if e.Noturno, err = opcao("noturno", f.Noturno, jornada.NoturnoUrbano, opcoesNoturno); err != nil {
			return err
		}
		if err = p.juntarHorasNoturnas(); err != nil {
			return err
		}
	}
	return p.lerAdicionais()
}

func lerParcelasHabituais(f formulario) ([]jornada.ValorDoMes, error) {
	out := make([]jornada.ValorDoMes, 0, len(f.ParcelasSalariais))
	for i, x := range f.ParcelasSalariais {
		comp, err := competencia(item("parcelasSalariais", i, "competencia"), x.Competencia)
		if err != nil {
			return nil, err
		}
		v, err := valor(item("parcelasSalariais", i, "valor"), x.Valor, true)
		if err != nil {
			return nil, err
		}
		out = append(out, jornada.ValorDoMes{Competencia: comp, Valor: v})
	}
	return out, nil
}

// lerHorasExtras lê as horas por competência ou a jornada-tipo, e os adicionais e o divisor.
func (p *pedido) lerHorasExtras() error {
	f, e := p.f, &p.jornada
	if !f.PedidoHorasExtras {
		return nil
	}
	forma, err := opcao("formaHorasExtras", f.FormaHorasExtras, porCompetencia, opcoesFormaHE)
	if err != nil {
		return err
	}
	if forma == porJornadaTipo {
		err = p.lerJornadaTipo()
	} else {
		err = p.lerHorasPorCompetencia()
	}
	if err != nil {
		return err
	}
	if e.PercentualHE50, err = valor("percentualHE50", f.PercentualHE50, false); err != nil {
		return err
	}
	if e.PercentualHE100, err = valor("percentualHE100", f.PercentualHE100, false); err != nil {
		return err
	}
	if e.Divisor, err = inteiro("divisor", f.Divisor, false); err != nil {
		return err
	}
	if e.ReflexoDSR, err = escolha("reflexoDSR", f.ReflexoDSR); err != nil {
		return err
	}
	return p.lerFeriados()
}

func (p *pedido) lerJornadaTipo() error {
	f := p.f
	intervalo, err := inteiro("jornadaIntervalo", f.JornadaIntervalo, false)
	if err != nil {
		return err
	}
	dias, err := inteiro("jornadaDiasPorSemana", f.JornadaDiasPorSemana, true)
	if err != nil {
		return err
	}
	switch {
	case f.JornadaEntrada == "":
		return erro("jornadaEntrada", "obrigatório")
	case f.JornadaSaida == "":
		return erro("jornadaSaida", "obrigatório")
	}
	p.jornada.JornadaTipo = &jornada.JornadaTipo{Entrada: f.JornadaEntrada, Saida: f.JornadaSaida,
		IntervaloMinutos: intervalo, DiasPorSemana: dias}
	return nil
}

func (p *pedido) lerHorasPorCompetencia() error {
	if len(p.f.HorasExtras) == 0 {
		return erro("horasExtras", "informe as horas de pelo menos uma competência")
	}
	for i, x := range p.f.HorasExtras {
		comp, err := competencia(item("horasExtras", i, "competencia"), x.Competencia)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(p.jornada.HorasExtras, func(h jornada.HorasDoMes) bool { return h.Competencia == comp }) {
			return erro(item("horasExtras", i, "competencia"), "competência repetida")
		}
		h := jornada.HorasDoMes{Competencia: comp}
		if h.HE50, err = valor(item("horasExtras", i, "he50"), x.HE50, false); err != nil {
			return err
		}
		if h.HE100, err = valor(item("horasExtras", i, "he100"), x.HE100, false); err != nil {
			return err
		}
		if h.HENoturnas, err = valor(item("horasExtras", i, "heNoturnas"), x.HENoturnas, false); err != nil {
			return err
		}
		p.anotarOrigem(len(p.jornada.HorasExtras), "horasExtras", i, "competencia", "he50", "he100", "heNoturnas")
		p.jornada.HorasExtras = append(p.jornada.HorasExtras, h)
	}
	return nil
}

// juntarHorasNoturnas põe as horas noturnas na linha da mesma competência (ou numa linha nova).
func (p *pedido) juntarHorasNoturnas() error {
	if len(p.f.HorasNoturnas) > 0 && p.jornada.JornadaTipo != nil {
		return erro("horasNoturnas", "com a jornada-tipo, as horas noturnas saem da própria jornada")
	}
	for i, x := range p.f.HorasNoturnas {
		comp, err := competencia(item("horasNoturnas", i, "competencia"), x.Competencia)
		if err != nil {
			return err
		}
		h, err := valor(item("horasNoturnas", i, "horas"), x.Horas, true)
		if err != nil {
			return err
		}
		j := slices.IndexFunc(p.jornada.HorasExtras, func(m jornada.HorasDoMes) bool { return m.Competencia == comp })
		if j < 0 {
			j = len(p.jornada.HorasExtras)
			p.jornada.HorasExtras = append(p.jornada.HorasExtras, jornada.HorasDoMes{Competencia: comp})
			p.anotarOrigem(j, "horasNoturnas", i, "competencia")
		}
		if p.jornada.HorasExtras[j].HorasNoturnas != nil {
			return erro(item("horasNoturnas", i, "competencia"), "competência repetida")
		}
		p.jornada.HorasExtras[j].HorasNoturnas = h
		p.origem[item("horasExtras", j, "horasNoturnas")] = item("horasNoturnas", i, "horas")
	}
	return nil
}

// anotarOrigem guarda de que linha do formulário veio cada campo da linha j da jornada.
func (p *pedido) anotarOrigem(j int, lista string, i int, campos ...string) {
	if p.origem == nil {
		p.origem = map[string]string{}
	}
	for _, c := range campos {
		destino := c
		if lista == "horasNoturnas" && c != "competencia" {
			destino = "horas"
		}
		p.origem[item("horasExtras", j, c)] = item(lista, i, destino)
	}
	p.origem["horasExtras["+strconv.Itoa(j)+"]"] = lista + "[" + strconv.Itoa(i) + "]"
}
