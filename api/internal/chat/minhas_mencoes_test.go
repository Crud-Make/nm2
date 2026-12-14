package chat

import (
	"net/http"
	"testing"
)

// marcacoes lê GET /v1/chat/mencoes de quem e devolve o total e os trechos.
func (m mesa) marcacoes(t *testing.T, quem string) (float64, []string) {
	t.Helper()
	st, d := m.pedir(t, quem, http.MethodGet, "/v1/chat/mencoes", "")
	if st != http.StatusOK {
		t.Fatalf("mencoes de %s = %d %v", quem, st, d)
	}
	var trechos []string
	for _, i := range d["itens"].([]any) {
		item := i.(map[string]any)
		trechos = append(trechos, item["trecho"].(string))
		if item["conversa"] != "Prazos" || item["autor"].(map[string]any)["nome"] == "" {
			t.Errorf("item = %v, quero a conversa e o autor", item)
		}
	}
	return d["total"].(float64), trechos
}

// Spec 070, cenário 10: só quem foi marcado vê; ler a conversa zera; @todos marca todos menos o autor; outro tenant não vê.
func TestChat_MinhasMencoes(t *testing.T) {
	m := novaMesa(t)
	g := m.grupo(t, "ana", "bia", "caio")
	m.enviar(t, "ana", g, "sem menção", "01900000-0000-7000-8000-000000000101")
	if st, d := m.enviar(t, "ana", g, "@bia precisa do laudo até sexta", "01900000-0000-7000-8000-000000000102"); st != http.StatusCreated {
		t.Fatalf("enviar = %d %v", st, d)
	}
	if n, tr := m.marcacoes(t, "bia"); n != 1 || len(tr) != 1 || tr[0] != "@bia precisa do laudo até sexta" {
		t.Errorf("bia = %v %v, quero a marcação", n, tr)
	}
	for _, quem := range []string{"ana", "caio", "beto"} {
		if n, tr := m.marcacoes(t, quem); n != 0 || len(tr) != 0 {
			t.Errorf("%s vê marcação de outro: %v %v", quem, n, tr)
		}
	}
	if st, _ := m.pedir(t, "bia", http.MethodPost, "/v1/chat/conversas/"+g+"/lida", ""); st/100 != 2 {
		t.Fatalf("lida = %d", st)
	}
	if n, _ := m.marcacoes(t, "bia"); n != 0 {
		t.Errorf("depois de ler, bia = %v, quero 0", n)
	}
	m.enviar(t, "bia", g, "@todos reunião às 10h", "01900000-0000-7000-8000-000000000104")
	for quem, quero := range map[string]float64{"ana": 1, "caio": 1, "bia": 0, "beto": 0} {
		if n, _ := m.marcacoes(t, quem); n != quero {
			t.Errorf("@todos para %s = %v, quero %v", quem, n, quero)
		}
	}
}
