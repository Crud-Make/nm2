package execucao

import (
	"strings"
	"testing"
)

func cond(fato string, anos int, extras map[string]any) map[string]any {
	c := map[string]any{"dataFato": fato, "penaAnos": anos, "reincidencia": "primario"}
	for k, v := range extras {
		c[k] = v
	}
	return c
}

func diasCorridos(f map[string]any) map[string]any {
	f["modoDeContagem"] = "dias_corridos"
	return f
}

// TestVariasCondenacoes: Σ floor(pct × pena) por condenação (cenário 31): 16% de 730 (116) + 25% de 2.190 (547).
func TestVariasCondenacoes(t *testing.T) {
	r := calcular(t, diasCorridos(map[string]any{"dataInicio": "2026-07-01", "condenacoes": []any{
		cond("2021-03-01", 2, nil), cond("2026-06-01", 6, map[string]any{"violencia": true})}}))
	l := linha(t, tabela(t, r, "datas"), "1ª progressão")
	if l["data"] != "2028-04-23" || !strings.Contains(l["observacao"], "663 dias") {
		t.Errorf("1ª progressão = %v", l)
	}
	tc := tabela(t, r, "condenacoes")
	if p := *tc.Linhas[0].Valores["percentual"]; p != "16%" {
		t.Errorf("1ª condenação = %s, quer 16%%", p)
	}
	if p := *tc.Linhas[1].Valores["percentual"]; p != "25%" {
		t.Errorf("2ª condenação = %s, quer 25%%", p)
	}
}

// TestVedacaoLivramento (cenário 33): hediondo com morte veda o livramento, e o resumo diz "Vedado…".
func TestVedacaoLivramento(t *testing.T) {
	r := calcular(t, map[string]any{"dataInicio": "2026-07-01", "condenacoes": []any{
		cond("2026-06-01", 20, map[string]any{"hediondo": true, "resultadoMorte": true, "violencia": true})}})
	l := linha(t, tabela(t, r, "datas"), "Livramento")
	if l["data"] != "" || !strings.HasPrefix(l["observacao"], "vedado") {
		t.Errorf("livramento = %v", l)
	}
	achou := false
	for _, i := range r.Resumo {
		achou = achou || (i.Chave == "status" && strings.HasPrefix(i.Valor, "Vedado"))
	}
	if !achou {
		t.Error("resumo sem status Vedado")
	}
}

// TestLimiteArt75: término limitado a 40 anos (fato desde 23/01/2020) ou 30 (fatos anteriores); progressão sobre o total.
func TestLimiteArt75(t *testing.T) {
	r := calcular(t, diasCorridos(map[string]any{"dataInicio": "2026-01-01",
		"condenacoes": []any{cond("2021-01-01", 50, nil)}}))
	l := linha(t, tabela(t, r, "datas"), "Término")
	if l["data"] != "2065-12-21" || !strings.Contains(l["observacao"], "40 anos") {
		t.Errorf("término 40 = %v", l)
	}
	r = calcular(t, diasCorridos(map[string]any{"dataInicio": "2019-06-01",
		"condenacoes": []any{cond("2019-01-01", 35, map[string]any{"violencia": true})}}))
	conferir(t, "limite 30", datas(t, tabela(t, r, "datas"), "1ª progressão", "Término"),
		[]string{"2025-03-29", "2049-05-23"})
}

// TestDetracao: períodos sobrepostos contam uma vez (15 dias); o de outro processo com fato posterior não conta.
func TestDetracao(t *testing.T) {
	r := calcular(t, exemplo8(map[string]any{"modoDeContagem": "dias_corridos", "detracoes": []any{
		map[string]any{"de": "2026-01-10", "ate": "2026-01-19"}, map[string]any{"de": "2026-01-15", "ate": "2026-01-24"},
		map[string]any{"de": "2025-01-01", "ate": "2025-01-31", "outroProcesso": true}}}))
	if d := linha(t, tabela(t, r, "datas"), "1ª progressão")["data"]; d != "2028-08-28" {
		t.Errorf("1ª progressão com detração = %s, quer 2028-08-28", d)
	}
	if cr, _ := criterio(r, "detracaoOutroProcesso"); !strings.Contains(cr.Escolha, "31 dias não contados") {
		t.Errorf("critério da detração = %+v", cr)
	}
}

// TestRemicao: estudo 120 h = 10 + 1/3 pela conclusão = 13; 2 obras = 8; 10 dias de trabalho = 3 (resto fica).
func TestRemicao(t *testing.T) {
	r := calcular(t, exemplo8(map[string]any{"concluiuEnsino": true, "remicoes": []any{
		map[string]any{"tipo": "estudo", "quantidade": 120}, map[string]any{"tipo": "leitura", "quantidade": 2},
		map[string]any{"tipo": "trabalho", "quantidade": 10}}}))
	for _, i := range r.Resumo {
		if i.Chave == "remicao" && i.Valor != "24" {
			t.Errorf("remição = %s, quer 24", i.Valor)
		}
	}
}

