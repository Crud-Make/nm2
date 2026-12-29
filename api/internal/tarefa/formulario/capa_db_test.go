package formulario

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 055-F2 pelas rotas: a capa (subir, trocar, apagar, 404 pelo token), o captcha (decisão 027, Turnstile falso) e o
// escondeMarca na página pública.

func (c cenaFormulario) subirCapa(t *testing.T, sessaoDe, id string, dados []byte) (int, string) {
	t.Helper()
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	w, _ := mw.CreateFormFile("arquivo", "capa.png")
	_, _ = w.Write(dados)
	_ = mw.Close()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/clicknm/formularios/"+id+"/capa", &corpo)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.Header.Set("Cookie", sessao.NomeCookie+"="+sessaoDe)
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, r)
	return rec.Code, rec.Body.String()
}

func (c cenaFormulario) imagemDaCapa(t *testing.T, id string) pgtype.UUID {
	t.Helper()
	var m pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `SELECT (config #>> '{capa,imagemId}')::uuid FROM formularios WHERE tenant_id = $1 AND id = $2`,
		c.a.tenant, id).Scan(&m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestFormularioCapaSubirTrocarApagar(t *testing.T) {
	c := novaCenaFormulario(t)
	id, publico := c.publicado(t, `[]`, "")
	if st, _, _ := c.pedir(t, "", http.MethodGet, publico+"/capa", ""); st != http.StatusNotFound {
		t.Fatalf("sem capa = %d, quer 404", st)
	}
	if st, b := c.subirCapa(t, "gestor", id, []byte("texto, não imagem")); st != http.StatusUnprocessableEntity {
		t.Fatalf("capa que não é imagem = %d %s", st, b)
	}
	if st, _ := c.subirCapa(t, "gestorB", id, pngDeTeste); st != http.StatusNotFound {
		t.Fatalf("gestor do B subindo capa no A = %d, quer 404", st)
	}
	if st, b := c.subirCapa(t, "gestor", id, pngDeTeste); st != http.StatusOK || strings.Contains(b, "imagemId") {
		t.Fatalf("subir capa = %d %s", st, b)
	}
	primeira := c.capaNaPagina(t, id, publico)
	if st, b := c.subirCapa(t, "gestor", id, append(append([]byte{}, pngDeTeste...), 1)); st != http.StatusOK {
		t.Fatalf("trocar capa = %d %s", st, b)
	}
	if c.imagemDaCapa(t, id) == primeira || c.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1 AND id = $2`, c.a.tenant, primeira) != 0 {
		t.Fatal("trocar a capa devia apagar a imagem anterior")
	}
	c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/formularios/"+id+"/despublicar", "")
	if st, _, _ := c.pedir(t, "", http.MethodGet, publico+"/capa", ""); st != http.StatusNotFound {
		t.Fatalf("capa do despublicado = %d, quer 404", st)
	}
	for range 2 { // sem imagem também é 200
		if st, _, b := c.pedir(t, "gestor", http.MethodDelete, "/v1/clicknm/formularios/"+id+"/capa", ""); st != http.StatusOK {
			t.Fatalf("apagar capa = %d %s", st, b)
		}
	}
	if c.imagemDaCapa(t, id).Valid || c.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1`, c.a.tenant) != 0 {
		t.Fatal("apagar a capa devia tirar a imagem")
	}
}

