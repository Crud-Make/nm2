package trabalhista

import (
	"maps"
	"math/big"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// colunasDaJornada são as rubricas da peça jornada, na ordem das colunas da aba "Mensal" (§9.2).
var colunasDaJornada = []motor.Coluna{
	{Chave: "horas_extras_50", Rotulo: "HE 50%"}, {Chave: "horas_extras_100", Rotulo: "HE 100%"},
	{Chave: "horas_extras_noturnas", Rotulo: "HE noturnas"}, {Chave: "dsr_horas_extras", Rotulo: "DSR s/ HE"},
	{Chave: "adicional_noturno", Rotulo: "Adic. noturno"}, {Chave: "dsr_adicional_noturno", Rotulo: "DSR s/ noturno"},
	{Chave: "intervalo_intrajornada", Rotulo: "Intervalo"}, {Chave: "adicional_insalubridade", Rotulo: "Insalubridade"},
	{Chave: "adicional_periculosidade", Rotulo: "Periculosidade"},
	{Chave: "reflexo_decimo_terceiro", Rotulo: "Reflexo em 13º"}, {Chave: "reflexo_ferias", Rotulo: "Reflexo em férias + 1/3"},
	{Chave: "reflexo_aviso_previo", Rotulo: "Reflexo no aviso"}, {Chave: "fgts_jornada", Rotulo: "FGTS 8%"},
	{Chave: "multa_fgts_jornada", Rotulo: "Multa do FGTS"},
}

// tabelaMensal: uma linha por competência com as verbas da jornada, o devido, o atualizado e o INSS (§9.2).
func (c conta) tabelaMensal() motor.Tabela {
	linhas := map[string]map[string]*big.Rat{}
	usadas, prescritas := map[string]bool{}, map[string]bool{}
	for i, x := range c.ps {
		if rubricasRescisorias[x.Rubrica] {
			continue
		}
		l := linhas[x.Competencia]
		if l == nil {
			l = map[string]*big.Rat{}
			linhas[x.Competencia] = l
		}
		somar(l, x.Rubrica, x.Valor)
		somar(l, "devido", x.Valor)
		usadas[x.Rubrica] = true
		if q, ok := c.liquidada(i); ok {
			prescritas[x.Competencia] = prescritas[x.Competencia] || q.Prescrita
			if !q.Prescrita {
				somar(l, "atualizado", q.Total)
				somar(l, "inss", q.INSS)
			}
		}
	}
	colunas := c.colunasMensal(usadas)
	var out []map[string]*string
	for _, comp := range slices.Sorted(maps.Keys(linhas)) {
		v := map[string]*string{"competencia": motor.Texto(comp), "salario": c.salarioDe(comp),
			"prescrita": motor.Texto("não")}
		if prescritas[comp] {
			v["prescrita"] = motor.Texto("sim")
		}
		for _, col := range colunas[2 : len(colunas)-1] {
			if x, ok := linhas[comp][col.Chave]; ok {
				v[col.Chave] = motor.Texto(moeda(x))
			}
		}
		out = append(out, v)
	}
	return montar("mensal", "Mensal (jornada e adicionais)", colunas, out, motor.MarcaNormal)
}

func (c conta) colunasMensal(usadas map[string]bool) []motor.Coluna {
	colunas := []motor.Coluna{{Chave: "competencia", Rotulo: "Competência", Tipo: motor.ValorTexto},
		{Chave: "salario", Rotulo: "Salário base", Tipo: motor.ValorMoeda}}
	for _, col := range colunasDaJornada {
		if usadas[col.Chave] {
			colunas = append(colunas, motor.Coluna{Chave: col.Chave, Rotulo: col.Rotulo, Tipo: motor.ValorMoeda, Somar: true})
		}
	}
	return append(colunas, motor.Coluna{Chave: "devido", Rotulo: "Devido no mês", Tipo: motor.ValorMoeda, Somar: true},
		motor.Coluna{Chave: "atualizado", Rotulo: "Total atualizado", Tipo: motor.ValorMoeda, Somar: true},
		motor.Coluna{Chave: "inss", Rotulo: "INSS emp.", Tipo: motor.ValorMoeda, Somar: true},
		motor.Coluna{Chave: "prescrita", Rotulo: "Prescrito?", Tipo: motor.ValorTexto})
}

// salarioDe é o salário-base da competência: o último informado até ela (verba.Contrato.Salarios).
func (c conta) salarioDe(comp string) *string {
	melhor := ""
	for m := range c.p.contrato.Salarios {
		if m <= comp && m > melhor {
			melhor = m
		}
	}
	if melhor == "" {
		return nil
	}
	return motor.Texto(moeda(c.p.contrato.Salarios[melhor]))
}

func somar(l map[string]*big.Rat, chave string, v *big.Rat) {
	if v == nil {
		return
	}
	if l[chave] == nil {
		l[chave] = new(big.Rat)
	}
	l[chave].Add(l[chave], v)
}

func montar(chave, titulo string, colunas []motor.Coluna, linhas []map[string]*string, marca string) motor.Tabela {
	t := motor.Tabela{Chave: chave, Titulo: titulo, Colunas: colunas, Totais: map[string]*string{}}
	for _, col := range colunas {
		if !col.Somar {
			continue
		}
		tot := new(big.Rat)
		for _, l := range linhas {
			if s := l[col.Chave]; s != nil {
				r, _ := new(big.Rat).SetString(*s)
				tot.Add(tot, r)
			}
		}
		t.Totais[col.Chave] = motor.Texto(moeda(tot))
	}
	for _, l := range linhas {
		t.Linhas = append(t.Linhas, motor.Linha{Valores: l, Marca: marca})
	}
	return t
}

func vazioNulo(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func formatar(d time.Time) string { return d.Format(time.DateOnly) }