// TestModoBLivramentoTermino: 1/3 de 3.360 dias-360 = 37m10d, +1 dia, −30 remidos; término 112 meses − 30.
func TestModoBLivramentoTermino(t *testing.T) {
	r := calcular(t, exemplo8(nil))
	conferir(t, "Modo B", datas(t, tabela(t, r, "datas"), "Livramento", "Término"),
		[]string{"2029-06-25", "2035-09-14"})
}

// TestFuga: 10 dias de fuga empurram a progressão e o término.
func TestFuga(t *testing.T) {
	r := calcular(t, exemplo8(map[string]any{"modoDeContagem": "dias_corridos",
		"fugas": []any{map[string]any{"evasao": "2026-09-01", "recaptura": "2026-09-11"}}}))
	conferir(t, "fuga", datas(t, tabela(t, r, "datas"), "1ª progressão", "Término"),
		[]string{"2028-09-22", "2035-09-20"})
}

// TestBaseDecisao: a 2ª progressão conta da decisão que deferiu a 1ª, sobre a remanescente nela.
func TestBaseDecisao(t *testing.T) {
	f := diasCorridos(map[string]any{"dataInicio": "2020-03-01", "baseProgressoes": "data_decisao",
		"condenacoes": []any{cond("2020-02-01", 4, map[string]any{"violencia": true})},
		"progressoes": []any{map[string]any{"data": "2021-04-01"}}})
	conferir(t, "decisão", datas(t, tabela(t, calcular(t, f), "datas"), "1ª progressão", "2ª progressão"),
		[]string{"2021-02-28", "2021-12-22"})
}

func TestErrosDeCampo(t *testing.T) {
	muitas := make([]any, 31)
	for i := range muitas {
		muitas[i] = roubo8
	}
	casos := []struct {
		nome, campo string
		f           map[string]any
	}{
		{"sem condenação", "condenacoes", map[string]any{"dataInicio": "2026-06-15"}},
		{"acima de 30", "condenacoes", exemplo8(map[string]any{"condenacoes": muitas})},
		{"fato depois da prisão", "condenacoes[0].dataFato", exemplo8(map[string]any{"dataInicio": "2026-06-01"})},
		{"sem início", "dataInicio", exemplo8(map[string]any{"dataInicio": ""})},
		{"perda acima de 1/3", "faltasGraves[0].diasPerdidos", exemplo8(map[string]any{"faltasGraves": []any{
			map[string]any{"data": "2026-10-01", "perdaRemicao": "informada", "diasPerdidos": 11}}})},
		{"1/8 com violência", "progressaoEspecial", exemplo8(map[string]any{"progressaoEspecial": true})},
		{"tipo errado", "condenacoes[0].hediondo", exemplo8(map[string]any{"condenacoes": []any{
			map[string]any{"dataFato": "2026-06-10", "penaAnos": 1, "hediondo": "sim"}}})},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if e := erroDe(t, c.f); e.Campo != c.campo {
				t.Errorf("campo = %s (%s), quer %s", e.Campo, e.Motivo, c.campo)
			}
		})
	}
}

// TestRemicaoDepoisDaFaltaGrave (LEP arts. 127 e 128): 8 anos (2.920 dias), 25%, falta em 10/01/2023 com 365 dias
// cumpridos; remanescente 2.555, requisito 638 → 08/10/2024. A remição posterior conta inteira como pena cumprida.
func TestRemicaoDepoisDaFaltaGrave(t *testing.T) {
	casos := []struct{ nome, remicao, primeira, segunda string }{
		// caso da revisão de 26/12/2026: 97 dias adiantam 97; saía 14/09/2024, 73 dias a mais de prisão
		{"depois da falta", "2024-06-01", "2024-07-03", "2025-10-25"},
		{"no dia da falta reduz o remanescente", "2023-01-10", "2024-09-14", "2025-12-19"},
		{"no dia seguinte à falta", "2023-01-11", "2024-07-03", "2025-10-25"},
		// lançada dentro dos 97 dias finais: o requisito se cumpre no dia dela
		{"perto do requisito", "2024-10-01", "2024-10-01", "2025-12-31"},
		{"depois da 1ª progressão vale só na 2ª", "2024-10-10", "2024-10-08", "2025-10-25"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := calcular(t, diasCorridos(map[string]any{"dataInicio": "2022-01-10",
				"condenacoes":  []any{cond("2022-01-01", 8, map[string]any{"violencia": true})},
				"faltasGraves": []any{map[string]any{"data": "2023-01-10", "perdaRemicao": "nenhuma"}},
				"remicoes":     []any{map[string]any{"tipo": "dias_reconhecidos", "quantidade": 97, "data": c.remicao}}}))
			conferir(t, c.nome, datas(t, tabela(t, r, "datas"), "1ª progressão", "2ª progressão", "Término"),
				[]string{c.primeira, c.segunda, "2029-10-02"})
			if avisou := strings.Contains(strings.Join(r.Avisos, "|"), "REsp 1.517.936"); avisou != (c.remicao > "2023-01-10") {
				t.Errorf("aviso da data da remição = %v (remição em %s)", avisou, c.remicao)
			}
		})
	}
}
