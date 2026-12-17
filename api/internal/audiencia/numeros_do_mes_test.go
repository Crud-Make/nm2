package audiencia

import (
	"fmt"
	"math"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Spec 080: título livre na criação e na edição, números do mês do painel, 401, 400 e isolamento de tenant.

func TestAudiencias_Titulo(t *testing.T) {
	p := novaPauta(t)
	d := p.cadastrar(t, "a", "una", time.Now().Add(72*time.Hour), `,"titulo":"  Instrução do caso da obra  "`)
	if d["titulo"] != "Instrução do caso da obra" {
		t.Fatalf("criar com título = %v", d["titulo"])
	}
	if _, l := p.pedir(t, "a", http.MethodGet, "/v1/audiencias", ""); itens(l)[0].(map[string]any)["titulo"] != d["titulo"] {
		t.Errorf("lista sem o título: %v", l)
	}
	caminho := "/v1/audiencias/" + d["id"].(string)
	if _, e := p.pedir(t, "a", http.MethodPatch, caminho, `{"local":"Fórum"}`); e["titulo"] != d["titulo"] {
		t.Errorf("PATCH sem título mexeu nele: %v", e["titulo"])
	}
	if _, e := p.pedir(t, "a", http.MethodPatch, caminho, `{"titulo":"Audiência de instrução"}`); e["titulo"] != "Audiência de instrução" {
		t.Errorf("editar título = %v", e["titulo"])
	}
	for _, limpa := range []string{`{"titulo":"  "}`, `{"titulo":null}`} {
		p.pedir(t, "a", http.MethodPatch, caminho, `{"titulo":"x"}`)
		if _, e := p.pedir(t, "a", http.MethodPatch, caminho, limpa); e["titulo"] != nil {
			t.Errorf("%s não limpou: %v", limpa, e["titulo"])
		}
	}
	longo := `{"titulo":"` + strings.Repeat("á", 201) + `"}`
	if st, e := p.pedir(t, "a", http.MethodPatch, caminho, longo); st != http.StatusUnprocessableEntity || e["title"] != tituloTitulo {
		t.Errorf("editar 201 caracteres = %d %v", st, e)
	}
	corpo := `{"clienteId":"` + p.cliente["a"].String() + `","tipo":"una","dataHora":"2030-01-01T10:00:00Z","titulo":"` + strings.Repeat("a", 201) + `"}`
	if st, e := p.pedir(t, "a", http.MethodPost, "/v1/audiencias", corpo); st != http.StatusUnprocessableEntity || e["title"] != tituloTitulo {
		t.Errorf("criar 201 caracteres = %d %v", st, e)
	}
	if sem := p.cadastrar(t, "a", "una", time.Now().Add(96*time.Hour), `,"titulo":"   "`); sem["titulo"] != nil {
		t.Errorf("título só de espaços gravou: %v", sem["titulo"])
	}
}

// em devolve o instante no fuso do escritório (-03:00).
func em(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s+"-03:00")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func (p pauta) mudar(t *testing.T, d map[string]any, corpo string) {
	t.Helper()
	if st, e := p.pedir(t, "a", http.MethodPatch, "/v1/audiencias/"+d["id"].(string), corpo); st != http.StatusOK {
		t.Fatalf("editar %s = %d %v", corpo, st, e)
	}
}

func TestAudiencias_NumerosDoMes(t *testing.T) {
	p := novaPauta(t)
	p.cadastrar(t, "a", "una", em(t, "2030-03-05T10:00:00"), "") // agendada, mas antes de agora
	comLink := p.cadastrar(t, "a", "conciliacao", em(t, "2030-03-15T10:00:00"), `,"link":"https://sala"`)
	soLocal := p.cadastrar(t, "a", "conciliacao", em(t, "2030-03-20T14:00:00"), `,"local":"Fórum"`)
	ultimoDia := p.cadastrar(t, "a", "una", em(t, "2030-03-31T23:30:00"), "") // já é abril em UTC
	p.mudar(t, p.cadastrar(t, "a", "inicial", em(t, "2030-03-12T09:00:00"), ""), `{"status":"cancelada"}`)
	p.mudar(t, p.cadastrar(t, "a", "una", em(t, "2030-03-02T09:00:00"), ""), `{"status":"realizada"}`)
	p.cadastrar(t, "a", "una", em(t, "2030-04-01T00:30:00"), "")
	p.cadastrar(t, "b", "una", em(t, "2030-03-16T10:00:00"), "")
	for _, i := range barema(comLink) {
		if i["rotulo"] == ItemClienteCiente {
			p.pedir(t, "a", http.MethodPatch, "/v1/itens-barema-audiencia/"+i["id"].(string), `{"status":"concluido"}`)
		}
	}
	p.testemunha(t, "a", soLocal["id"].(string), `{"nome":"João"}`)
	inicio := em(t, "2030-03-01T00:00:00")
	n, err := ContarMes(t.Context(), p.pool, p.tenant["a"], inicio, em(t, "2030-03-10T12:00:00"))
	if err != nil {
		t.Fatal(err)
	}
	quero := NumerosDoMes{Mes: "2030-03", Total: 5, Faltam: 3, Realizadas: 1, Canceladas: 1, ComLink: 1, SoLocal: 1,
		SemLocalNemLink: 1, ClienteCiente: 1, ClienteNaoCiente: 2, TestemunhasPendentes: 1, PreparoCompleto: 0,
		PreparoMedio: p.preparoMedio(t, comLink, soLocal, ultimoDia), PorTipo: []PorTipo{{"una", 3}, {"conciliacao", 2}}}
	for d := 1; d <= 31; d++ { // as do dia 12 (cancelada) e de 1º de abril ficam fora
		dia := PorDia{Dia: fmt.Sprintf("2030-03-%02d", d)}
		if d == 2 || d == 5 || d == 15 || d == 20 || d == 31 {
			dia.Quantas = 1
		}
		quero.PorDia = append(quero.PorDia, dia)
	}
	n.somaPreparo, n.tipos = 0, nil
	if !reflect.DeepEqual(n, quero) {
		t.Errorf("números = %+v, quero %+v", n, quero)
	}
	if b, _ := ContarMes(t.Context(), p.pool, p.tenant["b"], inicio, inicio); b.Total != 1 || b.Faltam != 1 {
		t.Errorf("escritório B = %+v, quero só a dele", b)
	}
}

// preparoMedio é a média, arredondada, do preparo que o detalhe mostra.
func (p pauta) preparoMedio(t *testing.T, ds ...map[string]any) int {
	t.Helper()
	soma := 0.0
	for _, d := range ds {
		_, v := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/"+d["id"].(string), "")
		soma += v["preparo"].(float64)
	}
	return int(math.Round(soma / float64(len(ds))))
}

func TestAudiencias_NumerosDoMesHTTP(t *testing.T) {
	p := novaPauta(t)
	p.cadastrar(t, "a", "una", em(t, "2030-05-10T10:00:00"), "")
	if st, _ := p.pedir(t, "", http.MethodGet, "/v1/audiencias/numeros-do-mes?mes=2030-05", ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	for _, mes := range []string{"", "2030-5", "2030-13", "2030-00", "maio"} {
		if st, _ := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/numeros-do-mes?mes="+mes, ""); st != http.StatusBadRequest {
			t.Errorf("mes=%q = %d, quero 400", mes, st)
		}
	}
	st, n := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/numeros-do-mes?mes=2030-05", "")
	if st != http.StatusOK || n["mes"] != "2030-05" || n["total"] != float64(1) || n["faltam"] != float64(1) || len(n["porDia"].([]any)) != 31 {
		t.Errorf("A = %d %v", st, n)
	}
	if _, n := p.pedir(t, "b", http.MethodGet, "/v1/audiencias/numeros-do-mes?mes=2030-05", ""); n["total"] != float64(0) || len(n["porTipo"].([]any)) != 0 {
		t.Errorf("B vê a do A: %v", n)
	}
}
