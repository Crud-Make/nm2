package producao

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 090, item 5: Word e PDF do documento, com o gerador das minutas; outro tenant é 404 e sem sessão é 401.
func exportarDoEscritorio(t *testing.T) (escritorios, string) {
	t.Helper()
	e := novosEscritorios(t)
	s := sessoesFalsas{}
	for token, papel := range map[string]sessao.Papel{"a": sessao.Atendente, "b": sessao.Atendente} {
		s[token] = sessao.Identidade{TenantID: e.tenant[token], UsuarioID: e.usuario(t, token, "Pessoa "+token, string(papel)), Papel: papel}
	}
	rotas := append(Rotas(s, e.pool, usuario.New(e.pool).Nomes), RotasExportar(s, e.pool, minutas.New(e.pool, nil, nil))...)
	e.h = servidor.New(e.pool, "teste", rotas...)
	_, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+e.modelo(t, "a", "M", "x")+`"}`)
	url := "/v1/documentos-producao/" + d["id"].(string)
	corpo := `{"nome":"Petição Inicial / João","conteudo":"<h1>Dos Fatos</h1><p>O autor <strong>João</strong> pede &amp; requer.</p>","status":"rascunho","versao":1}`
	if st, _ := e.pedir(t, "a", http.MethodPut, url, corpo); st != http.StatusOK {
		t.Fatalf("salvar = %d", st)
	}
	return e, url
}

func baixar(t *testing.T, e escritorios, token, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, caminho, nil)
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w
}

func TestProducao_ExportarDocx(t *testing.T) {
	e, url := exportarDoEscritorio(t)
	w := baixar(t, e, "a", url+"/docx")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != mimeDocx {
		t.Fatalf("docx = %d %s", w.Code, w.Body)
	}
	if cd := w.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") || !strings.Contains(cd, "Peti%C3%A7%C3%A3o-Inicial-Jo%C3%A3o.docx") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	z, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatalf("docx não abre: %v", err)
	}
	var xml string
	for _, f := range z.File {
		if f.Name == "word/document.xml" {
			r, _ := f.Open()
			b, _ := io.ReadAll(r)
			xml = string(b)
		}
	}
	for _, quero := range []string{"Dos Fatos", "João", "pede &amp; requer."} {
		if !strings.Contains(xml, quero) {
			t.Errorf("word/document.xml sem %q: %s", quero, xml)
		}
	}
	if strings.Contains(xml, "&lt;p&gt;") || strings.Contains(xml, "strong") {
		t.Errorf("HTML vazou para o Word: %s", xml)
	}
}

func TestProducao_ExportarTenantEAutenticacao(t *testing.T) {
	e, url := exportarDoEscritorio(t)
	for _, f := range []string{"/docx", "/pdf"} {
		if w := baixar(t, e, "b", url+f); w.Code != http.StatusNotFound {
			t.Errorf("tenant B %s = %d, quero 404", f, w.Code)
		}
		if w := baixar(t, e, "a", "/v1/documentos-producao"+idQualquer+f); w.Code != http.StatusNotFound {
			t.Errorf("inexistente %s = %d, quero 404", f, w.Code)
		}
		if w := baixar(t, e, "", url+f); w.Code != http.StatusUnauthorized {
			t.Errorf("sem sessão %s = %d, quero 401", f, w.Code)
		}
	}
}

func TestProducao_ExportarPDF(t *testing.T) {
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip("sem soffice nesta máquina")
	}
	e, url := exportarDoEscritorio(t)
	w := baixar(t, e, "a", url+"/pdf")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != mimePDF || !bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("pdf = %d %.200s", w.Code, w.Body)
	}
}

func TestNomeDoArquivo(t *testing.T) {
	for nome, quero := range map[string]string{"Petição Inicial / João": "Petição-Inicial-João", "  ../..  ": "documento", "a\"b;c": "a-b-c"} {
		if got := nomeDoArquivo(nome); got != quero {
			t.Errorf("nomeDoArquivo(%q) = %q, quero %q", nome, got, quero)
		}
	}
}
