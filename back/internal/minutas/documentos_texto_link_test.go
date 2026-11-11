package minutas

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Texto colado e link como documento do processo (spec 056, itens 15 e 16, cenário 31), contra Postgres de verdade.

const chaveTeste = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c30"

func (bc bancada) postarJSON(t *testing.T, token, caminho string, corpo map[string]any) (int, map[string]any) {
	t.Helper()
	b, _ := json.Marshal(corpo)
	return bc.pedir(t, token, http.MethodPost, "/v1/contatos/"+bc.a.contato.String()+"/documentos-minuta/"+caminho, bytes.NewBuffer(b), "application/json")
}

func (bc bancada) colar(t *testing.T, titulo, texto string) (int, map[string]any) {
	t.Helper()
	return bc.postarJSON(t, "a", "texto", map[string]any{"titulo": titulo, "texto": texto, "chaveIdempotencia": chaveTeste})
}

func (bc bancada) link(t *testing.T, url string) (int, map[string]any) {
	t.Helper()
	return bc.postarJSON(t, "a", "link", map[string]any{"url": url, "chaveIdempotencia": chaveTeste})
}

// soLoopback deixa o teste falar com o httptest em 127.0.0.1 e barra o resto, como a regra de produção barraria o interno.
func soLoopback(_, endereco string, _ syscall.RawConn) error {
	if !netip.MustParseAddrPort(endereco).Addr().IsLoopback() {
		return errIPProibido
	}
	return nil
}

// nadaGravado: nem linha no banco nem arquivo no disco do tenant.
func (bc bancada) nadaGravado(t *testing.T) {
	t.Helper()
	var n int
	if err := bc.pool.QueryRow(t.Context(), `SELECT count(*) FROM arquivos_minuta WHERE contato_id = $1`, bc.a.contato).Scan(&n); err != nil || n != 0 {
		t.Errorf("linhas gravadas: %d (%v), quero 0", n, err)
	}
	sobras, _ := os.ReadDir(filepath.Join(bc.arq.disco.raiz.Name(), bc.a.tenant.String(), "minutas"))
	if len(sobras) != 0 {
		t.Errorf("arquivos no disco: %d, quero 0", len(sobras))
	}
}

func TestDocumentos_TextoColadoProntoEIdempotente(t *testing.T) {
	bc := novaBancada(t)
	st, um := bc.colar(t, "Petição do réu", "Excelentíssimo Senhor Juiz")
	if st != http.StatusCreated || um["estado"] != arqPronto || um["origem"] != origemTexto || um["titulo"] != "Petição do réu" || um["mime"] != mimeTexto {
		t.Fatalf("colar: %d %v", st, um)
	}
	_, dois := bc.colar(t, "Outro título", "Excelentíssimo Senhor Juiz")
	if dois["id"] != um["id"] {
		t.Errorf("mesmo texto virou outro documento: %v / %v", um, dois)
	}
	disco, err := os.ReadFile(filepath.Join(bc.arq.disco.raiz.Name(), bc.a.tenant.String(), "minutas", um["id"].(string)))
	if err != nil || string(disco) != "Excelentíssimo Senhor Juiz" {
		t.Errorf("texto no disco: %q %v", disco, err)
	}
	var id pgtype.UUID
	_ = id.Scan(um["id"])
	textos, err := db.New(bc.pool).ListarTextosDocumentos(t.Context(), db.ListarTextosDocumentosParams{TenantID: bc.a.tenant, ContatoID: bc.a.contato, Ids: []pgtype.UUID{id}})
	if err != nil || len(textos) != 1 || textos[0].Texto != "Excelentíssimo Senhor Juiz" {
		t.Errorf("texto não entra na geração: %v %v", textos, err)
	}
}

func TestDocumentos_TextoVazio422(t *testing.T) {
	bc := novaBancada(t)
	for _, texto := range []string{"   \n\t", "abc\x00"} {
		if st, m := bc.colar(t, "Título", texto); st != http.StatusUnprocessableEntity || m["title"] != "Texto vazio" {
			t.Errorf("texto %q: %d %v, quero 422", texto, st, m)
		}
	}
	bc.nadaGravado(t)
}

func TestDocumentos_OutroTenantE401(t *testing.T) {
	bc := novaBancada(t)
	for _, c := range []string{"texto", "link"} {
		corpo := map[string]any{"titulo": "x", "texto": "x", "url": "http://127.0.0.1/", "chaveIdempotencia": chaveTeste}
		if st, _ := bc.postarJSON(t, "b", c, corpo); st != http.StatusNotFound {
			t.Errorf("B em %s do contato de A: %d, quero 404", c, st)
		}
		if st, _ := bc.postarJSON(t, "", c, corpo); st != http.StatusUnauthorized {
			t.Errorf("%s sem sessão: %d, quero 401", c, st)
		}
	}
	bc.nadaGravado(t)
}

// site sobe um httptest com as respostas do teste.
func site(t *testing.T, rotas map[string]http.HandlerFunc) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	for c, h := range rotas {
		mux.HandleFunc(c, h)
	}
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func responde(tipo, corpo string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", tipo)
		_, _ = w.Write([]byte(corpo))
	}
}

