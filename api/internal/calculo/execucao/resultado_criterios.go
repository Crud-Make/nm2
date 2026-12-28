package execucao

import (
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// criterios é o quadro "Critérios adotados" (regra geral 5), com o que não foi conferido dito no próprio critério.
func (c conta) criterios() []motor.Criterio {
	out := []motor.Criterio{c.criterioModo(), c.criterioBase(),
		{Chave: "leiMaisBenefica", Rotulo: "Lei aplicada a cada condenação", Padrao: true,
			Escolha: "Testadas as versões do art. 112 vigentes entre o fato e hoje; aplicada inteira a de menor percentual " +
				"(no empate, a que não veda o livramento), sem combinar leis", Fonte: "CF art. 5º, XL; CP art. 2º; STJ Tema 1.354"},
		{Chave: "reincidenciaGenerica", Rotulo: "Reincidente genérico", Padrao: true,
			Escolha: "Hediondo sem morte: inciso do primário (V); hediondo com morte: VI a, a favor do réu (sem tese " +
				"vinculante); crime violento: IV (30%), pelo texto", Fonte: "STJ Tema 1.084 (só o inciso V); LEP art. 112"},
		{Chave: "remanescente", Rotulo: "Progressões seguintes e reinício por falta grave", Padrao: true,
			Escolha: "Percentual médio, ponderado pela pena de cada condenação, sobre a pena remanescente (sem regra " +
				"oficial do método; conferir)", Fonte: "LEP art. 112, §6º; Súmula 534 STJ"},
		{Chave: "creditos", Rotulo: "Detração e remição", Padrao: true,
			Escolha: "Pena cumprida: até a data-base, reduzem a pena remanescente; a remição posterior a ela (à falta grave ou à " +
				"progressão) conta inteira no requisito, na data lançada; o resto de horas e dias passa ao lançamento seguinte",
			Fonte: "CP art. 42; LEP arts. 126 a 128"},
		c.criterioDetracao(), c.criterioPerda(),
		{Chave: "limite", Rotulo: "Limite de cumprimento", Padrao: true,
			Escolha: itoa(c.anosLimite) + " anos (30 se todos os fatos são anteriores a 23/01/2020); progressões e " +
				"livramento sobre a pena total", Fonte: "CP art. 75 (red. Lei 13.964/2019); Súmula 715 STF (texto de 30 anos)"},
		{Chave: "livramento", Rotulo: "Livramento condicional", Padrao: c.p.fracaoMaus == fracaoMetade,
			Escolha: "Σ fração por condenação + 1 dia; vedado se a versão aplicada ou a lei vedar; 12 meses sem falta grave" +
				c.textoMaus(), Fonte: "CP arts. 83 e 84; Súmula 441 STJ"},
		{Chave: "saidaTemporaria", Rotulo: "Saída temporária", Padrao: true,
			Escolha: "Vedação do §2º só para fatos a partir de 11/04/2024 (lei mais grave não retroage; interpretação)",
			Fonte:   "LEP arts. 122, §2º, e 123, II (Lei 14.843/2024); Súmula 40 STJ"},
		{Chave: "fugas", Rotulo: "Fugas", Padrao: true, Fonte: "LEP art. 112",
			Escolha: "Do dia da evasão à véspera da recaptura não conta como pena cumprida"},
	}
	return append(out, c.criteriosDoTitulo()...)
}

func (c conta) criterioModo() motor.Criterio {
	cr := motor.Criterio{Chave: "modoDeContagem", Rotulo: "Contagem dos prazos", Padrao: c.modo == modoCalendario,
		Escolha: "Calendário: fração sobre meses de 30 dias (ano de 360), fração de dia desprezada, soma de meses e dias " +
			"no calendário, o dia do começo conta; mês sem o dia correspondente termina no dia 1º do seguinte",
		Fonte: "CP arts. 10 e 11; método da calculadora penal do CNJ"}
	if c.modo == modoDias {
		cr.Escolha = "Dias corridos: ano de 365 e mês de 30 dias, fração de dia desprezada (não conferido no SEEU)"
		cr.Fonte = "criminal.md §3.1, Modo A"
	}
	return cr
}

func (c conta) criterioBase() motor.Criterio {
	cr := motor.Criterio{Chave: "baseProgressoes", Rotulo: "Data-base das progressões seguintes", Padrao: true,
		Escolha: "Dia seguinte ao cumprimento do requisito anterior", Fonte: "criminal.md §6, item 2"}
	if c.p.base == baseDecisao {
		cr.Padrao = false
		cr.Escolha = "Data da decisão das progressões já obtidas; as futuras, pelo requisito"
	}
	return cr
}

func (c conta) criterioDetracao() motor.Criterio {
	cr := motor.Criterio{Chave: "detracaoOutroProcesso", Rotulo: "Detração em outro processo", Padrao: true,
		Escolha: "Só se algum fato da execução é anterior à prisão", Fonte: "criminal.md §6, item 12"}
	if c.cred.detracaoIgnorada > 0 {
		cr.Escolha += "; " + itoa(c.cred.detracaoIgnorada) + " dias não contados"
	}
	return cr
}

func (c conta) criterioPerda() motor.Criterio {
	cr := motor.Criterio{Chave: "perdaRemicao", Rotulo: "Perda da remição por falta grave", Padrao: true,
		Escolha: "1/3 do tempo remido até a falta", Fonte: "LEP art. 127"}
	var partes []string
	for i, f := range c.p.faltas {
		partes = append(partes, formatar(f.data)+": "+itoa(c.cred.perdas[i])+" dias")
		cr.Padrao = cr.Padrao && f.perda == perdaUmTerco
	}
	if len(partes) > 0 {
		cr.Escolha = strings.Join(partes, "; ")
	}
	return cr
}

func (c conta) textoMaus() string {
	if !c.p.mausAntecedentes {
		return ""
	}
	if c.p.fracaoMaus == fracaoMetade {
		return "; primário com maus antecedentes: mais de 1/2"
	}
	return "; primário com maus antecedentes: mais de 1/3"
}

// criteriosDoTitulo marca o percentual que a decisão fixou (regra geral 3).
func (c conta) criteriosDoTitulo() []motor.Criterio {
	var out []motor.Criterio
	for i, e := range c.escolhas {
		if e.titulo {
			out = append(out, motor.Criterio{Chave: "percentualTitulo" + itoa(i+1),
				Rotulo: "Progressão da condenação " + itoa(i+1), Escolha: e.regra.texto + " por força do título",
				Fonte: "decisão no processo", PorForcaDoTitulo: true})
		}
	}
	return out
}

// status é a linha de situação do resumo quando o livramento é vedado (a tela lê "Vedado…").
func (c conta) status() (motor.Item, bool) {
	for _, e := range c.eventos {
		if e.chave == "livramento" && strings.HasPrefix(e.obs, "vedado") {
			return motor.Item{Chave: "status", Rotulo: "Situação", Tipo: motor.ValorTexto,
				Valor: "Vedado o livramento condicional: " + strings.TrimPrefix(e.obs, "vedado ")}, true
		}
	}
	return motor.Item{}, false
}
