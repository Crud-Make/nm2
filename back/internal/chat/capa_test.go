package chat

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

var pngDeTeste = []byte("\x89PNG\r\n\x1a\n0123456789abcdef")

// enviarCapa manda o multipart com o campo arquivo e devolve o status, o corpo e o tipo da resposta.
func (m mesa) enviarCapa(t *testing.T, token, conversa string, dados []byte) (int, map[string]any) {
	t.Helper()
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	parte, err := mw.CreateFormFile("arquivo", "capa.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parte.Write(dados); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/v1/chat/conversas/"+conversa+"/capa", &corpo)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func (m mesa) verCapa(t *testing.T, token, conversa string) (int, []byte) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/chat/conversas/"+conversa+"/capa", nil)
	r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	return w.Code, w.Body.Bytes()
}

// Itens 8 e 9: trocar a capa grava a imagem, tira a velha e a conversa passa a dizer temCapa; quem participa a vê.
func TestChat_Capa(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	if st, _ := m.verCapa(t, "bia", conversa); st != http.StatusNotFound {
		t.Errorf("sem capa = %d, quero 404", st)
	}
	for range 2 {
		if st, d := m.enviarCapa(t, "ana", conversa, pngDeTeste); st != http.StatusOK || d["temCapa"] != true {
			t.Fatalf("trocar capa = %d %v", st, d)
		}
	}
	st, corpo := m.verCapa(t, "bia", conversa)
	if st != http.StatusOK || !bytes.Equal(corpo, pngDeTeste) {
		t.Errorf("ver capa = %d (%d bytes)", st, len(corpo))
	}
	var midias int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM midias WHERE tenant_id = (SELECT tenant_id FROM usuarios WHERE id = $1)`,
		m.usuario["ana"]).Scan(&midias); err != nil || midias != 1 {
		t.Errorf("mídias = %d (%v), quero 1: a capa velha sai", midias, err)
	}
}

// Item 9: só imagem (422), até 3 MB (413); direta não tem capa (422).
func TestChat_CapaRegras(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	if st, _ := m.enviarCapa(t, "ana", conversa, []byte("%PDF-1.4 não é imagem")); st != http.StatusUnprocessableEntity {
		t.Errorf("não imagem = %d, quero 422", st)
	}
	grande := append(append([]byte{}, pngDeTeste...), bytes.Repeat([]byte("a"), capaMaxima)...)
	if st, _ := m.enviarCapa(t, "ana", conversa, grande); st != http.StatusRequestEntityTooLarge {
		t.Errorf("acima de 3 MB = %d, quero 413", st)
	}
	_, d := m.pedir(t, "ana", http.MethodPost, "/v1/chat/diretas", `{"usuarioId":"`+m.usuario["bia"].String()+`"}`)
	if st, _ := m.enviarCapa(t, "ana", d["id"].(string), pngDeTeste); st != http.StatusUnprocessableEntity {
		t.Errorf("capa na direta = %d, quero 422", st)
	}
}

// Não participante e outro escritório recebem 404 na troca e na leitura; sem sessão, 401.
func TestChat_CapaSoParticipante(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	if st, _ := m.enviarCapa(t, "ana", conversa, pngDeTeste); st != http.StatusOK {
		t.Fatalf("trocar capa = %d", st)
	}
	for _, quem := range []string{"caio", "beto"} {
		if st, _ := m.enviarCapa(t, quem, conversa, pngDeTeste); st != http.StatusNotFound {
			t.Errorf("%s troca = %d, quero 404", quem, st)
		}
		if st, _ := m.verCapa(t, quem, conversa); st != http.StatusNotFound {
			t.Errorf("%s vê = %d, quero 404", quem, st)
		}
	}
	if st, _ := m.enviarCapa(t, "", conversa, pngDeTeste); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
}
