package previdenciario

import (
	"math/big"
	"strconv"
	"time"
)

// validarCriterios resolve D1, D4, D5, D7, D11 e D13 para o valor escolhido ou o padrão (§6).
func validarCriterios(p *pedido, _ time.Time) error {
	pos, err := opcao("posAgosto2025", p.f.PosAgosto2025, string(PosAgoManual),
		string(PosAgoManual), string(PosAgoSELIC), string(PosAgoIPCAMais2))
	if err != nil {
		return err
	}
	p.posAgo = PosAgosto2025(pos)
	escolhas := []struct {
		campo, valor, padrao, outra string
		destino                     *bool
	}{
		{"proRataPontas", p.f.ProRataPontas, proRata, integral, &p.proRata},
		{"primeiroReajuste", p.f.PrimeiroReajuste, proRata, integral, &p.reajusteProp},
		{"jurosAntesDaCitacao", p.f.JurosAntesDaCitacao, aposCitacao, desdeCompetencia, &p.soAposCitacao},
		{"arredondamento", p.f.Arredondamento, truncar, arredondar, &p.truncar},
		{"decimoAnoFinal", p.f.DecimoAnoFinal, proporcional, soDezembro, &p.decimoProp},
	}
	for _, e := range escolhas {
		v, err := opcao(e.campo, e.valor, e.padrao, e.padrao, e.outra)
		if err != nil {
			return err
		}
		*e.destino = v == e.padrao
	}
	return nil
}

// validarJuros: D3, juros da citação (Súmula 204) ou de outra data fixada no título.
func validarJuros(p *pedido, _ time.Time) error {
	termo, err := opcao("termoInicialJuros", p.f.TermoInicialJuros, jurosDaCitacao, jurosDaCitacao, jurosDoTitulo)
	if err != nil {
		return err
	}
	if termo == jurosDoTitulo {
		if _, err := data("dataInicioJuros", p.f.DataInicioJuros, true); err != nil {
			return err
		}
		p.inicioJuros = p.f.DataInicioJuros
		return nil
	}
	if p.citacao == "" {
		return erro("dataCitacao", "obrigatória quando os juros correm da citação")
	}
	p.inicioJuros = p.citacao
	return nil
}

// validarHonorarios: D9, percentual do título sobre as vencidas até a sentença ou o acórdão (Súmula 111).
func validarHonorarios(p *pedido, _ time.Time) error {
	pct, ok := p.f.HonorariosPercentual.rat()
	switch {
	case !ok:
		return erro("honorariosPercentual", "valor inválido")
	case pct == nil:
		return nil
	case pct.Sign() <= 0 || pct.Cmp(rat(100)) > 0:
		return erro("honorariosPercentual", "entre 0 e 100")
	}
	p.honorarios = pct
	marco, err := opcao("honorariosMarco", p.f.HonorariosMarco, marcoSentenca, marcoSentenca, marcoAcordao)
	if err != nil {
		return err
	}
	campo, valor := "dataSentenca", p.f.DataSentenca
	if marco == marcoAcordao {
		campo, valor = "dataAcordao", p.f.DataAcordao
	}
	p.marco, err = data(campo, valor, true)
	return err
}

// validarRecebidos: uma linha por competência dentro do período devido, valor não negativo.
func validarRecebidos(p *pedido, _ time.Time) error {
	if len(p.f.Recebidos) > maxCompetencias {
		return erro("recebidos", "o limite é de 600 competências")
	}
	p.recebidos = map[mes]*big.Rat{}
	for i, r := range p.f.Recebidos {
		campo := func(sub string) string { return "recebidos[" + strconv.Itoa(i) + "]." + sub }
		m, ok := lerMes(r.Competencia)
		switch {
		case !ok:
			return erro(campo("competencia"), "mês inválido (AAAA-MM)")
		case m < mesDe(p.dib) || m > mesDe(p.fim):
			return erro(campo("competencia"), "fora do período devido")
		case p.recebidos[m] != nil:
			return erro(campo("competencia"), "competência repetida")
		}
		v, ok := r.Valor.rat()
		switch {
		case !ok:
			return erro(campo("valor"), "valor inválido")
		case v == nil:
			return erro(campo("valor"), "obrigatório")
		case v.Sign() < 0:
			return erro(campo("valor"), "não pode ser negativo")
		}
		p.recebidos[m] = v
	}
	return nil
}
