package servidor

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// API Security Gate com banco: sessão vencida e revogada (401), papel abaixo (403) e rajada (429).

const senhaDoGate = "senha-do-gate-123"

// maxDaRajada é o primeiro número de x-limites.rate-limit ("5 falhas/15min por email" → 5).
var maxDaRajada = regexp.MustCompile(`^(\d+)`)

type logado struct {
	cookie *http.Cookie
	email  string
}

func TestSecurityGateComSessao(t *testing.T) {
	pool := testebanco.Pool(t)
	for _, op := range lerContrato(t) {
		t.Run(op.Metodo+" "+op.Caminho, func(t *testing.T) {
			// Em paralelo: cada rota tem servidor, escritório e usuário próprios, e o argon2 de cada login pesa.
			t.Parallel()
			// Servidor novo por rota: os contadores de rate limit começam zerados.
			h := New(pool, "dev", rotasDosModulos(t, pool)...)
			if op.Auth == "sessao" {
				atendente := criarLogado(t, pool, h, sessao.Atendente)
				conferirSessaoMorta(t, pool, h, op, atendente)
				if op.Papel == string(sessao.Admin) {
					if resp := pedirCom(t, h, op, atendente.cookie, nil); resp.Code != http.StatusForbidden {
						t.Errorf("atendente em rota admin = %d, quero 403", resp.Code)
					}
					// Spec 040-A, 5a: gestor tem os poderes de atendente; rota admin continua 403.
					gestor := criarLogado(t, pool, h, sessao.Gestor)
					if resp := pedirCom(t, h, op, gestor.cookie, nil); resp.Code != http.StatusForbidden {
						t.Errorf("gestor em rota admin = %d, quero 403", resp.Code)
					}
				}
				if op.Papel == "dono_plataforma" {
					admin := criarLogado(t, pool, h, sessao.Admin)
					if resp := pedirCom(t, h, op, admin.cookie, nil); resp.Code != http.StatusNotFound {
						t.Errorf("admin fora de DONOS_PLATAFORMA em rota do dono = %d, quero 404", resp.Code)
					}
				}
			}
			if op.Auth == "chave-canal" {
				conferirChaveCanalMorta(t, pool, h, op)
			}
			conferirRajada(t, pool, h, op)
		})
	}
}

// conferirSessaoMorta prova que sessão vencida (prazo ou teto) e revogada dão 401.
func conferirSessaoMorta(t *testing.T, pool *pgxpool.Pool, h http.Handler, op operacao, u logado) {
	t.Helper()
	mortas := map[string]string{
		"vencida":  "expira_em = now() - interval '1 second'",
		"no teto":  "expira_absoluta_em = now() - interval '1 second'",
		"revogada": "revogada_em = now()",
	}
	for nome, ajuste := range mortas {
		cookie := logar(t, h, u.email)
		_, err := pool.Exec(t.Context(), "UPDATE sessoes SET "+ajuste+" WHERE token_hash = $1", sessao.HashToken(cookie.Value))
		if err != nil {
			t.Fatal(err)
		}
		if resp := pedirCom(t, h, op, cookie, nil); resp.Code != http.StatusUnauthorized {
			t.Errorf("sessão %s = %d, quero 401", nome, resp.Code)
		}
	}
}

// conferirRajada manda max+1 pedidos iguais: o último precisa dar 429 com Retry-After.
func conferirRajada(t *testing.T, pool *pgxpool.Pool, h http.Handler, op operacao) {
	t.Helper()
	if op.Limites == nil || op.Limites.RateLimit == "nenhum" {
		return
	}
	achado := maxDaRajada.FindStringSubmatch(op.Limites.RateLimit)
	if achado == nil {
		t.Fatalf("rate-limit %q não começa pelo máximo", op.Limites.RateLimit)
	}
	maximo, _ := strconv.Atoi(achado[1]) // a regexp só aceita dígitos
	if op.Auth == "chave-canal" {
		conferirRajadaCanal(t, pool, h, op, maximo)
		return
	}
	var cookie *http.Cookie
	if op.Auth == "sessao" {
		cookie = criarLogado(t, pool, h, sessao.Admin).cookie
	}
	var resp *httptest.ResponseRecorder
	for range maximo + 1 {
		resp = pedirCom(t, h, op, cookie, op.exemplo(t))
	}
	if resp.Code != http.StatusTooManyRequests || resp.Header().Get("Retry-After") == "" {
		t.Errorf("pedido %d da rajada = %d (Retry-After %q), quero 429 com Retry-After",
			maximo+1, resp.Code, resp.Header().Get("Retry-After"))
	}
}

// criarLogado cria um escritório novo com um usuário do papel pedido e devolve a sessão dele.
func criarLogado(t *testing.T, pool *pgxpool.Pool, h http.Handler, papel sessao.Papel) logado {
	t.Helper()
	var tenantID pgtype.UUID
	if err := pool.QueryRow(t.Context(), "INSERT INTO tenants (nome) VALUES ('gate') RETURNING id").Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	u := logado{email: "gate-" + tenantID.String() + "@exemplo.invalid"}
	novo := usuario.Novo{Email: u.email, Nome: "Gate", Papel: papel, Senha: senhaDoGate}
	if err := usuario.Criar(t.Context(), pool, tenantID, novo); err != nil {
		t.Fatal(err)
	}
	// Hash barato no lugar do de produção: o login lê os parâmetros do próprio hash, e o argon2 de 19 MiB sob -race
	// em cada login do gate pesava a maior parte do tempo do pacote.
	if _, err := pool.Exec(t.Context(), "UPDATE usuarios SET senha_hash = $1 WHERE email = $2", hashBaratoDoGate(), u.email); err != nil {
		t.Fatal(err)
	}
	u.cookie = logar(t, h, u.email)
	return u
}

func logar(t *testing.T, h http.Handler, email string) *http.Cookie {
	t.Helper()
	corpo, _ := json.Marshal(map[string]string{"email": email, "senha": senhaDoGate}) // map de string sempre serializa
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/sessao", bytes.NewReader(corpo)))
	for _, c := range resp.Result().Cookies() {
		if c.Name == sessao.NomeCookie {
			return c
		}
	}
	t.Fatalf("login de %s = %d, sem cookie de sessão", email, resp.Code)
	return nil
}

func pedirCom(t *testing.T, h http.Handler, op operacao, cookie *http.Cookie, corpo []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), op.Metodo, parametroDeCaminho.ReplaceAllString(op.Caminho, "x"), bytes.NewReader(corpo))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	return resp
}

// hashBaratoDoGate é o hash da senhaDoGate em argon2id com o custo mínimo (8 KiB, 1 iteração), no formato PHC.
var hashBaratoDoGate = sync.OnceValue(func() string {
	sal := []byte("sal-fixo-do-gate")
	chave := argon2.IDKey([]byte(senhaDoGate), sal, 1, 8, 1, 32)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=8,t=1,p=1$%s$%s", argon2.Version, b64.EncodeToString(sal), b64.EncodeToString(chave))
})
