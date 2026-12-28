package prescricaopenal

import (
	"strings"
	"testing"
)

// condenado: furto de 2015 com pena de 1a2m, trânsito para a acusação antes do corte do Tema 788.
var condenado = map[string]any{
	"penaMaximaAnos": 4, "penaAplicadaAnos": 1, "penaAplicadaMeses": 2, "dataFato": "2015-01-10",
	"dataRecebimentoDenuncia": "2015-06-01", "dataSentenca": "2016-03-01", "dataTransitoAcusacao": "2016-03-20",
	"dataTransitoAmbas": "2016-05-01",
}

func TestReincidenciaSoNaExecutoria(t *testing.T) {
	r := calcular(t, form(condenado, map[string]any{"reincidente": true}))
	if prazoDe(t, r, nomeAbstrata) != "8 anos" || prazoDe(t, r, nomeRetroativa) != "4 anos" ||
		prazoDe(t, r, nomeIntercorrente) != "4 anos" || prazoDe(t, r, nomeExecutoria) != "5 anos e 4 meses" {
		t.Errorf("prazos %s %s %s %s", prazoDe(t, r, nomeAbstrata), prazoDe(t, r, nomeRetroativa),
			prazoDe(t, r, nomeIntercorrente), prazoDe(t, r, nomeExecutoria))
	}
	// trânsito para a acusação em 20/03/2016 (antes de 12/11/2020): corre dele; + 5a4m − 1 dia
	if got := resumo(t, r, "executoria"); got != "Consumada em 2021-07-19" {
		t.Errorf("executória = %q", got)
	}
	sem := calcular(t, form(condenado))
	if got := resumo(t, sem, "executoria"); got != "Consumada em 2020-03-19" {
		t.Errorf("executória sem reincidência = %q", got)
	}
}

func TestTema788(t *testing.T) {
	depois := map[string]any{"dataSentenca": "2021-01-10", "dataTransitoAcusacao": "2021-01-20", "dataTransitoAmbas": "2021-03-01"}
	r := calcular(t, form(condenado, depois))
	ivs := intervalosDe(r, nomeExecutoria)
	if len(ivs) != 1 || *ivs[0].Valores["deData"] != "2021-03-01" || *ivs[0].Valores["prescreveriaEm"] != "2025-02-28" {
		t.Errorf("executória depois do corte: %+v", ivs)
	}
	if c := criterio(t, r, "termoExecutoria"); !strings.HasPrefix(c.Escolha, "trânsito em julgado para ambas") {
		t.Errorf("critério do termo = %s", c.Escolha)
	}
	antes := calcular(t, form(condenado, map[string]any{"dataTransitoAcusacao": "2020-11-12", "dataTransitoAmbas": "2021-01-01"}))
	if ivs := intervalosDe(antes, nomeExecutoria); *ivs[0].Valores["deData"] != "2020-11-12" {
		t.Errorf("executória no dia do corte começa em %s", *ivs[0].Valores["deData"])
	}
}

func TestSuspensao366(t *testing.T) {
	base := map[string]any{"penaMaximaAnos": 4, "dataFato": "2015-01-01", "dataRecebimentoDenuncia": "2015-06-01"}
	// 2015-06-01 + 8 anos − 1 dia = 31/05/2023, + 731 dias suspensos (2016 e 2017)
	r := calcular(t, form(base, map[string]any{"suspensoes": []map[string]any{
		{"motivo": "art366", "de": "2016-01-01", "ate": "2017-12-31"}}}))
	if got := resumo(t, r, "abstrata"); got != "Consumada em 2025-05-31" {
		t.Errorf("abstrata = %q", got)
	}
	if ivs := intervalosDe(r, nomeAbstrata); *ivs[1].Valores["diasSuspensos"] != "731" {
		t.Errorf("dias suspensos = %s", *ivs[1].Valores["diasSuspensos"])
	}
	// sem data de fim, a suspensão para no prazo pela pena máxima (Súmula 415 STJ; Tema 438): 2.922 dias
	aberta := calcular(t, form(base, map[string]any{"suspensoes": []map[string]any{{"motivo": "art366", "de": "2016-01-01"}}}))
	if got := resumo(t, aberta, "abstrata"); got != "Não consumada; próxima data 2031-05-31" {
		t.Errorf("abstrata com 366 aberta = %q", got)
	}
	if got := resumo(t, aberta, "status"); got != "Não consumada; próxima data 2031-05-31 ("+nomeAbstrata+")" {
		t.Errorf("status = %q", got)
	}
	criterio(t, aberta, "limite366")
	outra := calcular(t, form(base, map[string]any{"suspensoes": []map[string]any{{"motivo": "prejudicial", "de": "2016-01-01"}}}))
	if got := resumo(t, outra, "abstrata"); got != "Não consumada; prazo suspenso, sem data de retomada" {
		t.Errorf("abstrata com prejudicial aberta = %q", got)
	}
}

