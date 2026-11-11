package minutas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Dados pessoais do cliente de teste; o CPF tem dígito verificador válido.
const (
	nomeCliente = "Maria Aparecida Souza"
	cpfCliente  = "529.982.247-25"
	foneCliente = "5511987654321"
	emailCli    = "maria.souza@exemplo.com.br"
)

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

type ambiente struct {
	pool  *pgxpool.Pool
	m     *Modulo
	falso *iateste.Falso
	dir   string
	h     http.Handler
	a, b  escritorio
}

func novoAmbiente(t *testing.T, roteiro ...iateste.Passo) ambiente {
	t.Helper()
	pool := testebanco.Pool(t)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	f := iateste.Novo(roteiro...)
	e := ambiente{pool: pool, falso: f, dir: t.TempDir(), a: novoEscritorio(t, pool), b: novoEscritorio(t, pool)}
	arq, err := NovoArquivos(pool, e.dir)
	if err != nil {
		t.Fatal(err)
	}
	e.m = New(pool, f, arq)
	e.m.LigarFila(fila)
	v := sessoesFalsas{
		"sessao-a": {TenantID: e.a.tenant, UsuarioID: e.a.usuario, Papel: sessao.Atendente},
		"sessao-b": {TenantID: e.b.tenant, UsuarioID: e.b.usuario, Papel: sessao.Atendente},
	}
	e.h = servidor.New(nil, "dev", e.m.Rotas(v)...)
	return e
}

// novoEscritorio cria tenant, usuário, contato com ficha e uma conversa com resumo cheio de dado pessoal.
func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	var e escritorio
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('minutas') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@x.com', 'u', 'atendente', 'h' FROM tn RETURNING tenant_id, id),
		ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', $1, $2 FROM tn RETURNING id)
		SELECT us.tenant_id, us.id, ct.id FROM us, ct`, foneCliente, nomeCliente).Scan(&e.tenant, &e.usuario, &e.contato)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(t.Context(), `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, resumo)
		VALUES ($1, $2, 'whatsapp', now(), $3)`, e.tenant, e.contato,
		nomeCliente+" (CPF "+cpfCliente+", e-mail "+emailCli+") quer cobrar o aluguel atrasado desde março.")
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func (e ambiente) documento(t *testing.T, esc escritorio, estado, texto string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := e.pool.QueryRow(t.Context(), `INSERT INTO arquivos_minuta (tenant_id, contato_id, tipo, origem, nome_arquivo, mime,
		tamanho, sha256, estado, texto, criado_por) VALUES ($1, $2, 'processo', 'pdf', 'processo.pdf', 'application/pdf', 1,
		uuidv7()::text, $3, $4, $5)
		RETURNING id`, esc.tenant, esc.contato, estado, texto, esc.usuario).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e ambiente) chamar(t *testing.T, metodo, caminho, cookie, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	e.h.ServeHTTP(resp, req)
	return resp
}

// pedir faz o POST e devolve a minuta; chave é um uuid em texto.
func (e ambiente) pedir(t *testing.T, chave string, docs ...pgtype.UUID) Minuta {
	t.Helper()
	ids := make([]string, 0, len(docs))
	for _, d := range docs {
		ids = append(ids, d.String())
	}
	corpo, _ := json.Marshal(map[string]any{"contatoId": e.a.contato.String(), "titulo": "Petição inicial",
		"instrucao": "Ação de cobrança de aluguel", "documentoIds": ids, "chaveIdempotencia": chave})
	resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", string(corpo))
	if resp.Code != http.StatusAccepted {
		t.Fatalf("pedir = %d %s", resp.Code, resp.Body)
	}
	var m Minuta
	if err := json.Unmarshal(resp.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func (e ambiente) ver(t *testing.T, id string) Minuta {
	t.Helper()
	resp := e.chamar(t, http.MethodGet, "/v1/minutas/"+id, "sessao-a", "")
	if resp.Code != http.StatusOK {
		t.Fatalf("ver = %d %s", resp.Code, resp.Body)
	}
	var m Minuta
	if err := json.Unmarshal(resp.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func (e ambiente) gerar(t *testing.T, id string) {
	t.Helper()
	var u pgtype.UUID
	if err := u.Scan(id); err != nil {
		t.Fatal(err)
	}
	if err := e.m.Gerar(t.Context(), e.a.tenant, u); err != nil {
		t.Fatalf("gerar: %v", err)
	}
}

func (e ambiente) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
