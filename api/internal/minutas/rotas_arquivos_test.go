package minutas

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Rotas de arquivos da spec 019 contra Postgres de verdade: 401, 404 entre tenants, 413, tipo recusado, idempotência.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type escritorio struct{ tenant, usuario, contato pgtype.UUID }

type bancada struct {
	h    http.Handler
	pool *pgxpool.Pool
	arq  *Arquivos
	a, b escritorio
}

func novaBancada(t *testing.T) bancada {
	t.Helper()
	pool := testebanco.Pool(t)
	arq, err := NovoArquivos(pool, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	bc := bancada{pool: pool, arq: arq, a: novoEscritorio(t, pool), b: novoEscritorio(t, pool)}
	s := sessoesFalsas{
		"a":       {TenantID: bc.a.tenant, UsuarioID: bc.a.usuario, Papel: sessao.Admin},
		"a-atend": {TenantID: bc.a.tenant, UsuarioID: bc.a.usuario, Papel: sessao.Atendente},
		"b":       {TenantID: bc.b.tenant, UsuarioID: bc.b.usuario, Papel: sessao.Admin},
	}
	bc.h = servidor.New(pool, "teste", arq.Rotas(s, fila)...)
	return bc
}

func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	var e escritorio
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('minutas') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@x.com', 'u', 'admin', 'h' FROM tn RETURNING tenant_id, id),
		ct AS (INSERT INTO contatos (tenant_id, canal, id_externo) SELECT id, 'whatsapp', uuidv7()::text FROM tn RETURNING id)
		SELECT us.tenant_id, us.id, ct.id FROM us, ct`).Scan(&e.tenant, &e.usuario, &e.contato)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// form monta o multipart com o arquivo e os campos.
func form(t *testing.T, nome string, dados []byte, campos map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	for k, v := range campos {
		_ = mw.WriteField(k, v)
	}
	w, err := mw.CreateFormFile("arquivo", nome)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write(dados)
	_ = mw.Close()
	return &b, mw.FormDataContentType()
}

func (bc bancada) pedir(t *testing.T, token, metodo, caminho string, corpo *bytes.Buffer, tipo string) (int, map[string]any) {
	t.Helper()
	if corpo == nil {
		corpo = &bytes.Buffer{}
	}
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, corpo)
	r.Header.Set("Content-Type", tipo)
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	bc.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func (bc bancada) enviarPDF(t *testing.T, token string, contato pgtype.UUID, pdf []byte) (int, map[string]any) {
	t.Helper()
	corpo, tipo := form(t, "processo.pdf", pdf, nil)
	return bc.pedir(t, token, http.MethodPost, "/v1/contatos/"+contato.String()+"/documentos-minuta", corpo, tipo)
}

func TestArquivos_SemSessao401(t *testing.T) {
	bc := novaBancada(t)
	id := bc.a.contato.String()
	for _, p := range [][2]string{
		{http.MethodGet, "/v1/modelos-peca"}, {http.MethodPost, "/v1/modelos-peca"}, {http.MethodDelete, "/v1/modelos-peca/" + id},
		{http.MethodGet, "/v1/contatos/" + id + "/documentos-minuta"}, {http.MethodPost, "/v1/contatos/" + id + "/documentos-minuta"},
		{http.MethodGet, "/v1/timbrado"}, {http.MethodPut, "/v1/timbrado"},
	} {
		if st, _ := bc.pedir(t, "", p[0], p[1], nil, ""); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão: %d, quero 401", p[0], p[1], st)
		}
	}
}

func TestArquivos_OutroTenant404(t *testing.T) {
	bc := novaBancada(t)
	if st, _ := bc.enviarPDF(t, "b", bc.a.contato, pdfComTexto("x")); st != http.StatusNotFound {
		t.Errorf("B subindo no contato de A: %d, quero 404", st)
	}
	caminho := "/v1/contatos/" + bc.a.contato.String() + "/documentos-minuta"
	if st, _ := bc.pedir(t, "b", http.MethodGet, caminho, nil, ""); st != http.StatusNotFound {
		t.Errorf("B listando documentos de A: %d, quero 404", st)
	}
	corpo, tipo := form(t, "peca.docx", docxDeTeste(t, documentoXML), map[string]string{"nome": "Inicial"})
	st, m := bc.pedir(t, "a", http.MethodPost, "/v1/modelos-peca", corpo, tipo)
	if st != http.StatusCreated {
		t.Fatalf("criar modelo: %d %v", st, m)
	}
	if st, _ := bc.pedir(t, "b", http.MethodDelete, "/v1/modelos-peca/"+m["id"].(string), nil, ""); st != http.StatusNotFound {
		t.Errorf("B desativando modelo de A: %d, quero 404", st)
	}
	if _, lista := bc.pedir(t, "b", http.MethodGet, "/v1/modelos-peca", nil, ""); len(lista["itens"].([]any)) != 0 {
		t.Errorf("B vê modelos de A: %v", lista)
	}
	if st, _ := bc.pedir(t, "a", http.MethodDelete, "/v1/modelos-peca/"+m["id"].(string), nil, ""); st != http.StatusNoContent {
		t.Errorf("A desativando o próprio modelo: %d, quero 204", st)
	}
}

func TestArquivos_AcimaDoLimite413(t *testing.T) {
	bc := novaBancada(t)
	corpo, tipo := form(t, "logo.png", append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 3<<20)...), nil)
	if st, _ := bc.pedir(t, "a", http.MethodPut, "/v1/timbrado", corpo, tipo); st != http.StatusRequestEntityTooLarge {
		t.Errorf("timbrado de 3 MB: %d, quero 413", st)
	}
}

func TestArquivos_TipoPeloConteudo422(t *testing.T) {
	bc := novaBancada(t)
	corpo, tipo := form(t, "peca.docx", []byte("\x89PNG\r\n\x1a\n...."), map[string]string{"nome": "X"})
	if st, _ := bc.pedir(t, "a", http.MethodPost, "/v1/modelos-peca", corpo, tipo); st != http.StatusUnprocessableEntity {
		t.Errorf("PNG com nome .docx como modelo: %d, quero 422", st)
	}
	if st, _ := bc.enviarPDF(t, "a", bc.a.contato, docxDeTeste(t, documentoXML)); st != http.StatusUnprocessableEntity {
		t.Errorf("docx com nome .pdf como processo: %d, quero 422", st)
	}
}

func TestArquivos_MesmoPDFDevolveOMesmo(t *testing.T) {
	bc := novaBancada(t)
	pdf := pdfComTexto("PETICAO INICIAL")
	st1, um := bc.enviarPDF(t, "a", bc.a.contato, pdf)
	st2, dois := bc.enviarPDF(t, "a", bc.a.contato, pdf)
	if st1 != http.StatusCreated || st2 != http.StatusCreated || um["id"] != dois["id"] || um["estado"] != arqExtraindo {
		t.Fatalf("quero o mesmo arquivo em extraindo: %d %v / %d %v", st1, um, st2, dois)
	}
	var jobs int
	err := bc.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'minutas.extrair' AND args->>'arquivo_id' = $1`,
		um["id"]).Scan(&jobs)
	if err != nil || jobs != 1 {
		t.Fatalf("jobs de extração: %d (%v), quero 1", jobs, err)
	}
	if _, lista := bc.pedir(t, "a", http.MethodGet, "/v1/contatos/"+bc.a.contato.String()+"/documentos-minuta", nil, ""); len(lista["itens"].([]any)) != 1 {
		t.Errorf("lista com repetido: %v", lista)
	}
}

