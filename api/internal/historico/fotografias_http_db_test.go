package historico

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if bytes.Equal(sessao.HashToken(token), hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

func (bc *baseCarga) servidor() *http.ServeMux {
	atendente := bc.a
	atendente.Papel = sessao.Atendente
	mux := http.NewServeMux()
	for _, r := range bc.m.RotasFotografias(sessoesFalsas{"a": bc.a, "b": bc.b, "at": atendente}) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return mux
}

func multipartDe(t *testing.T, dados []byte, e Esperado) (*bytes.Buffer, string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	f, _ := w.CreateFormFile("arquivo", "sintetico.jsonl")
	_, _ = f.Write(dados)
	for k, v := range map[string]string{"fonte": "clickup", "entidade": "tarefa", "tamanhoEsperado": strconv.FormatInt(e.Tamanho, 10),
		"md5Esperado": e.MD5, "sha256Esperado": e.SHA256} {
		_ = w.WriteField(k, v)
	}
	_ = w.Close()
	return &b, w.FormDataContentType()
}

func chamar(mux *http.ServeMux, token, metodo, caminho string, corpo *bytes.Buffer, tipo string) *httptest.ResponseRecorder {
	if corpo == nil {
		corpo = &bytes.Buffer{}
	}
	req := httptest.NewRequestWithContext(context.Background(), metodo, caminho, corpo)
	if token != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	if tipo != "" {
		req.Header.Set("Content-Type", tipo)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestRotasFotografias(t *testing.T) {
	bc := novaBaseCarga(t)
	mux := bc.servidor()
	dados := arquivoSintetico()
	corpo, tipo := multipartDe(t, dados, esperadoDe(dados))
	if rec := chamar(mux, "", http.MethodPost, "/v1/historico/fotografias", corpo, tipo); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d", rec.Code)
	}
	corpo, tipo = multipartDe(t, dados, esperadoDe(dados))
	if rec := chamar(mux, "at", http.MethodPost, "/v1/historico/fotografias", corpo, tipo); rec.Code != http.StatusForbidden {
		t.Fatalf("atendente: %d", rec.Code)
	}
	corpo, tipo = multipartDe(t, dados, esperadoDe(dados))
	rec := chamar(mux, "a", http.MethodPost, "/v1/historico/fotografias", corpo, tipo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("carga: %d %s", rec.Code, rec.Body)
	}
	var f Fotografia
	_ = json.Unmarshal(rec.Body.Bytes(), &f)
	corpo, tipo = multipartDe(t, dados, esperadoDe(dados))
	if rec := chamar(mux, "a", http.MethodPost, "/v1/historico/fotografias", corpo, tipo); rec.Code != http.StatusOK {
		t.Fatalf("repetida: %d", rec.Code)
	}
	ruim := esperadoDe(dados)
	ruim.SHA256 = strings.Repeat("a", 64)
	corpo, tipo = multipartDe(t, dados, ruim)
	rec = chamar(mux, "a", http.MethodPost, "/v1/historico/fotografias", corpo, tipo)
	if rec.Code != http.StatusUnprocessableEntity || strings.Contains(rec.Body.String(), senhaFalsa) {
		t.Fatalf("sha errado: %d %s", rec.Code, rec.Body)
	}
	conferirRejeitado(t, bc, rec.Body.Bytes(), dados)
	if rec := chamar(mux, "b", http.MethodGet, "/v1/historico/fotografias/"+f.ID, nil, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("outro tenant viu: %d", rec.Code)
	}
	rec = chamar(mux, "a", http.MethodGet, "/v1/historico/fotografias/"+f.ID, nil, "")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), senhaFalsa) || !strings.Contains(rec.Body.String(), "metadados_parciais.api") {
		t.Fatalf("ver: %d %s", rec.Code, rec.Body)
	}
	if rec := chamar(mux, "b", http.MethodGet, "/v1/historico/fotografias", nil, ""); !strings.Contains(rec.Body.String(), `"itens":[]`) {
		t.Fatalf("lista do B: %s", rec.Body)
	}
	bc.decidir(t, mux, f.ID)
}

func (bc *baseCarga) decidir(t *testing.T, mux *http.ServeMux, id string) {
	t.Helper()
	caminho := "/v1/historico/fotografias/" + id + "/decisao"
	pedir := func(token, decisao string) int {
		return chamar(mux, token, http.MethodPost, caminho, bytes.NewBufferString(`{"decisao":"`+decisao+`"}`), "application/json").Code
	}
	for _, c := range []struct {
		token, decisao string
		quer           int
	}{
		{"a", "tornar_referencia", http.StatusConflict}, {"b", "validar", http.StatusNotFound}, {"a", "apagar", http.StatusBadRequest},
		{"a", "validar", http.StatusOK}, {"a", "rejeitar", http.StatusConflict}, {"a", "tornar_referencia", http.StatusOK},
	} {
		if got := pedir(c.token, c.decisao); got != c.quer {
			t.Errorf("%s %s: %d, quer %d", c.token, c.decisao, got, c.quer)
		}
	}
	var ok, recusadas int
	for _, a := range bc.auditados {
		if a.Origem != "http" {
			t.Errorf("origem %q", a.Origem)
		}
		if a.Resultado == "ok" {
			ok++
		} else {
			recusadas++
		}
	}
	if ok != 4 || recusadas != 4 { // carga, repetida, validar, referência; sha errado, 409, 404, 409
		t.Errorf("auditoria ok=%d recusadas=%d", ok, recusadas)
	}
}

func TestCargaAcimaDoLimite(t *testing.T) {
	bc := novaBaseCarga(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/historico/fotografias", strings.NewReader("x"))
	req.ContentLength = maxArquivo + 1
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "a", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	rec := httptest.NewRecorder()
	bc.servidor().ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("413: %d", rec.Code)
	}
}

// conferirRejeitado: o 422 é RelatorioRejeitado (sem id, estado nem fotografia) e nada foi gravado.
func conferirRejeitado(t *testing.T, bc *baseCarga, corpo, dados []byte) {
	t.Helper()
	var bruto map[string]any
	if err := json.Unmarshal(corpo, &bruto); err != nil {
		t.Fatal(err)
	}
	for _, proibida := range []string{"fotografia", "id", "estado"} {
		if _, tem := bruto[proibida]; tem {
			t.Fatalf("422 com %q: %s", proibida, corpo)
		}
	}
	if strings.Contains(string(corpo), "00000000-0000-0000-0000-000000000000") {
		t.Fatalf("422 com UUID zero: %s", corpo)
	}
	var r RelatorioRejeitado
	if err := json.Unmarshal(corpo, &r); err != nil || !r.Rejeitado || r.Arquivo.TamanhoBytes != int64(len(dados)) ||
		r.Arquivo.SHA256 != esperadoDe(dados).SHA256 || r.Arquivo.MD5 != esperadoDe(dados).MD5 || r.Arquivo.Linhas < 1 ||
		len(r.Chaves) == 0 || len(r.Problemas) == 0 {
		t.Fatalf("relatório rejeitado: %+v %v", r, err)
	}
	var n int
	if err := bc.m.pool.QueryRow(t.Context(), `SELECT count(*) FROM fotografias_historicas
		WHERE tenant_id = $1 AND sha256 = $2 AND estado <> 'validada' AND estado <> 'carregada'`,
		bc.a.TenantID, esperadoDe(dados).SHA256).Scan(&n); err != nil || n != 0 {
		t.Fatalf("o 422 gravou fotografia: %d %v", n, err)
	}
}