func TestDocumentos_LinkPaginaVirouTexto(t *testing.T) {
	bc := novaBancada(t)
	bc.arq.link = novoBaixadorLink(soLoopback)
	s := site(t, map[string]http.HandlerFunc{"/noticia": responde("text/html; charset=utf-8",
		`<html><head><title>Notícia</title><script>x()</script></head><body><nav>Menu</nav><article>Decisão publicada.</article></body></html>`)})
	st, m := bc.link(t, s.URL+"/noticia")
	if st != http.StatusCreated || m["estado"] != arqPronto || m["origem"] != origemLink || m["titulo"] != "Notícia" || m["url"] != s.URL+"/noticia" {
		t.Fatalf("link de página: %d %v", st, m)
	}
	var texto string
	_ = bc.pool.QueryRow(t.Context(), `SELECT texto FROM arquivos_minuta WHERE id = $1`, m["id"]).Scan(&texto)
	if texto != "Decisão publicada." {
		t.Errorf("texto extraído: %q", texto)
	}
	if _, deNovo := bc.link(t, s.URL+"/noticia"); deNovo["id"] != m["id"] {
		t.Errorf("mesma página virou outro documento")
	}
}

func TestDocumentos_LinkPDFVaiParaExtracao(t *testing.T) {
	bc := novaBancada(t)
	bc.arq.link = novoBaixadorLink(soLoopback)
	s := site(t, map[string]http.HandlerFunc{"/autos.pdf": responde("application/pdf", string(pdfComTexto("DOS FATOS")))})
	st, m := bc.link(t, s.URL+"/autos.pdf")
	if st != http.StatusCreated || m["estado"] != arqExtraindo || m["mime"] != mimePDF || m["origem"] != origemLink || m["titulo"] != "autos.pdf" {
		t.Fatalf("link de PDF: %d %v", st, m)
	}
	var jobs int
	_ = bc.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'minutas.extrair' AND args->>'arquivo_id' = $1`, m["id"]).Scan(&jobs)
	if jobs != 1 {
		t.Errorf("jobs de extração: %d, quero 1", jobs)
	}
}

// conferirRecusas: cada caminho dá 422 com o título; o limite de 5/min por sessão pede no máximo 5 por bancada.
func conferirRecusas(t *testing.T, casos map[string]string) {
	t.Helper()
	bc := novaBancada(t)
	bc.arq.link = novoBaixadorLink(soLoopback)
	s := site(t, map[string]http.HandlerFunc{
		"/vazia":  responde("text/html", `<html><body><nav>Só menu</nav></body></html>`),
		"/titulo": responde("text/html", `<title>a&#1;b</title><p>texto</p>`),
		"/imagem": responde("image/png", "\x89PNG\r\n\x1a\n"),
		"/falso":  responde("application/pdf", "<html>não é pdf</html>"),
		"/grande": responde("text/html", strings.Repeat("a", maximoLink+1)),
		"/longa":  responde("text/html", "<p>"+strings.Repeat("a", textoMaximo+1)+"</p>"),
		"/interno": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://10.0.0.1/", http.StatusFound)
		},
	})
	for caminho, titulo := range casos {
		if st, m := bc.link(t, s.URL+caminho); st != http.StatusUnprocessableEntity || m["title"] != titulo {
			t.Errorf("%s: %d %v, quero 422 %q", caminho, st, m, titulo)
		}
	}
	bc.nadaGravado(t)
}

func TestDocumentos_LinkSemTextoOuTipoErrado422(t *testing.T) {
	conferirRecusas(t, map[string]string{"/vazia": "Página sem texto", "/imagem": "Tipo de link não aceito", "/falso": "Tipo de link não aceito",
		"/titulo": "Título inválido"})
}

func TestDocumentos_LinkGrandeForaDoArOuInterno422(t *testing.T) {
	conferirRecusas(t, map[string]string{"/grande": "Link grande demais", "/sumiu": "Link inacessível", "/interno": "Link não aceito",
		"/longa": "Link grande demais"})
}

func TestDocumentos_LinkForaDoHTTP422(t *testing.T) {
	bc := novaBancada(t)
	for _, u := range []string{"ftp://exemplo.com/a", "http://user:senha@exemplo.com/", "nada"} {
		if st, m := bc.link(t, u); st != http.StatusUnprocessableEntity || m["title"] != "Link não aceito" {
			t.Errorf("%s: %d %v, quero 422", u, st, m)
		}
	}
	bc.nadaGravado(t)
}

func TestDocumentos_LinkParaRedeInterna422(t *testing.T) {
	bc := novaBancada(t) // regra de produção: o httptest em 127.0.0.1 é loopback
	s := site(t, map[string]http.HandlerFunc{"/": responde("text/html", "<p>segredo</p>")})
	st, m := bc.link(t, s.URL+"/")
	if st != http.StatusUnprocessableEntity || m["detail"] != "o endereço aponta para a rede interna" {
		t.Fatalf("link para loopback: %d %v, quero 422 da rede interna", st, m)
	}
	bc.nadaGravado(t)
}
