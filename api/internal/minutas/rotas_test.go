package minutas

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

func TestSemSessao401(t *testing.T) {
	e := novoAmbiente(t)
	for _, r := range e.m.Rotas(sessoesFalsas{}) {
		caminho := strings.NewReplacer("{id}", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10", "{numero}", "1").Replace(r.Caminho)
		if resp := e.chamar(t, r.Metodo, caminho, "", "{}"); resp.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d", r.Metodo, r.Caminho, resp.Code)
		}
	}
}

func TestPedirIdempotente(t *testing.T) {
	e := novoAmbiente(t)
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c30"
	primeira, segunda := e.pedir(t, chave), e.pedir(t, chave)
	if primeira.ID != segunda.ID {
		t.Fatalf("mesma chave gerou duas: %s e %s", primeira.ID, segunda.ID)
	}
	if n := e.contar(t, "SELECT count(*) FROM river_job WHERE kind = 'minutas.gerar' AND args->>'minuta_id' = $1", primeira.ID); n != 1 {
		t.Errorf("jobs = %d, quero 1", n)
	}
}

func TestEntreTenants404(t *testing.T) {
	e := novoAmbiente(t, iateste.Texto("Minuta"))
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c31")
	e.gerar(t, m.ID)
	for _, c := range [][2]string{
		{"GET", ""}, {"PUT", "/conteudo"}, {"GET", "/versoes"}, {"GET", "/versoes/1"},
		{"POST", "/tentar-de-novo"}, {"POST", "/descartar"}, {"GET", "/docx"},
	} {
		resp := e.chamar(t, c[0], "/v1/minutas/"+m.ID+c[1], "sessao-b", `{"conteudo":{"type":"doc"},"versaoBase":1}`)
		if resp.Code != http.StatusNotFound {
			t.Errorf("B em %s %s = %d", c[0], c[1], resp.Code)
		}
	}
	corpo := `{"contatoId":"` + e.a.contato.String() + `","titulo":"x","instrucao":"","documentoIds":[],"chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c32"}`
	if resp := e.chamar(t, "POST", "/v1/minutas", "sessao-b", corpo); resp.Code != http.StatusNotFound {
		t.Errorf("B pedindo para o contato de A = %d", resp.Code)
	}
	var lista Pagina
	_ = json.Unmarshal(e.chamar(t, "GET", "/v1/minutas", "sessao-b", "").Body.Bytes(), &lista)
	if len(lista.Itens) != 0 {
		t.Errorf("B listou %d minutas de A", len(lista.Itens))
	}
	if e.ver(t, m.ID).Estado != EstadoPronta {
		t.Error("B mexeu na minuta de A")
	}
}

func TestSalvarVersaoVelha409(t *testing.T) {
	e := novoAmbiente(t, iateste.Texto("Minuta"))
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c33")
	corpo := `{"conteudo":{"type":"doc","content":[]},"versaoBase":1}`
	if resp := e.chamar(t, "PUT", "/v1/minutas/"+m.ID+"/conteudo", "sessao-a", corpo); resp.Code != http.StatusConflict {
		t.Errorf("salvar em gerando = %d", resp.Code)
	}
	e.gerar(t, m.ID)
	if resp := e.chamar(t, "PUT", "/v1/minutas/"+m.ID+"/conteudo", "sessao-a", corpo); resp.Code != http.StatusOK {
		t.Fatalf("salvar = %d %s", resp.Code, resp.Body)
	}
	if resp := e.chamar(t, "PUT", "/v1/minutas/"+m.ID+"/conteudo", "sessao-a", corpo); resp.Code != http.StatusConflict {
		t.Errorf("salvar com versaoBase velha = %d", resp.Code)
	}
	for _, ruim := range []string{`{"conteudo":{"type":"doc","content":"x"},"versaoBase":2}`, `{"conteudo":{"tipo":1},"versaoBase":2}`, `{"conteudo":[1],"versaoBase":2}`} {
		if resp := e.chamar(t, "PUT", "/v1/minutas/"+m.ID+"/conteudo", "sessao-a", ruim); resp.Code != http.StatusBadRequest {
			t.Errorf("conteudo fora do TipTap %s = %d", ruim, resp.Code)
		}
	}
	var vs struct{ Itens []Versao }
	_ = json.Unmarshal(e.chamar(t, "GET", "/v1/minutas/"+m.ID+"/versoes", "sessao-a", "").Body.Bytes(), &vs)
	if len(vs.Itens) != 2 || vs.Itens[0].Numero != 2 || vs.Itens[0].CriadaPorAgente || !vs.Itens[1].CriadaPorAgente {
		t.Errorf("versões = %+v", vs.Itens)
	}
}

