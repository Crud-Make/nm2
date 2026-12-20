package civel

import (
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Valores das opções dos critérios (chaves do formulário: regime, correcaoAntes, correcaoTitulo, jurosTitulo).
const (
	jurosSELIC      = "selic"
	jurosLegal      = "legal"
	jurosUmPorCento = "um_por_cento"
	jurosMensal     = "mensal"
	semCorrecao     = "nenhuma"
)

// serieDoIndice liga a opção de índice à série; nenhuma não lê série.
var serieDoIndice = map[string]string{
	"inpc": motor.SerieINPC, "ipca": motor.SerieIPCA, "ipcae": motor.SerieIPCAE, "tr": motor.SerieTR, semCorrecao: "",
}

// normalizar põe os padrões (regime legal, INPC antes dos juros) e recusa opção desconhecida.
func normalizar(c Criterios) (Criterios, error) {
	if c.Regime == "" {
		c.Regime = RegimeLegal
	}
	if c.CorrecaoAntes == "" {
		c.CorrecaoAntes = "inpc"
	}
	switch {
	case c.Regime != RegimeLegal && c.Regime != RegimeTitulo:
		return c, &motor.ErroDeCampo{Campo: "regime", Motivo: "regime desconhecido: " + c.Regime}
	case serieDoIndice[c.CorrecaoAntes] == "":
		return c, &motor.ErroDeCampo{Campo: "correcaoAntes", Motivo: "índice inválido: " + c.CorrecaoAntes}
	case c.Regime == RegimeLegal:
		return c, nil
	}
	if _, ok := serieDoIndice[c.CorrecaoTitulo]; !ok || c.CorrecaoTitulo == "" {
		return c, &motor.ErroDeCampo{Campo: "correcaoTitulo", Motivo: "índice do título inválido: " + c.CorrecaoTitulo}
	}
	switch c.JurosTitulo {
	case jurosSELIC, jurosLegal, jurosUmPorCento:
		return c, nil
	case jurosMensal:
		if c.JurosMensal == nil || c.JurosMensal.Sign() < 0 {
			return c, &motor.ErroDeCampo{Campo: "jurosMensal", Motivo: "informe a taxa mensal do título, em % (≥ 0)"}
		}
		return c, nil
	}
	return c, &motor.ErroDeCampo{Campo: "jurosTitulo", Motivo: "juros do título inválidos: " + c.JurosTitulo}
}

// pedidos são os trechos de cada série que a conta de de até ate pode usar.
func pedidos(c Criterios, de, ate time.Time) []pedido {
	var out []pedido
	ultimoCorr := mesDe(ate) - 1
	if c.Regime == RegimeTitulo {
		out = juntar(out, serieDoIndice[c.CorrecaoTitulo], mesDe(de), ultimoCorr)
	} else {
		// o índice antes dos juros só vale se o saldo tiver correção antes dos juros: falta só acusada no Atualizar
		if ps := juntar(nil, serieDoIndice[c.CorrecaoAntes], mesDe(de), min(ultimoCorr, mesIPCA-1)); len(ps) > 0 {
			ps[0].opcional = true
			out = append(out, ps[0])
		}
		out = juntar(out, motor.SerieIPCA, max(mesDe(de), mesIPCA), ultimoCorr)
	}
	todo := intervalo{de, ate}
	switch {
	case c.Regime == RegimeLegal || c.JurosTitulo == jurosLegal:
		pre, pos := todo.corte(vigenciaLei)
		out = juntarDias(out, motor.SerieSELIC, pre)
		out = juntarDias(out, motor.SerieTaxaLegal, pos)
	case c.JurosTitulo == jurosSELIC:
		out = juntarDias(out, motor.SerieSELIC, todo)
	}
	return out
}

func juntar(ps []pedido, serie string, de, ate mes) []pedido {
	if serie == "" || de > ate {
		return ps
	}
	return append(ps, pedido{serie: serie, de: de, ate: ate})
}

func juntarDias(ps []pedido, serie string, i intervalo) []pedido {
	de, ate, ok := i.meses()
	if !ok {
		return ps
	}
	return juntar(ps, serie, de, ate)
}
