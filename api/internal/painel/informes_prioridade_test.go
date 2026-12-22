package painel

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Spec 095, critérios 1 a 3: prioridade (ordem, padrão, inválida) e PATCH do informe.

func corpoComPrioridade(texto, prioridade string) string {
	b, _ := json.Marshal(map[string]string{"texto": texto, "prioridade": prioridade})
	return string(b)
}

func (m mesaLembretes) criarInforme(t *testing.T, corpo string) Informe {
	t.Helper()
	rec := m.pedir(t, "admin", http.MethodPost, "/v1/informes", corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	var i Informe
	if err := json.Unmarshal(rec.Body.Bytes(), &i); err != nil {
		t.Fatal(err)
	}
	return i
}

func TestInformes_PrioridadeOrdenaPadraoNormalEInvalida422(t *testing.T) {
	m := novaMesaInformes(t)
	for _, c := range []struct{ texto, prioridade string }{
		{"pode esperar", PodeEsperar}, {"normal antigo", ""}, {"urgente", Urgente},
		{"normal novo", Normal}, {"extremo", ExtremamenteUrgente},
	} {
		i := m.criarInforme(t, corpoComPrioridade(c.texto, c.prioridade))
		if quero := map[bool]string{true: Normal, false: c.prioridade}[c.prioridade == ""]; i.Prioridade != quero {
			t.Fatalf("%q: prioridade %q, quero %q", c.texto, i.Prioridade, quero)
		}
	}
	var ordem []string
	for _, i := range m.listarInformes(t, "ana") {
		ordem = append(ordem, i.Texto)
	}
	quero := []string{"extremo", "urgente", "normal novo", "normal antigo", "pode esperar"}
	if len(ordem) != len(quero) {
		t.Fatalf("ordem = %v, quero %v", ordem, quero)
	}
	for k := range quero {
		if ordem[k] != quero[k] {
			t.Fatalf("ordem = %v, quero %v", ordem, quero)
		}
	}
	for _, p := range []string{"altissima", "URGENTE", " "} {
		if rec := m.pedir(t, "admin", http.MethodPost, "/v1/informes", corpoComPrioridade("oi", p)); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("prioridade %q = %d", p, rec.Code)
		}
	}
}

func TestInformes_ListaAteDoze(t *testing.T) {
	m := novaMesaInformes(t)
	for range 13 {
		m.criarInforme(t, corpoInforme("recado"))
	}
	if is := m.listarInformes(t, "ana"); len(is) != 12 {
		t.Fatalf("lista %d, quero 12", len(is))
	}
}

func TestInformes_Alterar(t *testing.T) {
	m := novaMesaInformes(t)
	i := m.criarInforme(t, corpoInforme("Reunião às 14h"))
	caminho := "/v1/informes/" + i.ID.String()
	casos := []struct {
		nome, quem, corpo string
		codigo            int
	}{
		{"atendente", "ana", `{"prioridade":"urgente"}`, http.StatusForbidden},
		{"outro tenant", "outro", `{"prioridade":"urgente"}`, http.StatusNotFound},
		{"vazio", "admin", `{}`, http.StatusUnprocessableEntity},
		{"prioridade inválida", "admin", `{"prioridade":"agora"}`, http.StatusUnprocessableEntity},
		{"texto vazio", "admin", `{"texto":"  "}`, http.StatusUnprocessableEntity},
		{"campo desconhecido", "admin", `{"cor":"azul"}`, http.StatusBadRequest},
		{"id que não é uuid", "admin", `{"prioridade":"urgente"}`, http.StatusNotFound},
	}
	for _, c := range casos {
		alvo := caminho
		if c.nome == "id que não é uuid" {
			alvo = "/v1/informes/abc"
		}
		if rec := m.pedir(t, c.quem, http.MethodPatch, alvo, c.corpo); rec.Code != c.codigo {
			t.Fatalf("%s = %d %s, quero %d", c.nome, rec.Code, rec.Body, c.codigo)
		}
	}
	rec := m.pedir(t, "admin", http.MethodPatch, caminho, `{"prioridade":"extremamente_urgente"}`)
	var alterado Informe
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &alterado) != nil ||
		alterado.Prioridade != ExtremamenteUrgente || alterado.Texto != "Reunião às 14h" || alterado.AutorNome != "Rita Admin" {
		t.Fatalf("só prioridade = %d %s", rec.Code, rec.Body)
	}
	rec = m.pedir(t, "admin", http.MethodPatch, caminho, `{"texto":"Reunião às 15h"}`)
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &alterado) != nil ||
		alterado.Texto != "Reunião às 15h" || alterado.Prioridade != ExtremamenteUrgente {
		t.Fatalf("só texto = %d %s", rec.Code, rec.Body)
	}
	if rec := m.pedir(t, "admin", http.MethodPost, caminho+"/encerrar", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("encerrar = %d", rec.Code)
	}
	if rec := m.pedir(t, "admin", http.MethodPatch, caminho, `{"prioridade":"urgente"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("encerrado = %d", rec.Code)
	}
}
