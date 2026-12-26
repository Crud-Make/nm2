package execucao

import (
	"strings"
	"testing"
)

var eventos = []string{"1ª progressão", "2ª progressão", "Livramento", "Término"}

// TestExemplo8ModoA é o cenário 30: o exemplo resolvido de criminal.md §8 em dias corridos.
func TestExemplo8ModoA(t *testing.T) {
	r := calcular(t, exemplo8(map[string]any{"modoDeContagem": "dias_corridos"}))
	conferir(t, "Modo A", datas(t, tabela(t, r, "datas"), eventos...),
		[]string{"2028-09-12", "2030-06-12", "2029-06-24", "2035-09-10"})
	// No padrão (calendário) o Modo A sai igual, como conferência à parte.
	r = calcular(t, exemplo8(nil))
	conferir(t, "conferência", datas(t, tabela(t, r, "conferencia"), eventos...),
		[]string{"2028-09-12", "2030-06-12", "2029-06-24", "2035-09-10"})
}

// TestExemplo8FaltaGrave: falta em 01/03/2028, sem perda de remição, reinicia a 1ª progressão para 16/01/2030.
func TestExemplo8FaltaGrave(t *testing.T) {
	r := calcular(t, exemplo8(map[string]any{"modoDeContagem": "dias_corridos",
		"faltasGraves": []any{map[string]any{"data": "2028-03-01", "perdaRemicao": "nenhuma"}}}))
	l := linha(t, tabela(t, r, "datas"), "1ª progressão")
	if l["data"] != "2030-01-16" {
		t.Errorf("1ª progressão com falta = %s, quer 2030-01-16", l["data"])
	}
	if !strings.Contains(l["observacao"], "falta grave de 2028-03-01") {
		t.Errorf("observação sem a falta: %q", l["observacao"])
	}
}

// TestFaltaGravePerdaPadrao: o padrão tira 1/3 dos 30 remidos (10 dias): remanescente 2.760, 25% = 690.
func TestFaltaGravePerdaPadrao(t *testing.T) {
	r := calcular(t, exemplo8(map[string]any{"modoDeContagem": "dias_corridos",
		"faltasGraves": []any{map[string]any{"data": "2028-03-01"}}}))
	tb := tabela(t, r, "datas")
	conferir(t, "perda 1/3", datas(t, tb, "1ª progressão", "Término", "Livramento"),
		[]string{"2030-01-19", "2035-09-20", "2029-07-04"})
	cr, _ := criterio(r, "perdaRemicao")
	if !cr.Padrao || !strings.Contains(cr.Escolha, "10 dias") {
		t.Errorf("critério da perda = %+v", cr)
	}
}

// TestExemplo8ModoB: o calendário é o padrão; 1ª progressão 14/09/2028 (criminal.md §8, conferência Modo B).
func TestExemplo8ModoB(t *testing.T) {
	r := calcular(t, exemplo8(nil))
	if d := linha(t, tabela(t, r, "datas"), "1ª progressão")["data"]; d != "2028-09-14" {
		t.Errorf("Modo B 1ª progressão = %s, quer 2028-09-14", d)
	}
	if cr, _ := criterio(r, "modoDeContagem"); !cr.Padrao || !strings.Contains(cr.Fonte, "CNJ") {
		t.Errorf("critério do modo = %+v", cr)
	}
	if !strings.HasPrefix(tabela(t, r, "conferencia").Titulo, "Conferência: dias corridos") {
		t.Error("conferência não é o Modo A")
	}
}

func TestAvisoFixoCriminal(t *testing.T) {
	r := calcular(t, exemplo8(nil))
	todos := strings.Join(r.Avisos, " | ")
	if !strings.Contains(todos, "Critérios adotados") || !strings.Contains(todos, "exame criminológico") {
		t.Errorf("avisos = %v", r.Avisos)
	}
	if r.Tipo != "criminal_execucao" || r.Situacao != "em_conferencia" || len(r.Indices) != 0 {
		t.Errorf("cabeçalho do resultado = %s %s", r.Tipo, r.Situacao)
	}
}

func TestCatalogo(t *testing.T) {
	tp := Novo().Tipo()
	grupos := tp.Grupos
	if tp.Area != "criminal" || grupos[len(grupos)-1].Campos[0].Chave != "observacoes" {
		t.Fatalf("observações não é o último: %+v", grupos[len(grupos)-1])
	}
	chaves := map[string]bool{}
	for _, g := range grupos {
		for _, c := range g.Campos {
			chaves[c.Chave] = true
			for _, i := range c.Itens {
				chaves[c.Chave+"."+i.Chave] = true
			}
		}
	}
	for _, k := range []string{"numeroProcesso", "vara", "autor", "reu", "condenacoes.penaAnos", "condenacoes.penaMeses",
		"condenacoes.penaDias", "dataInicio", "detracoes.de", "remicoes.quantidade", "faltasGraves.data",
		"fugas.evasao", "progressoes.data", "modoDeContagem", "baseProgressoes"} {
		if !chaves[k] {
			t.Errorf("catálogo sem %s", k)
		}
	}
}
