package funil

import (
	"net/http"
	"testing"
)

// Histórico de etapas: mover, perder e reabrir deixam uma linha cada; 401 sem sessão e 404 de outro escritório.
func TestHistoricoEtapas(t *testing.T) {
	m := novaMesa(t)
	maria := m.lead(t, "a", "Maria Souza", "5511999990001", "lead_novo")
	caminho := "/v1/contatos/" + maria + "/historico-etapas"
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+maria+"/etapa-funil",
		`{"de":"`+m.etapa(t, "a", "lead_novo")+`","para":"`+m.etapa(t, "a", "qualificacao")+`"}`); st/100 != 2 {
		t.Fatalf("mover = %d", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+maria+"/perda", `{"motivo":"preco"}`); st/100 != 2 {
		t.Fatalf("perder = %d", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodDelete, "/v1/contatos/"+maria+"/perda", ""); st/100 != 2 {
		t.Fatalf("reabrir = %d", st)
	}
	if st, _ := m.pedir(t, "", http.MethodGet, caminho, ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if st, _ := m.pedir(t, "b", http.MethodGet, caminho, ""); st != http.StatusNotFound {
		t.Errorf("outro escritório = %d, quero 404", st)
	}
	st, d := m.pedir(t, "a", http.MethodGet, caminho, "")
	itens, _ := d["itens"].([]any)
	if st != http.StatusOK || len(itens) != 3 {
		t.Fatalf("histórico = %d %v, quero 3 trocas", st, d)
	}
	if ult := itens[0].(map[string]any); ult["motivo"] != "reaberto" || ult["movidoPorNome"] == nil {
		t.Errorf("última troca = %v", ult)
	}
	if mv := itens[2].(map[string]any); mv["etapaDeRotulo"] == nil || mv["etapaParaRotulo"] == nil {
		t.Errorf("mover sem rótulos = %v", mv)
	}
}