func TestArquivos_ExtracaoDoUpload(t *testing.T) {
	precisa(t, "pdfinfo", "pdftotext")
	bc := novaBancada(t)
	_, arq := bc.enviarPDF(t, "a", bc.a.contato, pdfComTexto("DOS FATOS"))
	job := &river.Job[ExtrairArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 5},
		Args: ExtrairArgs{TenantID: bc.a.tenant.String(), ArquivoID: arq["id"].(string)}}
	if err := NovoExtrator(bc.arq).Work(t.Context(), job); err != nil {
		t.Fatal(err)
	}
	_, lista := bc.pedir(t, "a", http.MethodGet, "/v1/contatos/"+bc.a.contato.String()+"/documentos-minuta", nil, "")
	if item := lista["itens"].([]any)[0].(map[string]any); item["estado"] != arqPronto || item["paginas"] != 1.0 {
		t.Fatalf("depois do job quero pronto com 1 página: %v", item)
	}
}

func TestArquivos_TimbradoSoAdminEVolta(t *testing.T) {
	bc := novaBancada(t)
	png := []byte("\x89PNG\r\n\x1a\nimagem")
	corpo, tipo := form(t, "logo.png", png, nil)
	if st, _ := bc.pedir(t, "a-atend", http.MethodPut, "/v1/timbrado", corpo, tipo); st != http.StatusForbidden {
		t.Errorf("atendente trocando timbrado: %d, quero 403", st)
	}
	if st, _ := bc.pedir(t, "a", http.MethodGet, "/v1/timbrado", nil, ""); st != http.StatusNotFound {
		t.Errorf("sem timbrado: %d, quero 404", st)
	}
	corpo, tipo = form(t, "logo.png", png, nil)
	if st, m := bc.pedir(t, "a", http.MethodPut, "/v1/timbrado", corpo, tipo); st != http.StatusOK || m["mime"] != mimePNG {
		t.Fatalf("trocar timbrado: %d %v", st, m)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/timbrado", nil)
	r.Header.Set("Cookie", sessao.NomeCookie+"=a-atend")
	w := httptest.NewRecorder()
	bc.h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), png) || w.Header().Get("Content-Type") != mimePNG {
		t.Fatalf("ver timbrado: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if st, _ := bc.pedir(t, "b", http.MethodGet, "/v1/timbrado", nil, ""); st != http.StatusNotFound {
		t.Errorf("B vendo timbrado de A: %d, quero 404", st)
	}
}
