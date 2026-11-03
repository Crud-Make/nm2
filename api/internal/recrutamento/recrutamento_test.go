package recrutamento

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// validador falso: o token do cookie é a chave do mapa.
type validador map[string]sessao.Identidade

func (v validador) Validar(_ context.Context, h []byte) (sessao.Identidade, error) {
	for tok, id := range v {
		if bytes.Equal(sessao.HashToken(tok), h) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type cenario struct {
	mux  *http.ServeMux
	s    *Servico
	pool *pgxpool.Pool
}

func montar(t *testing.T) cenario {
	t.Helper()
	pool := testebanco.Pool(t)
	c, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(pool, c, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	s.LigarFila(fila)
	v := validador{}
	for _, nome := range []string{"a-atendente", "a-admin", "b-admin"} {
		var tenant, usuario pgtype.UUID
		err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('rec') RETURNING id)
			INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@x.com', 'u', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&tenant, &usuario)
		if err != nil {
			t.Fatal(err)
		}
		papel := sessao.Admin
		if strings.HasSuffix(nome, "atendente") {
			papel = sessao.Atendente
		}
		v[nome] = sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: papel}
	}
	// a-atendente e a-admin no mesmo escritório
	ad := v["a-admin"]
	ad.TenantID = v["a-atendente"].TenantID
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'adm', 'admin', 'h') RETURNING id`, ad.TenantID).Scan(&ad.UsuarioID); err != nil {
		t.Fatal(err)
	}
	v["a-admin"] = ad
	mux := http.NewServeMux()
	for _, r := range s.Rotas(v) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return cenario{mux: mux, s: s, pool: pool}
}

func (c cenario) chamar(t *testing.T, quem, metodo, url string, corpo any) *httptest.ResponseRecorder {
	t.Helper()
	var b bytes.Buffer
	if corpo != nil {
		_ = json.NewEncoder(&b).Encode(corpo)
	}
	r := httptest.NewRequestWithContext(t.Context(), metodo, url, &b)
	r.Header.Set("Content-Type", "application/json")
	if quem != "" {
		r.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: quem, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	}
	w := httptest.NewRecorder()
	c.mux.ServeHTTP(w, r)
	return w
}

func (c cenario) foto(t *testing.T, link string, dados []byte) int {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, _ := mw.CreateFormFile("foto", "x.png")
	_, _ = fw.Write(dados)
	_ = mw.Close()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/publico/candidato/"+strings.TrimPrefix(link, "/interview/")+"/foto", &b)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.RemoteAddr = "10.0.0.1:1"
	w := httptest.NewRecorder()
	c.mux.ServeHTTP(w, r)
	return w.Code
}

var png = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)

type passo struct {
	nome, quem, metodo, sufixo string
	corpo                      any
	quer                       int
}

// rodar chama cada passo na rota do candidato (sufixo depois de /v1/candidatos/{id}).
func (c cenario) rodar(t *testing.T, id string, passos []passo) {
	t.Helper()
	for _, p := range passos {
		if w := c.chamar(t, p.quem, p.metodo, "/v1/candidatos/"+id+p.sufixo, p.corpo); w.Code != p.quer {
			t.Fatalf("%s: %d, queria %d (%s)", p.nome, w.Code, p.quer, w.Body)
		}
	}
}

func decisao(d string) map[string]string { return map[string]string{"decisao": d} }

func TestCandidatos_401EWhatsapp(t *testing.T) {
	c := montar(t)
	if w := c.chamar(t, "", http.MethodGet, "/v1/candidatos", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d", w.Code)
	}
	w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/candidatos", Novo{Nome: "Ana", Vaga: "Estágio", Whatsapp: "+1 202 555 0100"})
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("whatsapp estrangeiro: %d", w.Code)
	}
	if _, err := (&Servico{}).Cadastrar(t.Context(), sessao.Identidade{}, Novo{}); !errors.Is(err, ErrInvalido) {
		t.Fatalf("vazio: %v", err)
	}
}

func (c cenario) cadastrar(t *testing.T) Criado {
	t.Helper()
	w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/candidatos", Novo{Nome: "Ana", Vaga: "Estágio", Whatsapp: "11999990000"})
	var criado Criado
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &criado) != nil {
		t.Fatalf("cadastrar: %d %s", w.Code, w.Body)
	}
	if criado.Status != "registrado" || criado.Whatsapp != "+5511999990000" || !strings.HasPrefix(criado.Link, "/interview/") {
		t.Fatalf("criado: %+v", criado)
	}
	return criado
}

// Cenários 1, 3, 4 e 5, isolamento de tenant e "a IA não decide": a assinatura fica pendente até a pessoa.
func TestCandidatos_FluxoTenantEDecisao(t *testing.T) {
	c := montar(t)
	criado := c.cadastrar(t)
	c.rodar(t, criado.ID, []passo{
		{"outro tenant vê", "b-admin", http.MethodGet, "", nil, http.StatusNotFound},
		{"outro tenant decide", "b-admin", http.MethodPost, "/decisao", decisao("aprovado"), http.StatusNotFound},
	})
	for _, f := range []struct {
		link  string
		dados []byte
		quer  int
	}{
		{"/interview/nao-existe", png, http.StatusNotFound},
		{criado.Link, []byte("texto"), http.StatusUnprocessableEntity},
		{criado.Link, png, http.StatusAccepted},
		{criado.Link, png, http.StatusNotFound},
	} {
		if code := c.foto(t, f.link, f.dados); code != f.quer {
			t.Fatalf("foto %q: %d, queria %d", f.link, code, f.quer)
		}
	}
	var d Detalhe
	_ = json.Unmarshal(c.chamar(t, "a-atendente", http.MethodGet, "/v1/candidatos/"+criado.ID, nil).Body.Bytes(), &d)
	if d.Assinatura != "pendente" || !d.FotoEnviada || d.Analise == nil || d.Analise.Situacao != "pendente" {
		t.Fatalf("assinatura sem pessoa não muda: %+v", d)
	}
	if w := c.chamar(t, "a-atendente", http.MethodGet, "/v1/candidatos/"+criado.ID+"/foto", nil); !bytes.Equal(w.Body.Bytes(), png) {
		t.Fatalf("foto decifrada: %d", w.Code)
	}
	c.rodar(t, criado.ID, []passo{
		{"atendente aprova", "a-atendente", http.MethodPost, "/decisao", decisao("aprovado"), http.StatusForbidden},
		{"aceitar assinatura", "a-atendente", http.MethodPost, "/assinatura", decisao("aceita"), http.StatusOK},
		{"assinatura de novo", "a-atendente", http.MethodPost, "/assinatura", decisao("recusada"), http.StatusConflict},
		{"admin aprova", "a-admin", http.MethodPost, "/decisao", decisao("aprovado"), http.StatusOK},
		{"decidir de novo", "a-admin", http.MethodPost, "/decisao", decisao("rejeitado"), http.StatusConflict},
	})
}

// Busca em nome e vaga sem diferença de caixa, % literal e página fora do fim vazia.
func TestCandidatos_BuscaEPagina(t *testing.T) {
	c := montar(t)
	c.cadastrar(t)
	for url, quer := range map[string]int{
		"/v1/candidatos?busca=ANA": 1, "/v1/candidatos?busca=est%C3%A1gio": 1, "/v1/candidatos?busca=%25": 0,
		"/v1/candidatos?pagina=2": 0, "/v1/candidatos?status=aprovado": 0,
	} {
		var r struct{ Itens []Candidato }
		w := c.chamar(t, "a-atendente", http.MethodGet, url, nil)
		if json.Unmarshal(w.Body.Bytes(), &r) != nil || len(r.Itens) != quer {
			t.Errorf("%s: %d itens (%d), quero %d", url, len(r.Itens), w.Code, quer)
		}
	}
	if w := c.chamar(t, "b-admin", http.MethodGet, "/v1/candidatos?busca=ana", nil); strings.Contains(w.Body.String(), "Ana") {
		t.Error("outro tenant acha pela busca")
	}
}