// Súmula 497 STF: 2a4m com 1/6 da continuidade é 2a sem o acréscimo, faixa de 4 anos e não de 8.
func TestContinuadoSemOAcrescimo(t *testing.T) {
	r := calcular(t, form(condenado, map[string]any{"tipoFato": "continuado", "acrescimoContinuidade": "1/6",
		"penaAplicadaAnos": 2, "penaAplicadaMeses": 4}))
	if got := prazoDe(t, r, nomeRetroativa); got != "4 anos" {
		t.Errorf("retroativa do continuado = %s", got)
	}
	sem := calcular(t, form(condenado, map[string]any{"penaAplicadaAnos": 2, "penaAplicadaMeses": 4}))
	if got := prazoDe(t, sem, nomeRetroativa); got != "8 anos" {
		t.Errorf("retroativa sem continuidade = %s", got)
	}
	criterio(t, r, "continuado")
}

// Lei 12.234/2010: fato desde 06/05/2010 não tem retroativa do fato à denúncia; fato anterior tem.
func TestRetroativaAntesDaDenuncia(t *testing.T) {
	novo := calcular(t, form(condenado))
	if ivs := intervalosDe(novo, nomeRetroativa); len(ivs) != 1 || *ivs[0].Valores["deMarco"] != "Recebimento da denúncia" {
		t.Errorf("fato de 2015: %+v", ivs)
	}
	antigo := calcular(t, form(condenado, map[string]any{"dataFato": "2010-05-05", "dataRecebimentoDenuncia": "2014-06-01"}))
	ivs := intervalosDe(antigo, nomeRetroativa)
	if len(ivs) != 2 || *ivs[0].Valores["deMarco"] != "Consumação" || ivs[0].Marca != "prescrita" {
		t.Fatalf("fato de 2010: %+v", ivs)
	}
	// 05/05/2010 + 4 anos − 1 dia, antes do recebimento de 01/06/2014
	if got := resumo(t, antigo, "retroativa"); got != "Consumada em 2014-05-04" {
		t.Errorf("retroativa = %q", got)
	}
}

// CP art. 113: com a fuga, a executória recomeça pelo restante da pena.
func TestFugaPeloRestante(t *testing.T) {
	r := calcular(t, form(condenado, map[string]any{"penaAplicadaAnos": 4, "penaAplicadaMeses": 0,
		"dataInicioCumprimento": "2016-06-01", "dataInterrupcaoExecucao": "2019-01-01", "penaRestanteAnos": 3}))
	if got := resumo(t, r, "executoria"); got != "Não consumada; contagem encerrada em 2016-06-01 (Início do cumprimento)" {
		t.Errorf("executória = %q", got)
	}
	if got := resumo(t, r, "executoriaRestante"); got != "Não consumada; próxima data 2026-12-31" {
		t.Errorf("restante = %q", got)
	}
}