// capaNaPagina: editar a config não mexe na imagem, a página diz que tem imagem e o GET .../capa serve os bytes.
func (c cenaFormulario) capaNaPagina(t *testing.T, id, publico string) pgtype.UUID {
	t.Helper()
	primeira := c.imagemDaCapa(t, id)
	editar := `{"config": {"responsavelIds": [], "respostasNaDescricao": true, "textoBotao": "Enviar", "mensagemFinal": "Valeu",
		"capa": {"titulo": "Bem-vindo", "imagemId": "019a0000-0000-7000-8000-0000000000aa"}}}`
	if st, _, b := c.pedir(t, "gestor", http.MethodPatch, "/v1/clicknm/formularios/"+id, editar); st != http.StatusOK || c.imagemDaCapa(t, id) != primeira {
		t.Fatalf("editar a config mexeu na imagem da capa: %d %s", st, b)
	}
	if _, _, b := c.pedir(t, "", http.MethodGet, publico, ""); !strings.Contains(b, `"capa":{"titulo":"Bem-vindo","temImagem":true}`) {
		t.Fatalf("página sem a capa: %s", b)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, publico+"/capa", nil)
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), pngDeTeste) {
		t.Fatalf("ver capa = %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	return primeira
}

// turnstileFalso aceita só o token "bom"; "cai" responde 500. Conta as chamadas.
func turnstileFalso(t *testing.T, chamadas *atomic.Int32) Turnstile {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chamadas.Add(1)
		if r.FormValue("secret") != "segredo" || r.FormValue("response") == "cai" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"success": ` + map[bool]string{true: "true", false: "false"}[r.FormValue("response") == "bom"] + `}`))
	}))
	t.Cleanup(srv.Close)
	return Turnstile{segredo: "segredo", url: srv.URL, cliente: srv.Client()}
}

func (c *cenaFormulario) comCaptcha(t *testing.T, ts Turnstile) {
	t.Helper()
	s := sessoesFalsas{"gestor": gestorDe(c.a.escritorio)}
	c.h = servidor.New(c.pool, "teste", RotasClickNMFormularios(s, c.pool, PortasFormulario{Chave: c.k, Arquivos: midiaDeTeste(t, c.pool), Captcha: ts})...)
}

func TestFormularioCaptchaEMarca(t *testing.T) {
	c := novaCenaFormulario(t)
	var chamadas atomic.Int32
	c.comCaptcha(t, turnstileFalso(t, &chamadas))
	_, publico := c.publicado(t, `[{"id": "nome", "tipo": "texto_curto", "titulo": "Nome", "obrigatoria": true, "destino": "nome"}]`,
		`{"responsavelIds": [], "respostasNaDescricao": true, "textoBotao": "Enviar", "mensagemFinal": "Valeu", "captchaLigado": true,
		"escondeMarca": true, "tema": {"corPrimaria": "#112233"}}`)
	if _, _, b := c.pedir(t, "", http.MethodGet, publico, ""); !strings.Contains(b, `"tema":{"corPrimaria":"#112233"},"captchaLigado":true,"escondeMarca":true`) {
		t.Fatalf("página sem captcha, tema ou marca: %s", b)
	}
	com := func(token string) string {
		return `{"respostas": [{"perguntaId": "nome", "valor": "X"}], "turnstileToken": "` + token + `"}`
	}
	for _, token := range []string{"", "ruim", "cai"} {
		if st, _, b := c.pedir(t, "", http.MethodPost, publico, com(token)); st != http.StatusUnprocessableEntity {
			t.Fatalf("token %q = %d %s, quer 422", token, st, b)
		}
	}
	if chamadas.Load() != 2 {
		t.Fatalf("sem token não devia chamar o Turnstile: %d chamadas", chamadas.Load())
	}
	for range maxEnviosPorIP {
		if st, _, b := c.pedir(t, "", http.MethodPost, publico, com("bom")); st != http.StatusCreated {
			t.Fatalf("token bom = %d %s", st, b)
		}
	}
	antes := chamadas.Load()
	if st, _, _ := c.pedir(t, "", http.MethodPost, publico, com("bom")); st != http.StatusTooManyRequests || chamadas.Load() != antes {
		t.Fatalf("o 429 do limite vem antes do captcha: %d, chamadas %d → %d", st, antes, chamadas.Load())
	}
	c.comCaptcha(t, NovoTurnstile(""))
	_, outro := c.publicado(t, `[{"id": "nome", "tipo": "texto_curto", "titulo": "Nome", "obrigatoria": true, "destino": "nome"}]`, `{"responsavelIds": [], "respostasNaDescricao": true, "textoBotao": "Enviar", "mensagemFinal": "Valeu", "captchaLigado": true}`)
	if st, _, _ := c.pedir(t, "", http.MethodPost, outro, com("bom")); st != http.StatusUnprocessableEntity {
		t.Fatalf("servidor sem a chave do Turnstile = %d, quer 422", st)
	}
	if n := c.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND origem = 'formulario'`, c.a.tenant); n != maxEnviosPorIP {
		t.Fatalf("tarefas = %d, quero só as dos tokens bons", n)
	}
}
