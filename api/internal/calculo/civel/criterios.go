package civel

import (
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Fontes do quadro "Critérios adotados" (regra geral 5).
const (
	fonteLei     = "CC arts. 389, par. ún., e 406 (red. Lei 14.905/2024, art. 2º)"
	fonteRes     = "Res. CMN 5.171/2024, arts. 6º e 7º"
	fonteTema    = "STJ, Tema 1.368 (REsp 2.199.164 e REsp 2.070.882); CC art. 406, red. original"
	fonteAgosto  = "Lei 14.905/2024, art. 5º; Res. CMN 5.171/2024, art. 8º, par. ún."
	fonteTitulo  = "título executivo (coisa julgada)"
	fonteSistema = "spec 094, regra geral 1"
)

var rotuloDoIndice = map[string]string{"inpc": "INPC", "ipca": "IPCA", "ipcae": "IPCA-E", "tr": "TR", semCorrecao: "nenhuma"}

var rotuloDosJuros = map[string]string{
	jurosSELIC: "SELIC mensal", jurosLegal: "juros legais (SELIC até 29/08/2024, depois taxa legal)",
	jurosUmPorCento: "1% ao mês", jurosMensal: "taxa mensal do título",
}

// criteriosDe lista o que valeu para o saldo, com a fonte de cada escolha.
func (t *Tabela) criteriosDe(c *consulta, s Saldo, ate time.Time) []motor.Criterio {
	k := t.criterios
	var out []motor.Criterio
	if k.Regime == RegimeTitulo {
		juros := rotuloDosJuros[k.JurosTitulo]
		if k.JurosTitulo == jurosMensal {
			juros = strings.Replace(textoExato(k.JurosMensal), ".", ",", 1) + "% ao mês"
		}
		out = append(out,
			motor.Criterio{Chave: "correcao", Rotulo: "Correção monetária", Escolha: rotuloDoIndice[k.CorrecaoTitulo] +
				" no período todo, mês cheio", Fonte: fonteTitulo, PorForcaDoTitulo: true},
			motor.Criterio{Chave: "juros", Rotulo: "Juros de mora", Escolha: juros + ", juros simples, pro rata por dias corridos",
				Fonte: fonteTitulo, PorForcaDoTitulo: true})
	} else {
		out = t.criteriosLegais(c, s, ate)
	}
	if k.Regime == RegimeLegal || k.JurosTitulo == jurosLegal {
		if !s.InicioJuros.IsZero() && s.InicioJuros.Before(vigenciaLei) && ate.After(vigenciaLei) {
			out = append(out, motor.Criterio{Chave: "agosto_2024", Rotulo: "Agosto de 2024",
				Escolha: "dias 1 a 29: SELIC × 29/31; dias 30 e 31: taxa legal de agosto × 2/31", Fonte: fonteAgosto, Padrao: true})
		}
	}
	return append(out, motor.Criterio{Chave: "arredondamento", Rotulo: "Arredondamento",
		Escolha: "conta exata; corrigido e juros arredondados ao centavo (meio para cima) só no fim", Fonte: fonteSistema, Padrao: true})
}

func (t *Tabela) criteriosLegais(c *consulta, s Saldo, ate time.Time) []motor.Criterio {
	var out []motor.Criterio
	limite := min(mesDe(ate), mesIPCA)
	if !s.InicioJuros.IsZero() {
		limite = min(limite, mesDe(s.InicioJuros))
	}
	if mesDe(s.InicioCorrecao) < limite {
		out = append(out, motor.Criterio{Chave: "correcao_antes_juros", Rotulo: "Correção antes dos juros, até ago./2024",
			Escolha: rotuloDoIndice[t.criterios.CorrecaoAntes] + ", mês cheio", Fonte: "tabelas práticas dos TJs; " + fonteTema,
			Padrao: t.criterios.CorrecaoAntes == "inpc"})
	}
	if c.usou[motor.SerieSELIC] {
		out = append(out, motor.Criterio{Chave: "juros_ate_lei", Rotulo: "Juros até 29/08/2024",
			Escolha: "SELIC mensal (SGS 4390), soma simples, sem correção à parte", Fonte: fonteTema, Padrao: true})
	}
	if c.usou[motor.SerieIPCA] {
		out = append(out, motor.Criterio{Chave: "correcao_pos_lei", Rotulo: "Correção a partir de set./2024",
			Escolha: "IPCA (SGS 433), mês cheio", Fonte: fonteLei, Padrao: true})
	}
	if c.usou[motor.SerieTaxaLegal] {
		out = append(out, motor.Criterio{Chave: "juros_pos_lei", Rotulo: "Juros a partir de 30/08/2024",
			Escolha: "taxa legal (SGS 29543, piso 0), soma simples, pro rata por dias corridos, sobre o valor corrigido",
			Fonte:   fonteLei + "; " + fonteRes, Padrao: true})
	}
	return out
}
