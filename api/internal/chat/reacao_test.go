package chat

import (
	"net/http"
	"net/url"
	"testing"
)

// Item 14: uma reação por pessoa, emoji e mensagem; PUT e DELETE repetidos não mudam nada; vem no GET de mensagens.
func TestChat_Reacao(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	_, msg := m.enviar(t, "ana", conversa, "Prazo amanhã", "0193a5c0-0000-7000-8000-0000000000a1")
	caminho := func(emoji string) string {
		return "/v1/chat/mensagens/" + msg["id"].(string) + "/reacoes/" + url.PathEscape(emoji)
	}
	for _, p := range [][2]string{{"ana", http.MethodPut}, {"ana", http.MethodPut}, {"bia", http.MethodPut}, {"bia", http.MethodDelete}, {"bia", http.MethodDelete}, {"bia", http.MethodPut}} {
		if st, d := m.pedir(t, p[0], p[1], caminho("👍"), ""); st != http.StatusNoContent {
			t.Fatalf("%s %s = %d %v, quero 204", p[0], p[1], st, d)
		}
	}
	if st, _ := m.pedir(t, "ana", http.MethodPut, caminho("✅"), ""); st != http.StatusNoContent {
		t.Fatalf("segundo emoji = %d", st)
	}
	_, pagina := m.pedir(t, "bia", http.MethodGet, "/v1/chat/conversas/"+conversa+"/mensagens", "")
	reacoes := pagina["itens"].([]any)[0].(map[string]any)["reacoes"].([]any)
	if len(reacoes) != 2 {
		t.Fatalf("reações = %v, quero 👍 e ✅", reacoes)
	}
	joinha := reacoes[0].(map[string]any)
	quem := joinha["usuarioIds"].([]any)
	if joinha["emoji"] != "👍" || len(quem) != 2 || quem[0] != m.usuario["ana"].String() || quem[1] != m.usuario["bia"].String() {
		t.Errorf("👍 = %v, quero ana e bia nessa ordem", joinha)
	}
	if st, _ := m.pedir(t, "ana", http.MethodPut, caminho("🔥"), ""); st != http.StatusUnprocessableEntity {
		t.Errorf("emoji fora dos 7 = %d, quero 422", st)
	}
	var linhas int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM chat_reacoes WHERE tenant_id = (SELECT tenant_id FROM usuarios WHERE id = $1)`,
		m.usuario["ana"]).Scan(&linhas); err != nil || linhas != 3 {
		t.Errorf("linhas = %d (%v), quero 3", linhas, err)
	}
}

// Não participante e outro escritório recebem 404, antes de olhar o emoji; sem sessão, 401.
func TestChat_ReacaoSoParticipante(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	_, msg := m.enviar(t, "ana", conversa, "Só nosso", "0193a5c0-0000-7000-8000-0000000000a2")
	caminho := "/v1/chat/mensagens/" + msg["id"].(string) + "/reacoes/" + url.PathEscape("🔥")
	for _, quem := range []string{"caio", "beto"} {
		for _, metodo := range []string{http.MethodPut, http.MethodDelete} {
			if st, _ := m.pedir(t, quem, metodo, caminho, ""); st != http.StatusNotFound {
				t.Errorf("%s %s = %d, quero 404", quem, metodo, st)
			}
		}
	}
	if st, _ := m.pedir(t, "ana", http.MethodPut, "/v1/chat/mensagens/nao-uuid/reacoes/x", ""); st != http.StatusNotFound {
		t.Errorf("id inválido = %d, quero 404", st)
	}
	if st, _ := m.pedir(t, "", http.MethodPut, caminho, ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
}
