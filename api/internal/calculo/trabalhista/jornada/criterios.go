package jornada

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

// naoConferido marca a fonte citada de memória no anexo e ainda não relida (regra geral 6).
const naoConferido = " [não conferido]"

func (p *pedido) criterio(chave, rotulo, escolha, fonte string, padrao bool) {
	p.criterios = append(p.criterios, motor.Criterio{Chave: chave, Rotulo: rotulo, Escolha: escolha, Fonte: fonte, Padrao: padrao})
}

// criteriosFixos são as regras que valem em toda conta de jornada.
func (p *pedido) criteriosFixos() {
	p.criterio("jornada.adicionalHE", "Adicional das horas extras",
		p.p50.FloatString(2)+"% em dias úteis; "+p.p100.FloatString(2)+"% em domingos e feriados",
		"CF art. 7º XVI; CLT 59 §1º; Lei 605/49 art. 9º; Súm. 146 TST", p.e.PercentualHE50 == nil && p.e.PercentualHE100 == nil)
	p.criterio("jornada.base", "Base da hora", "salário + parcelas habituais + insalubridade ou periculosidade",
		"Súmulas 264, 139 e 132 TST", true)
	p.criterio("jornada.dsr", "DSR sobre horas extras e adicional noturno",
		"valor do mês ÷ dias úteis × domingos e feriados (nacionais e os locais informados)",
		"Súm. 172 TST; Lei 605/49 art. 7º; Súm. 60 I TST", len(p.e.FeriadosLocais) == 0)
	p.criterio("jornada.reflexoDSR", "DSR das horas extras reflete nas demais verbas", rotuloReflexoDSR[p.reflexoDSR],
		"OJ 394 SDI-1 (nova redação, IRR Tema 9)", p.reflexoDSR == ReflexoDSRDesde2023)
	p.criterio("jornada.noturno", "Adicional noturno", rotuloNoturno(p.noturno), p.noturno.fonte+"; OJ 97 SDI-1"+marcaNoturno(p.noturno),
		p.e.Noturno == "")
	p.criterio("jornada.intervalo", "Intervalo intrajornada suprimido",
		"até 10/2017: 1 hora por dia, salarial (Súm. 437); de 11/2017: só os minutos suprimidos, indenizatório, +adicional",
		"CLT art. 71 §4º (Lei 13.467/2017); Súm. 437 TST (regra antiga)"+naoConferido, true)
	p.criterio("jornada.reflexos", "Reflexos em 13º, férias + 1/3 e aviso",
		"média física das horas dos meses do pedido (ano, aquisitivo ou 12 últimos) × valor-hora do mês do pagamento × avos",
		"Súmulas 45 e 347 TST; CLT 142 §5º e 487 §5º; média de 12 meses no aviso: praxe", true)
	p.criterio("jornada.ferias", "Férias dos reflexos",
		"concessivo vencido antes da dispensa: gozadas no fim do concessivo; senão indenizadas na rescisão",
		"CLT arts. 134 e 145; OJ 195 SDI-1"+naoConferido, true)
	p.criterio("jornada.fgts", "FGTS sobre as parcelas", "8% sobre as parcelas com FGTS; multa de 40% (20% no acordo e na culpa recíproca)",
		"Lei 8.036 arts. 15 e 18 §§ 1º e 2º; Súm. 63 TST; CLT 484-A I \"b\" e Súm. 305 TST"+naoConferido, true)
	p.criterio("jornada.vencimento", "Época própria",
		"parcela mensal: 1º dia do mês seguinte; 13º: 20/12; rescisórias: dispensa + 10 dias; FGTS: dia 7 do mês seguinte, dia 20 a partir da competência 02/2024 (FGTS Digital)",
		"Súm. 381 TST; CLT 477 §6º; Lei 8.036 art. 15; Lei 14.438/2022 art. 19; início do FGTS Digital e 13º em 20/12 (Lei 4.749/65 art. 1º)"+naoConferido, true)
}

var rotuloReflexoDSR = map[string]string{
	ReflexoDSRDesde2023: "só para horas a partir de 20/03/2023 (março/2023 pelos dias a partir do dia 20)",
	ReflexoDSRNunca:     "nunca",
	ReflexoDSRSempre:    "sempre",
}

func rotuloNoturno(r regraNoturna) string {
	if r.reduzida {
		return "urbano: 20%, 22h às 5h, hora de 52'30\""
	}
	return r.nome + ": 25%, sem hora reduzida"
}

// marcaNoturno: o urbano (CLT 73) foi conferido; o rural (Lei 5.889/73) ainda não.
func marcaNoturno(r regraNoturna) string {
	if r.reduzida {
		return ""
	}
	return naoConferido
}
