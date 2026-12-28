package minutas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Parte (d) da spec 019, item 17: revisão de peça, contra Postgres de verdade.

const respostaRevisao = `[{"trecho":"conforme art. 186 do CC, [PESSOA_0001] deve","tipo":"citacao","comentario":"Confira a redação do artigo."},
{"trecho":"pede","tipo":"forma","comentario":"Verbo fraco."}]`

// enviarPeca faz o POST multipart e devolve a revisão.
func (e ambiente) enviarPeca(t *testing.T, cookie, chave string, dados []byte) (int, Revisao) {
	t.Helper()
	corpo, tipo := form(t, "peca.docx", dados, map[string]string{"chaveIdempotencia": chave})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/revisoes", corpo)
	req.Header.Set("Content-Type", tipo)
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	resp := httptest.NewRecorder()
	e.h.ServeHTTP(resp, req)
	var r Revisao
	_ = json.Unmarshal(resp.Body.Bytes(), &r)
	return resp.Code, r
}

// revisar marca a peça extraída com o texto e roda o job como o River rodaria.
func (e ambiente) revisar(t *testing.T, r Revisao, texto string) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), `UPDATE arquivos_minuta SET estado = 'pronto', texto = $1 WHERE id = $2`, texto, r.Arquivo.ID); err != nil {
		t.Fatal(err)
	}
	job := &river.Job[RevisarArgs]{
		JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: tentativasGerar},
		Args:   RevisarArgs{TenantID: e.a.tenant.String(), RevisaoID: r.ID, UsuarioID: e.a.usuario.String()},
	}
	if err := NewRevisor(e.m).Work(t.Context(), job); err != nil {
		t.Fatalf("revisar: %v", err)
	}
}

func (e ambiente) verRevisao(t *testing.T, cookie, id string) (int, Revisao) {
	t.Helper()
	resp := e.chamar(t, http.MethodGet, "/v1/revisoes/"+id, cookie, "")
	var r Revisao
	_ = json.Unmarshal(resp.Body.Bytes(), &r)
	return resp.Code, r
}

func TestRevisaoTarjaApontaECitacaoPedeConferir(t *testing.T) {
	e := novoAmbiente(t, iateste.Passo{Resposta: ia.Resposta{Texto: respostaRevisao, Uso: ia.Uso{Entrada: 100, Saida: 20, CustoCentavos: 0.3}}})
	e.comColegas(t)
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e01"
	c, r := e.enviarPeca(t, "sessao-a", chave, docxDeTeste(t, documentoXML))
	if c != http.StatusAccepted || r.Estado != RevisaoRevisando || r.Arquivo.Tipo != "revisao" {
		t.Fatalf("enviar = %d %+v", c, r)
	}
	if _, de := e.enviarPeca(t, "sessao-a", chave, docxDeTeste(t, documentoXML)); de.ID != r.ID {
		t.Errorf("mesma chave gerou outra revisão: %s", de.ID)
	}
	e.revisar(t, r, "Conforme art. 186 do CC, João Pereira deve indenizar. O autor pede.")
	if strings.Contains(e.falso.Pedidos()[0].Mensagens[0].Texto, "João Pereira") {
		t.Error("o nome de terceiro saiu para a IA")
	}
	_, pronta := e.verRevisao(t, "sessao-a", r.ID)
	var aps []Apontamento
	if err := json.Unmarshal(pronta.Apontamentos, &aps); err != nil || pronta.Estado != RevisaoPronta || len(aps) != 2 {
		t.Fatalf("revisão = %+v", pronta)
	}
	if aps[0].Tipo != "citacao" || !strings.HasPrefix(aps[0].Comentario, "[CONFERIR]") || !strings.Contains(aps[0].Trecho, "João Pereira") {
		t.Errorf("citação = %+v", aps[0])
	}
	for _, cookie := range []string{"sessao-colega", "sessao-b"} {
		if c, _ := e.verRevisao(t, cookie, r.ID); c != http.StatusNotFound {
			t.Errorf("%s vendo a revisão = %d", cookie, c)
		}
		if strings.Contains(e.chamar(t, http.MethodGet, "/v1/revisoes", cookie, "").Body.String(), r.ID) {
			t.Errorf("a revisão apareceu na lista de %s", cookie)
		}
	}
}

func TestRevisaoFalhaETentaDeNovo(t *testing.T) {
	e := novoAmbiente(t, iateste.Falha(ia.ErrIndisponivel))
	_, r := e.enviarPeca(t, "sessao-a", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e02", docxDeTeste(t, documentoXML))
	e.revisar(t, r, "O autor pede.")
	if _, f := e.verRevisao(t, "sessao-a", r.ID); f.Estado != RevisaoFalhou || f.Motivo == "" {
		t.Fatalf("falha da IA = %+v", f)
	}
	caminho := "/v1/revisoes/" + r.ID + "/tentar-de-novo"
	e.comColegas(t)
	for _, cookie := range []string{"sessao-b", "sessao-colega"} {
		if c := e.status(t, http.MethodPost, caminho, cookie, ""); c != http.StatusNotFound {
			t.Errorf("%s tentando de novo = %d", cookie, c)
		}
	}
	if c := e.status(t, http.MethodPost, caminho, "sessao-a", ""); c != http.StatusAccepted {
		t.Fatalf("tentar de novo = %d", c)
	}
	if c := e.status(t, http.MethodPost, caminho, "sessao-a", ""); c != http.StatusConflict {
		t.Errorf("tentar de novo em revisando = %d, quero 409", c)
	}
}

// O prazo do job venceu na última tentativa: a falha ainda é gravada, senão a revisão fica em revisando para sempre.
func TestRevisaoForaDoPrazoNaoFicaPresa(t *testing.T) {
	e := novoAmbiente(t)
	_, r := e.enviarPeca(t, "sessao-a", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e04", docxDeTeste(t, documentoXML))
	vencido, cancelar := context.WithCancel(t.Context())
	cancelar()
	var id pgtype.UUID
	if err := id.Scan(r.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.m.falharRevisao(vencido, db.RevisoesPeca{TenantID: e.a.tenant, ID: id}, motivoRevisaoInterno, ia.Uso{}); err != nil {
		t.Fatalf("gravar a falha com o prazo vencido: %v", err)
	}
	if _, f := e.verRevisao(t, "sessao-a", r.ID); f.Estado != RevisaoFalhou || f.Motivo == "" {
		t.Errorf("revisão = %+v; quero falhou com o motivo", f)
	}
}

func TestRevisaoComDadoPessoalSobrandoFalha(t *testing.T) {
	e := novoAmbiente(t)
	_, r := e.enviarPeca(t, "sessao-a", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e03", docxDeTeste(t, documentoXML))
	e.revisar(t, r, "CPF 123.456.789-00 do réu.")
	_, f := e.verRevisao(t, "sessao-a", r.ID)
	if f.Estado != RevisaoFalhou || !strings.Contains(f.Motivo, "sobrou dado pessoal") || len(e.falso.Pedidos()) != 0 {
		t.Fatalf("vazamento = %+v, chamadas %d", f, len(e.falso.Pedidos()))
	}
}

func TestRevisaoTipoErrado422(t *testing.T) {
	e := novoAmbiente(t)
	if c, _ := e.enviarPeca(t, "sessao-a", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e04", []byte("texto puro")); c != http.StatusUnprocessableEntity {
		t.Errorf("txt = %d, quero 422", c)
	}
}
