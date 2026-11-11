package conversa

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Cenários da spec 005 cobertos aqui pela rota: 1, 3, 5, 12, 13, 14, 15 e 18, com a Meta falsa na fronteira.

// metaFalsa grava cada envio e responde o que o teste mandar.
type metaFalsa struct {
	mu     sync.Mutex
	envios []Envio
	erro   error
}

func (f *metaFalsa) Enviar(_ context.Context, _ pgtype.UUID, e Envio) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.envios = append(f.envios, e)
	if f.erro != nil {
		return "", f.erro
	}
	return "wamid.falso." + strings.Repeat("x", len(f.envios)), nil
}

func (f *metaFalsa) quantos() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.envios)
}

type envioDeTeste struct {
	caixaDeTeste
	meta   *metaFalsa
	modulo *Modulo
}

func novoEnvioDeTeste(t *testing.T, e escritorio) envioDeTeste {
	t.Helper()
	midias, err := midia.New(e.pool, midia.Config{Dir: t.TempDir(), ChaveURL: []byte("chave-de-teste-com-32-bytes-ok!!"), URLPublica: "https://api.teste"})
	if err != nil {
		t.Fatal(err)
	}
	s, f := sessoesFalsas{}, &metaFalsa{}
	nomes := func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) { return nil, nil }
	m := New(e.pool, midias)
	rotas := append(m.RotasCaixa(s, nomes), m.RotasEnvio(s, map[string]Enviador{"whatsapp": f, "instagram": f})...)
	return envioDeTeste{caixaDeTeste: caixaDeTeste{h: servidor.New(e.pool, "teste", rotas...), sessao: s}, meta: f, modulo: m}
}

func (c envioDeTeste) postar(t *testing.T, token, caminho, tipo string, corpo []byte) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, caminho, bytes.NewReader(corpo))
	r.Header.Set("Content-Type", tipo)
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp) // corpo vazio fica nil
	return w.Code, resp
}

func (c envioDeTeste) texto(t *testing.T, token string, conversa, chave pgtype.UUID, texto string) (int, map[string]any) {
	t.Helper()
	corpo, _ := json.Marshal(map[string]string{"texto": texto, "chaveIdempotencia": chave.String()}) // só strings
	return c.postar(t, token, "/v1/conversas/"+conversa.String()+"/mensagens", "application/json", corpo)
}

func TestEnviarTexto_RegrasDaRota(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "5511988887777")
	c := novoEnvioDeTeste(t, e)
	c.logar("ana", e, ana)
	c.logar("bia", e, e.atendente(t, "Bia"))

	if st, _ := c.texto(t, "", conversa, novaChave(t, e), "oi"); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if st, corpo := c.texto(t, "bia", conversa, novaChave(t, e), "oi"); st != http.StatusConflict || !strings.Contains(corpo["title"].(string), "Assuma") {
		t.Errorf("quem não assumiu = %d %v, quero 409", st, corpo)
	}
	if st, _ := c.texto(t, "ana", conversa, novaChave(t, e), strings.Repeat("a", 4097)); st != http.StatusUnprocessableEntity {
		t.Errorf("texto acima de 4096 no WhatsApp = %d, quero 422", st)
	}
	outro := novoEscritorio(t, e.pool)
	c.logar("de-fora", outro, outro.atendente(t, "Caio"))
	if st, _ := c.texto(t, "de-fora", conversa, novaChave(t, e), "oi"); st != http.StatusNotFound {
		t.Errorf("conversa de outro escritório = %d, quero 404", st)
	}
	if c.meta.quantos() != 0 {
		t.Errorf("a Meta foi chamada %d vezes em pedido recusado", c.meta.quantos())
	}
	e.fecharJanela(t, conversa)
	if st, corpo := c.texto(t, "ana", conversa, novaChave(t, e), "oi"); st != http.StatusConflict || !strings.Contains(corpo["title"].(string), "Janela") {
		t.Errorf("janela fechada = %d %v, quero 409", st, corpo)
	}
}

func TestEnviarTexto_MesmaChaveEnviaUmaVez(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "5511988887777")
	c := novoEnvioDeTeste(t, e)
	c.logar("ana", e, ana)
	chave := novaChave(t, e)
	var ids []any
	for range 2 {
		st, corpo := c.texto(t, "ana", conversa, chave, "Bom dia! 😊")
		if st != http.StatusCreated || corpo["status"] != "enviada" || corpo["texto"] != "Bom dia! 😊" {
			t.Fatalf("enviar = %d %v, quero 201 enviada com o texto", st, corpo)
		}
		ids = append(ids, corpo["id"])
	}
	if ids[0] != ids[1] || c.meta.quantos() != 1 {
		t.Errorf("mesma chave: ids %v e %d envios à Meta, quero o mesmo id e 1 envio", ids, c.meta.quantos())
	}
	if para := c.meta.envios[0].Para; para != "5511988887777" {
		t.Errorf("destino = %q, quero o wa_id como veio, sem reformatar", para)
	}
}

