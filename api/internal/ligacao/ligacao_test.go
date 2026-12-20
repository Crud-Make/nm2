package ligacao

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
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

// transcritorFalso conta as chamadas: a transcrição guardada não chama de novo.
type transcritorFalso struct {
	chamadas atomic.Int32
	err      error
}

func (f *transcritorFalso) Transcrever(context.Context, string, []byte) (transcricao.Resultado, error) {
	f.chamadas.Add(1)
	if f.err != nil {
		return transcricao.Resultado{}, f.err
	}
	return transcricao.Resultado{Texto: "Vou mandar o requerimento até sexta.", Segundos: 120, CustoCentavos: 1.2}, nil
}

type cenario struct {
	mux     *http.ServeMux
	s       *Servico
	pool    *pgxpool.Pool
	contato string
	trans   *transcritorFalso
	modelo  *iateste.Falso
	gasto   *float64
	estouro *bool
}

const parecerComPromessa = "```json\n" + `{"resumo":"Cliente quer saber do BPC","assunto":"BPC","o_que_o_cliente_queria":"andamento",
"o_que_foi_prometido":[{"o_que":"mandar o requerimento","quando":"sexta"}],"documentos_pendentes":["laudo"],
"prazos_ou_datas_citados":[],"valores_citados":[],"estado_do_cliente":"ansioso","precisa_de_atencao":true,
"proximo_passo_sugerido":"protocolar","limitacao":null}` + "\n```"

func montar(t *testing.T, roteiro ...iateste.Passo) cenario {
	t.Helper()
	pool := testebanco.Pool(t)
	cf, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{5}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	c := cenario{pool: pool, trans: &transcritorFalso{}, modelo: iateste.Novo(roteiro...), gasto: new(float64), estouro: new(bool)}
	c.s, err = New(pool, cf, t.TempDir(), IA{Transcritor: c.trans, Modelo: c.modelo, Publico: "advocacia", Teto: Teto{
		Estourado: func(context.Context, pgtype.UUID) bool { return *c.estouro },
		Somar:     func(_ context.Context, _ pgtype.UUID, cent float64) { *c.gasto += cent },
	}})
	if err != nil {
		t.Fatal(err)
	}
	c.s.duracao = func(context.Context, []byte) (float64, error) { return 120, nil }
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	c.s.LigarFila(fila)
	v := validador{}
	var a, b pgtype.UUID
	for _, tn := range []*pgtype.UUID{&a, &b} {
		if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('lig') RETURNING id`).Scan(tn); err != nil {
			t.Fatal(err)
		}
	}
	for nome, papel := range map[string]sessao.Papel{"a-atendente": sessao.Atendente, "a-outro": sessao.Atendente,
		"a-admin": sessao.Admin, "b-admin": sessao.Admin} {
		id := sessao.Identidade{TenantID: a, Papel: papel}
		if strings.HasPrefix(nome, "b-") {
			id.TenantID = b
		}
		if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@x.com', $2, 'atendente', 'h') RETURNING id`, id.TenantID, nome).Scan(&id.UsuarioID); err != nil {
			t.Fatal(err)
		}
		v[nome] = id
	}
	if err := pool.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', '5511', 'Ana') RETURNING id::text`, a).Scan(&c.contato); err != nil {
		t.Fatal(err)
	}
	c.mux = http.NewServeMux()
	for _, r := range c.s.Rotas(v) {
		c.mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return c
}

func (c cenario) chamar(t *testing.T, quem, metodo, url string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, url, nil)
	return c.servir(r, quem)
}

func (c cenario) servir(r *http.Request, quem string) *httptest.ResponseRecorder {
	if quem != "" {
		r.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: quem, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	}
	w := httptest.NewRecorder()
	c.mux.ServeHTTP(w, r)
	return w
}

var ogg = append([]byte("OggS"), make([]byte, 256)...)

func (c cenario) enviar(t *testing.T, quem, chave string, audio []byte) *httptest.ResponseRecorder {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	fw, _ := mw.CreateFormFile("audio", "ligacao.ogg")
	_, _ = fw.Write(audio)
	_ = mw.Close()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/contatos/"+c.contato+"/ligacoes", &b)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	if chave != "" {
		r.Header.Set("Idempotency-Key", chave)
	}
	return c.servir(r, quem)
}

func (c cenario) enviada(t *testing.T) pgtype.UUID {
	t.Helper()
	w := c.enviar(t, "a-atendente", "", ogg)
	var l Ligacao
	if w.Code != http.StatusAccepted || json.Unmarshal(w.Body.Bytes(), &l) != nil || l.Estado != EstadoOuvindo {
		t.Fatalf("enviar: %d %s", w.Code, w.Body)
	}
	var id pgtype.UUID
	_ = id.Scan(l.ID)
	return id
}

// trabalhar roda o worker como o River, na tentativa dada.
func (c cenario) trabalhar(t *testing.T, id pgtype.UUID, tentativa int) error {
	t.Helper()
	var tenant pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `SELECT tenant_id FROM ligacoes WHERE id = $1`, id).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	return NovoOuvinte(c.s).Work(t.Context(), &river.Job[OuvirArgs]{
		JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: tentativasOuvir},
		Args:   OuvirArgs{TenantID: tenant.String(), LigacaoID: id.String()},
	})
}

func (c cenario) estado(t *testing.T, id pgtype.UUID) (estado, motivo string, transcrita bool) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `SELECT estado, coalesce(motivo, ''), transcricao IS NOT NULL FROM ligacoes WHERE id = $1`,
		id).Scan(&estado, &motivo, &transcrita)
	if err != nil {
		t.Fatal(err)
	}
	return estado, motivo, transcrita
}

func (c cenario) jobs(t *testing.T) int {
	t.Helper()
	var n int
	if err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'ligacao.ouvir'
		AND args->>'ligacao_id' IN (SELECT id::text FROM ligacoes WHERE contato_id = $1)`, c.contato).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestLigacoes_401SemSessao(t *testing.T) {
	c := montar(t)
	id := "/v1/ligacoes/01900000-0000-7000-8000-000000000000"
	for _, r := range [][2]string{{http.MethodGet, "/v1/contatos/" + c.contato + "/ligacoes"}, {http.MethodGet, id},
		{http.MethodDelete, id}, {http.MethodGet, id + "/audio"}, {http.MethodPost, id + "/reprocessar"}} {
		if w := c.chamar(t, "", r[0], r[1]); w.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s: %d, quero 401", r[0], r[1], w.Code)
		}
	}
	if w := c.enviar(t, "", "", ogg); w.Code != http.StatusUnauthorized {
		t.Fatalf("enviar sem sessão: %d", w.Code)
	}
}