func TestPedirComDocumentoNaoPronto409(t *testing.T) {
	e := novoAmbiente(t)
	doc := e.documento(t, e.a, "extraindo", "")
	corpo, _ := json.Marshal(map[string]any{"contatoId": e.a.contato.String(), "titulo": "x", "instrucao": "",
		"documentoIds": []string{doc.String()}, "chaveIdempotencia": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c34"})
	resp := e.chamar(t, "POST", "/v1/minutas", "sessao-a", string(corpo))
	if resp.Code != http.StatusConflict || !strings.Contains(resp.Body.String(), doc.String()) {
		t.Errorf("documento extraindo = %d %s", resp.Code, resp.Body)
	}
	alheio := e.documento(t, e.b, "pronto", "x")
	corpo, _ = json.Marshal(map[string]any{"contatoId": e.a.contato.String(), "titulo": "x", "instrucao": "",
		"documentoIds": []string{alheio.String()}, "chaveIdempotencia": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c35"})
	if resp := e.chamar(t, "POST", "/v1/minutas", "sessao-a", string(corpo)); resp.Code != http.StatusNotFound {
		t.Errorf("documento de outro tenant = %d", resp.Code)
	}
}

func TestDocxAbreComTimbrado(t *testing.T) {
	e := novoAmbiente(t, iateste.Texto("# Petição\n\nTexto de **"+nomeCliente+"**"))
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c36")
	if resp := e.chamar(t, "GET", "/v1/minutas/"+m.ID+"/docx", "sessao-a", ""); resp.Code != http.StatusConflict {
		t.Errorf("docx em gerando = %d", resp.Code)
	}
	e.gerar(t, m.ID)
	e.timbrado(t)
	resp := e.chamar(t, "GET", "/v1/minutas/"+m.ID+"/docx", "sessao-a", "")
	if resp.Code != http.StatusOK {
		t.Fatalf("docx = %d %s", resp.Code, resp.Body)
	}
	z, err := zip.NewReader(bytes.NewReader(resp.Body.Bytes()), int64(resp.Body.Len()))
	if err != nil {
		t.Fatalf("docx não é zip: %v", err)
	}
	arquivos := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r)
		arquivos[f.Name] = string(b)
		_ = r.Close()
	}
	if !strings.Contains(arquivos["word/document.xml"], nomeCliente) || !strings.Contains(arquivos["word/document.xml"], "<w:b/>") {
		t.Errorf("document.xml = %s", arquivos["word/document.xml"])
	}
	if _, ok := arquivos["word/media/timbrado.png"]; !ok || !strings.Contains(arquivos["word/header1.xml"], "rIdImg") {
		t.Errorf("sem timbrado no cabeçalho: %v", z.File)
	}
}

// timbrado grava um PNG no disco e a linha, como o upload do timbrado faz.
func (e ambiente) timbrado(t *testing.T) {
	t.Helper()
	var id string
	err := e.pool.QueryRow(t.Context(), `INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256,
		estado, criado_por) VALUES ($1, 'timbrado', 't.png', 'image/png', 1, 's', 'pronto', $2) RETURNING id`, e.a.tenant, e.a.usuario).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	pasta := filepath.Join(e.dir, e.a.tenant.String(), "minutas")
	if err := os.MkdirAll(pasta, 0o750); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 400, 80))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pasta, id), b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}