func TestEnviarTexto_FalhaDaMetaNaoReenviaEFechaJanela(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "5511988887777")
	c := novoEnvioDeTeste(t, e)
	c.logar("ana", e, ana)
	chave := novaChave(t, e)
	c.meta.erro = &meta.ErroEnvio{Codigo: meta.CodigoJanelaFechada, Status: http.StatusBadRequest}
	st, corpo := c.texto(t, "ana", conversa, chave, "oi")
	if st != http.StatusCreated || corpo["status"] != "falhou" || !strings.Contains(corpo["erro"].(string), "Janela") {
		t.Fatalf("Meta recusou = %d %v, quero 201 falhou com o motivo", st, corpo)
	}
	if _, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas/"+conversa.String()); corpo["janelaAbertaAte"] == nil {
		t.Errorf("conversa sem janelaAbertaAte depois do 131047: %v", corpo)
	}
	if st, _ := c.texto(t, "ana", conversa, novaChave(t, e), "oi"); st != http.StatusConflict {
		t.Errorf("chave nova depois do 131047 = %d, quero 409 (janela fechada no banco)", st)
	}
	if c.meta.quantos() != 1 {
		t.Errorf("envios à Meta = %d, quero 1: falhou não reenvia sozinho", c.meta.quantos())
	}
}

func TestEnviarTexto_FalhouMesmaChaveTentaDeNovo(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "5511988887777")
	c := novoEnvioDeTeste(t, e)
	c.logar("ana", e, ana)
	chave := novaChave(t, e)
	c.meta.erro = context.DeadlineExceeded
	if _, corpo := c.texto(t, "ana", conversa, chave, "oi"); corpo["status"] != "falhou" {
		t.Fatalf("timeout = %v, quero falhou", corpo)
	}
	c.meta.erro = nil
	if st, corpo := c.texto(t, "ana", conversa, chave, "oi"); st != http.StatusCreated || corpo["status"] != "enviada" || corpo["erro"] != nil {
		t.Errorf("tentar de novo = %d %v, quero 201 enviada sem erro", st, corpo)
	}
	if c.meta.quantos() != 2 {
		t.Errorf("envios à Meta = %d, quero 2", c.meta.quantos())
	}
}

func TestEnviarMidia_ImagemEArquivoRecusado(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "5511988887777")
	c := novoEnvioDeTeste(t, e)
	c.logar("ana", e, ana)
	caminho := "/v1/conversas/" + conversa.String() + "/mensagens/midia"
	tipo, corpo := multipartDe(t, novaChave(t, e), "foto.png", pngPequeno(t), "olha")
	st, resp := c.postar(t, "ana", caminho, tipo, corpo)
	midiaJSON, _ := resp["midia"].(map[string]any)
	if st != http.StatusCreated || resp["tipo"] != "imagem" || midiaJSON["mime"] != "image/png" || midiaJSON["legenda"] != "olha" {
		t.Fatalf("enviar imagem = %d %v, quero 201 imagem com a mídia", st, resp)
	}
	if a := c.meta.envios[0].Arquivo; a == nil || a.Tipo != "imagem" || a.Legenda != "olha" || a.URL != "" {
		t.Errorf("arquivo para a Meta = %+v, quero imagem com legenda e sem URL no WhatsApp", a)
	}
	tipo, corpo = multipartDe(t, novaChave(t, e), "virus.exe", []byte("MZ\x90\x00 executável"), "")
	if st, resp := c.postar(t, "ana", caminho, tipo, corpo); st != http.StatusUnprocessableEntity || resp["detail"] == nil {
		t.Errorf("arquivo fora da lista = %d %v, quero 422 com o motivo", st, resp)
	}
}

func (e escritorio) fecharJanela(t *testing.T, conversa pgtype.UUID) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), `UPDATE conversas SET janela_aberta_ate = now() - interval '1 minute'
		WHERE tenant_id = $1 AND id = $2`, e.tenant, conversa); err != nil {
		t.Fatal(err)
	}
}

func multipartDe(t *testing.T, chave pgtype.UUID, nome string, dados []byte, legenda string) (string, []byte) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	parte, err := w.CreateFormFile("arquivo", nome)
	if err == nil {
		_, err = parte.Write(dados)
	}
	for campo, valor := range map[string]string{"chaveIdempotencia": chave.String(), "legenda": legenda} {
		if err == nil {
			err = w.WriteField(campo, valor)
		}
	}
	if err == nil {
		err = w.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	return w.FormDataContentType(), buf.Bytes()
}

func pngPequeno(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