// CP art. 111, V: crime contra criança corre dos 18 anos da vítima, salvo ação já proposta.
func TestContraCriancaOuAdolescente(t *testing.T) {
	base := map[string]any{"penaMaximaAnos": 10, "tipoFato": "crianca_adolescente", "dataFato": "2023-01-10",
		"dataNascimentoVitima": "2015-03-01"}
	r := calcular(t, form(base))
	if got := resumo(t, r, "abstrata"); got != "Não calculada: o prazo só começa em 01/03/2033 (18 anos da vítima)" {
		t.Errorf("abstrata = %q", got)
	}
	proposta := calcular(t, form(base, map[string]any{"dataRecebimentoDenuncia": "2023-06-01"}))
	if ivs := intervalosDe(proposta, nomeAbstrata); *ivs[0].Valores["deData"] != "2023-01-10" {
		t.Errorf("com ação proposta, começa em %s", *ivs[0].Valores["deData"])
	}
	antiga := calcular(t, form(base, map[string]any{"dataFato": "2022-07-08", "naturezaContraMenor": "violencia"}))
	if ivs := intervalosDe(antiga, nomeAbstrata); *ivs[0].Valores["deData"] != "2022-07-08" {
		t.Errorf("fato antes da Lei 14.344/2022 começa em %s", *ivs[0].Valores["deData"])
	}
}

// CP art. 111, V: crime sexual desde 18/05/2012 (Lei 12.650/2012); outro crime com violência desde 09/07/2022 (Lei
// 14.344/2022). A lei mais grave não retroage, e a ação proposta antes dos 18 anos devolve o prazo ao fato.
func TestMarcoDosDezoitoAnosPelaDataDoFato(t *testing.T) {
	casos := []struct{ nome, fato, natureza, proposta, comeco, aviso string }{
		{"sexual, véspera da Lei 12.650", "2012-05-17", "dignidade_sexual", "", "2012-05-17", ""},
		{"sexual, dia da Lei 12.650", "2012-05-18", "dignidade_sexual", "", "2023-03-01", "Lei 12.650/2012"},
		{"sexual, véspera da Lei 14.344", "2022-07-08", "dignidade_sexual", "", "2023-03-01", "Lei 12.650/2012"},
		{"sexual, dia da Lei 14.344", "2022-07-09", "dignidade_sexual", "", "2023-03-01", ""},
		{"natureza não informada", "2013-03-10", "", "", "2023-03-01", "Lei 12.650/2012"},
		{"violência, véspera da Lei 14.344", "2022-07-08", "violencia", "", "2022-07-08", ""},
		{"violência, dia da Lei 14.344", "2022-07-09", "violencia", "", "2023-03-01", ""},
		{"ação na véspera dos 18 anos", "2013-03-10", "dignidade_sexual", "2023-02-28", "2013-03-10", "ação proposta antes"},
		{"ação no dia dos 18 anos", "2013-03-10", "dignidade_sexual", "2023-03-01", "2023-03-01", "Lei 12.650/2012"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := calcular(t, form(map[string]any{"penaMaximaAnos": 4, "tipoFato": "crianca_adolescente", "dataFato": c.fato,
				"naturezaContraMenor": c.natureza, "dataNascimentoVitima": "2005-03-01", "dataPropositura": c.proposta}))
			if ivs := intervalosDe(r, nomeAbstrata); *ivs[0].Valores["deData"] != c.comeco {
				t.Errorf("o prazo começa em %s, quer %s", *ivs[0].Valores["deData"], c.comeco)
			}
			if avisos := strings.Join(r.Avisos[2:], "|"); !strings.Contains(avisos, c.aviso) || (c.aviso == "" && avisos != "") {
				t.Errorf("avisos = %q, quer %q", avisos, c.aviso)
			}
		})
	}
	// o caso da revisão de 26/12/2026: pena máxima de 4 anos (8 de prazo), fato de 2013, sem ação; saía consumada em 2021
	r := calcular(t, form(map[string]any{"penaMaximaAnos": 4, "tipoFato": "crianca_adolescente", "dataFato": "2013-03-10",
		"naturezaContraMenor": "dignidade_sexual", "dataNascimentoVitima": "2005-03-01"}))
	if got := resumo(t, r, "abstrata"); got != "Não consumada; próxima data 2031-02-28" {
		t.Errorf("abstrata = %q", got)
	}
}
