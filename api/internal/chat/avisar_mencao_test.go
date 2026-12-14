package chat

import (
	"net/http"
	"testing"
)

// avisosDeMencao lê os avisos chat_mencao abertos da conversa no tenant de quem.
func (m mesa) avisosDeMencao(t *testing.T, quem, conversa string) []string {
	t.Helper()
	linhas, err := m.pool.Query(t.Context(), `SELECT titulo FROM avisos WHERE tipo = 'chat_mencao' AND status = 'aberto'
		AND tenant_id = $1 AND ref_id = $2`, m.tenantDe(t, quem), conversa)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	var out []string
	for linhas.Next() {
		var s string
		if err := linhas.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

// Spec 070, item 10: marcar alguém abre o aviso com quem marcou e só os marcados; @todos marca todos menos o autor;
// o outro tenant não vê.
func TestChat_MencaoAvisa(t *testing.T) {
	m := novaMesa(t)
	g := m.grupo(t, "ana", "bia", "caio")
	if st, d := m.enviar(t, "ana", g, "sem menção", "01900000-0000-7000-8000-000000000101"); st != http.StatusCreated {
		t.Fatalf("enviar = %d %v", st, d)
	}
	if a := m.avisosDeMencao(t, "ana", g); len(a) != 0 {
		t.Errorf("sem menção abriu aviso: %v", a)
	}
	m.enviar(t, "ana", g, "@bia precisa do laudo até sexta", "01900000-0000-7000-8000-000000000102")
	if a := m.avisosDeMencao(t, "ana", g); len(a) != 1 || a[0] != "Ana Paula marcou Bia Souza em Prazos" {
		t.Errorf("menção a bia = %v, quero só ela no aviso", a)
	}
	m.enviar(t, "ana", g, "@ana lembrete para mim", "01900000-0000-7000-8000-000000000103")
	if a := m.avisosDeMencao(t, "ana", g); len(a) != 1 || a[0] != "Ana Paula marcou Bia Souza em Prazos" {
		t.Errorf("marcar a si mesma trocou o aviso: %v", a)
	}
	m.enviar(t, "bia", g, "@todos reunião às 10h", "01900000-0000-7000-8000-000000000104")
	if a := m.avisosDeMencao(t, "bia", g); len(a) != 1 || a[0] != "Bia Souza marcou Ana Paula, Caio Lima em Prazos" {
		t.Errorf("@todos = %v, quero todos menos a autora", a)
	}
	var corpo string
	if err := m.pool.QueryRow(t.Context(), `SELECT corpo FROM avisos WHERE tipo = 'chat_mencao' AND status = 'aberto' AND ref_id = $1`,
		g).Scan(&corpo); err != nil || corpo != "“@todos reunião às 10h”" {
		t.Errorf("corpo = %q (%v), quero o começo do texto", corpo, err)
	}
	if a := m.avisosDeMencao(t, "beto", g); len(a) != 0 {
		t.Errorf("outro tenant vê o aviso: %v", a)
	}
	if st, d := m.pedir(t, "beto", http.MethodGet, "/v1/chat/conversas/"+g+"/mensagens", ""); st != http.StatusNotFound {
		t.Errorf("beto lê a conversa = %d %v, quero 404", st, d)
	}
}
