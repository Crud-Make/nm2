package alimentos

import (
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// tabelaPagamentos: cada pagamento e onde foi imputado (CC 352 a 355).
func (c conta) tabelaPagamentos() motor.Tabela {
	colunas := []motor.Coluna{{Chave: "pagamento", Rotulo: "Pagamento", Tipo: motor.ValorInteiro},
		{Chave: "data", Rotulo: "Data", Tipo: motor.ValorData},
		{Chave: "valor", Rotulo: "Valor", Tipo: motor.ValorMoeda, Somar: true},
		{Chave: "imputadoEm", Rotulo: "Imputado em", Tipo: motor.ValorTexto}}
	var linhas []map[string]*string
	for _, pg := range c.p.pagamentos {
		var onde []string
		for _, x := range c.ps {
			for _, i := range x.imputacoes {
				if i.pagamento == pg.ordem {
					onde = append(onde, fmt.Sprintf("%s %s: %s", x.descricao, x.competencia, moeda(i.valor)))
				}
			}
		}
		linhas = append(linhas, map[string]*string{"pagamento": motor.Texto(itoa(pg.ordem + 1)),
			"data": motor.Texto(formatar(pg.data)), "valor": motor.Texto(moeda(pg.valor)),
			"imputadoEm": texto0(strings.Join(onde, "; "))})
	}
	return montar("pagamentos", "Pagamentos e imputação", colunas, linhas, motor.MarcaNormal)
}

// criterios é o quadro "Critérios adotados" (regra geral 5): os de alimentos e os da peça comum do cível.
func (c conta) criterios() []motor.Criterio {
	regime := opcoesRegime[0]
	if c.p.criterios.Regime == civel.RegimeTitulo {
		regime = opcoesRegime[1]
	}
	out := []motor.Criterio{
		{Chave: "regime", Rotulo: "Correção e juros", Escolha: regime.Rotulo, Fonte: regime.Fonte,
			Padrao: regime.Valor == civel.RegimeLegal, PorForcaDoTitulo: regime.Valor == civel.RegimeTitulo},
		{Chave: "termoInicial", Rotulo: "Termo inicial da correção e dos juros", Escolha: "Cada vencimento (mora ex re)",
			Fonte: "CC, art. 397", Padrao: true},
		c.criterioImputacao(), c.criterioPrescricao(), c.criterioRito(),
	}
	if c.p.modalidade != valorFixo {
		out = append(out, motor.Criterio{Chave: "decimoEFerias", Rotulo: "13º e 1/3 de férias",
			Escolha: fmt.Sprintf("13º: %s; férias: %s", simNao(c.p.incide13), simNao(c.p.incideFerias)),
			Fonte:   "Tema 192 STJ", Padrao: c.p.f.Incide13 == nil && c.p.f.IncideFerias == nil})
	}
	for _, x := range c.ps {
		for _, cr := range x.final.Criterios {
			if !slices.ContainsFunc(out, func(o motor.Criterio) bool { return o.Chave == cr.Chave }) {
				out = append(out, cr)
			}
		}
	}
	return out
}

func (c conta) criterioImputacao() motor.Criterio {
	cr := motor.Criterio{Chave: "imputacao", Rotulo: "Imputação dos pagamentos", Padrao: true,
		Fonte:   "CC, arts. 352 a 355",
		Escolha: "Na prestação indicada; senão na vencida mais antiga; juros antes do capital"}
	var capital []string
	for _, pg := range c.p.pagamentos {
		if pg.capital {
			capital = append(capital, itoa(pg.ordem+1))
		}
	}
	if len(capital) > 0 {
		cr.Padrao = false
		cr.Escolha += "; capital primeiro nos pagamentos " + strings.Join(capital, ", ")
		cr.Fonte = "CC, arts. 352 a 355 (art. 354, parte final)"
	}
	return cr
}

func (c conta) criterioPrescricao() motor.Criterio {
	cr := motor.Criterio{Chave: "aplicarPrescricao", Rotulo: "Prescrição", Fonte: "CC, art. 206, §2º",
		Padrao: c.p.prescricao && c.p.vinculo == vinculoPoderFamiliar, Escolha: "Não aplicada"}
	if !c.p.prescricao {
		return cr
	}
	cr.Escolha = "2 anos de cada vencimento"
	inicio := fimDaSuspensao(c.p)
	switch {
	case inicio.IsZero():
		cr.Escolha += ", sem suspensão (nascimento não informado)"
	case c.p.vinculo == vinculoOutro:
		cr.Escolha += ", contados a partir dos 16 anos do alimentando (" + formatar(inicio) + ")"
		cr.Fonte += "; CC, art. 198, I, c/c art. 3º"
	case !c.p.emancipacao.IsZero() && inicio.Equal(c.p.emancipacao):
		cr.Escolha += ", contados do fim do poder familiar pela emancipação (" + formatar(inicio) + ")"
		cr.Fonte += "; CC, arts. 197, II, e 1.635"
	default:
		cr.Escolha += ", contados do fim do poder familiar aos 18 anos (" + formatar(inicio) + ")"
		cr.Fonte += "; CC, arts. 197, II, e 1.630"
	}
	return cr
}

func (c conta) criterioRito() motor.Criterio {
	escolha := map[string]string{ritoAmbos: "Prisão (3 últimas e vincendas) e penhora (anteriores)",
		ritoPrisao: "Só prisão", ritoPenhora: "Só penhora"}[c.p.rito]
	return motor.Criterio{Chave: "rito", Rotulo: "Rito", Escolha: escolha + "; referência " + formatar(c.p.referencia()),
		Fonte: "CPC, art. 528, §§7º e 8º; Súmula 309 STJ", Padrao: c.p.rito == ritoAmbos}
}

func simNao(b bool) string {
	if b {
		return "sim"
	}
	return "não"
}

// indices junta os da peça comum e o salário mínimo dos meses de vencimento.
func (c conta) indices(doCivel []motor.Indice, sm map[string]*big.Rat) []motor.Indice {
	out := slices.Clone(doCivel)
	if len(sm) == 0 {
		return out
	}
	ind := motor.Indice{Serie: motor.SerieSalarioMinimo, Nome: "Salário mínimo", Codigo: "1619",
		Fonte: "Banco Central, SGS 1619"}
	for _, m := range slices.Sorted(maps.Keys(sm)) {
		ind.Valores = append(ind.Valores, motor.ValorDoMes{Mes: m, Valor: sm[m].FloatString(2)})
	}
	return append(out, ind)
}
