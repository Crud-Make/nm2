package chat

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var pdfDeTeste = []byte("%PDF-1.4\n% anexo de teste do chat\n")

// enviarAnexo manda o multipart do anexo; campos vazios ficam de fora.
func (m mesa) enviarAnexo(t *testing.T, token, conversa, nome string, dados []byte, campos map[string]string) (int, map[string]any) {
	t.Helper()
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	for k, v := range campos {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	parte, err := mw.CreateFormFile("arquivo", nome)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parte.Write(dados); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/chat/conversas/"+conversa+"/mensagens/anexo", &corpo)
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

func (m mesa) baixarAnexo(t *testing.T, token, anexo string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/chat/anexos/"+anexo, nil)
	r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	return w
}

func primeiroAnexo(t *testing.T, msg map[string]any) map[string]any {
	t.Helper()
	anexos, _ := msg["anexos"].([]any)
	if len(anexos) != 1 {
		t.Fatalf("anexos = %v, quero 1", msg["anexos"])
	}
	return anexos[0].(map[string]any)
}

// Item 12: o arquivo vira mensagem com o anexo (tipo real pelos bytes); repetir o idCliente não grava de novo;
// a outra participante vê o anexo na lista e baixa o mesmo arquivo com nosniff.
func TestChat_Anexo(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	campos := map[string]string{"idCliente": "0190a8a0-0000-7000-8000-000000000001", "texto": "a petição"}
	st, msg := m.enviarAnexo(t, "ana", conversa, "../pasta/petição.pdf", pdfDeTeste, campos)
	if st != http.StatusCreated || msg["tipo"] != "arquivo" || msg["texto"] != "a petição" {
		t.Fatalf("enviar anexo = %d %v", st, msg)
	}
	a := primeiroAnexo(t, msg)
	if a["mime"] != "application/pdf" || a["nomeArquivo"] != "petição.pdf" || a["tamanho"] != float64(len(pdfDeTeste)) {
		t.Errorf("anexo = %v", a)
	}
	if st, deNovo := m.enviarAnexo(t, "ana", conversa, "petição.pdf", pdfDeTeste, campos); st != http.StatusOK || deNovo["id"] != msg["id"] {
		t.Errorf("repetir = %d %v", st, deNovo)
	}
	var linhas int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM chat_anexos WHERE tenant_id = (SELECT tenant_id FROM usuarios WHERE id = $1)`,
		m.usuario["ana"]).Scan(&linhas); err != nil || linhas != 1 {
		t.Errorf("anexos gravados = %d (%v), quero 1", linhas, err)
	}
	conferirLeitura(t, m, conversa, a["id"].(string))
}

// conferirLeitura: a outra participante vê o anexo na lista e baixa o mesmo arquivo com nosniff.
func conferirLeitura(t *testing.T, m mesa, conversa, anexo string) {
	t.Helper()
	_, pagina := m.pedir(t, "bia", http.MethodGet, "/v1/chat/conversas/"+conversa+"/mensagens", "")
	itens, _ := pagina["itens"].([]any)
	if len(itens) != 1 || primeiroAnexo(t, itens[0].(map[string]any))["id"] != anexo {
		t.Errorf("lista = %v", pagina)
	}
	w := m.baixarAnexo(t, "bia", anexo)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), pdfDeTeste) || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("baixar = %d %q", w.Code, w.Header())
	}
}

// Áudio acima de 10 minutos ou que não é gravação dá 422; arquivo acima de 25 MB dá 413; com ffmpeg, vira m4a.
func TestChat_AnexoRegras(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	longo := map[string]string{"idCliente": "0190a8a0-0000-7000-8000-000000000002", "duracaoSegundos": "601"}
	if st, _ := m.enviarAnexo(t, "ana", conversa, "a.webm", []byte("\x1a\x45\xdf\xa3webm"), longo); st != http.StatusUnprocessableEntity {
		t.Errorf("áudio de 601 s = %d, quero 422", st)
	}
	naoGravacao := map[string]string{"idCliente": "0190a8a0-0000-7000-8000-000000000003", "duracaoSegundos": "5"}
	if st, _ := m.enviarAnexo(t, "ana", conversa, "a.pdf", pdfDeTeste, naoGravacao); st != http.StatusUnprocessableEntity {
		t.Errorf("áudio que é pdf = %d, quero 422", st)
	}
	grande := append(append([]byte{}, pdfDeTeste...), bytes.Repeat([]byte("a"), anexoMaximo)...)
	if st, _ := m.enviarAnexo(t, "ana", conversa, "g.pdf", grande, map[string]string{"idCliente": "0190a8a0-0000-7000-8000-000000000004"}); st != http.StatusRequestEntityTooLarge {
		t.Errorf("acima de 25 MB = %d, quero 413", st)
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("sem ffmpeg na máquina: a conversão do áudio não foi testada")
	}
	wav := wavDeTeste()
	st, msg := m.enviarAnexo(t, "ana", conversa, "voz.wav", wav, map[string]string{"idCliente": "0190a8a0-0000-7000-8000-000000000005", "duracaoSegundos": "1"})
	if a := primeiroAnexo(t, msg); st != http.StatusCreated || msg["tipo"] != "audio" || a["mime"] != "audio/mp4" || a["duracaoSegundos"] != float64(1) {
		t.Errorf("áudio = %d %v", st, msg)
	}
}

// Não participante e outro escritório recebem 404 no envio e no download; sem sessão, 401.
func TestChat_AnexoSoParticipante(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	_, msg := m.enviarAnexo(t, "ana", conversa, "p.pdf", pdfDeTeste, map[string]string{"idCliente": "0190a8a0-0000-7000-8000-000000000006"})
	anexo := primeiroAnexo(t, msg)["id"].(string)
	for _, quem := range []string{"caio", "beto"} {
		campos := map[string]string{"idCliente": "0190a8a0-0000-7000-8000-00000000000" + map[string]string{"caio": "7", "beto": "8"}[quem]}
		if st, _ := m.enviarAnexo(t, quem, conversa, "p.pdf", pdfDeTeste, campos); st != http.StatusNotFound {
			t.Errorf("%s envia = %d, quero 404", quem, st)
		}
		if w := m.baixarAnexo(t, quem, anexo); w.Code != http.StatusNotFound {
			t.Errorf("%s baixa = %d, quero 404", quem, w.Code)
		}
	}
	if st, _ := m.enviarAnexo(t, "", conversa, "p.pdf", pdfDeTeste, map[string]string{"idCliente": "0190a8a0-0000-7000-8000-000000000009"}); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
}

// wavDeTeste é um segundo de silêncio em PCM 8 kHz mono, para o ffmpeg converter.
func wavDeTeste() []byte {
	const taxa, n = 8000, 8000
	le := binary.LittleEndian
	b := le.AppendUint32([]byte("RIFF"), 36+n*2)
	b = le.AppendUint32(append(b, "WAVEfmt "...), 16)
	b = le.AppendUint16(le.AppendUint16(b, 1), 1)
	b = le.AppendUint32(le.AppendUint32(b, taxa), taxa*2)
	b = le.AppendUint16(le.AppendUint16(b, 2), 16)
	b = le.AppendUint32(append(b, "data"...), n*2)
	return append(b, make([]byte, n*2)...)
}
