package minutas

import (
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// Decisão 023: o PDF sai do mesmo .docx, com o rodapé "Página N de M" em cada página, e publica o evento com o formato.
func TestExportarPDF_PaginasERodape(t *testing.T) {
	precisa(t, "soffice", "pdfinfo", "pdftotext")
	e := novoAmbiente(t, redacao(strings.Repeat("Parágrafo longo da minuta para ocupar a página inteira. ", 400))...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9101")
	e.gerar(t, m.ID)
	r := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/pdf", "sessao-a", "")
	if r.Code != http.StatusOK || r.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("pdf = %d %s", r.Code, r.Body)
	}
	caminho := gravar(t, t.TempDir(), "minuta.pdf", r.Body.Bytes())
	info, err := exec.CommandContext(t.Context(), "pdfinfo", caminho).Output() //nolint:gosec // caminho do t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	achado := paginasDoInfo.FindSubmatch(info)
	if achado == nil {
		t.Fatalf("pdfinfo sem páginas: %s", info)
	}
	paginas, _ := strconv.Atoi(string(achado[1]))
	if paginas < 2 {
		t.Fatalf("o texto ocupa mais de uma página; o PDF tem %d", paginas)
	}
	lido, err := exec.CommandContext(t.Context(), "pdftotext", "-enc", "UTF-8", caminho, "-").Output() //nolint:gosec // caminho do t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	for p := 1; p <= paginas; p++ {
		if rodape := fmt.Sprintf("Página %d de %d", p, paginas); !strings.Contains(string(lido), rodape) {
			t.Errorf("sem o rodapé %q", rodape)
		}
	}
	if n := e.eventos(t, "minuta.exportada.v1", m.ID+":v1:pdf"); n != 1 {
		t.Errorf("minuta.exportada.v1 do pdf = %d, quero 1", n)
	}
}

// Um por vez por escritório: com outra conversão do escritório em andamento, o segundo pedido dá 503.
func TestExportarPDF_SegundoAoMesmoTempoDa503(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9102")
	e.gerar(t, m.ID)
	e.m.pdfEmCurso.Store(e.a.tenant, struct{}{})
	if r := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/pdf", "sessao-a", ""); r.Code != http.StatusServiceUnavailable {
		t.Fatalf("pdf com outra em andamento = %d, quero 503", r.Code)
	}
	if r := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/pdf", "sessao-b", ""); r.Code != http.StatusNotFound {
		t.Fatalf("pdf da minuta de outro escritório = %d, quero 404", r.Code)
	}
	if r := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/pdf", "", ""); r.Code != http.StatusUnauthorized {
		t.Fatalf("pdf sem sessão = %d, quero 401", r.Code)
	}
}

// Segurança: o soffice não herda o ambiente do servidor (chaves, URL do banco); só PATH e o HOME temporário.
func TestAmbienteSofficeSoPathEHome(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://segredo")
	env := ambienteSoffice("/tmp/x")
	if len(env) != 2 || !strings.HasPrefix(env[0], "PATH=") || env[1] != "HOME=/tmp/x" {
		t.Errorf("ambiente do soffice = %v", env)
	}
}
