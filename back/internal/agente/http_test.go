package agente

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/usuario"
	"github.com/Crud-Make/nm2/back/nicho/advocacia"
)

var nichoDeTeste = Nicho{
	Atendimento: advocacia.Atendimento, Operador: advocacia.Operador, Leitor: advocacia.Leitor,
	AvisoCliente: advocacia.AvisoCliente, Palavras: advocacia.Palavras(), Criado: advocacia.AgenteCriado,
}

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type ambiente struct {
	pool             *pgxpool.Pool
	m                *Modulo
	h                http.Handler
	tenantA, tenantB pgtype.UUID
	canais           map[pgtype.UUID]bool // tenant com canal conectado
	sessoes          sessoesFalsas
}

func novoTenant(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), "INSERT INTO tenants (nome) VALUES ('agente') RETURNING id").Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func novoUsuario(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', $2, 'admin', 'h') RETURNING id`, tenant, nome).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func novoAmbiente(t *testing.T) ambiente {
	t.Helper()
	return novoAmbienteComChave(t, true)
}

func novoAmbienteComChave(t *testing.T, temChaveIA bool) ambiente {
	t.Helper()
	pool := testebanco.Pool(t)
	a := ambiente{pool: pool, tenantA: novoTenant(t, pool), tenantB: novoTenant(t, pool), canais: map[pgtype.UUID]bool{}}
	canal := func(_ context.Context, tenant pgtype.UUID) (bool, error) { return a.canais[tenant], nil }
	a.m = New(Montagem{Pool: pool, Nicho: nichoDeTeste, TemChaveIA: func(context.Context) bool { return temChaveIA }, CanalConectado: canal, Nomes: usuario.New(pool).Nomes})
	v := sessoesFalsas{
		"admin-a": {TenantID: a.tenantA, UsuarioID: novoUsuario(t, pool, a.tenantA, "Admin A"), Papel: sessao.Admin},
		"atend-a": {TenantID: a.tenantA, UsuarioID: novoUsuario(t, pool, a.tenantA, "Atendente A"), Papel: sessao.Atendente},
		"admin-b": {TenantID: a.tenantB, UsuarioID: novoUsuario(t, pool, a.tenantB, "Admin B"), Papel: sessao.Admin},
	}
	a.h, a.sessoes = servidor.New(nil, "dev", a.m.Rotas(v)...), v
	return a
}

func (a ambiente) chamar(t *testing.T, metodo, caminho, cookie, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	a.h.ServeHTTP(resp, req)
	return resp
}

func (a ambiente) listar(t *testing.T, cookie string) map[string]agenteJSON {
	t.Helper()
	resp := a.chamar(t, http.MethodGet, "/v1/agentes", cookie, "")
	if resp.Code != http.StatusOK {
		t.Fatalf("listar = %d %s", resp.Code, resp.Body)
	}
	var corpo struct{ Itens []agenteJSON }
	if err := json.Unmarshal(resp.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	por := map[string]agenteJSON{}
	for _, i := range corpo.Itens {
		por[i.Papel] = i
	}
	return por
}

// Cenário 26 (e spec 026, cenário 37): escritório novo tem os quatro papéis, desligados, com a versão 1 publicada.
func TestPapeisProntos(t *testing.T) {
	a := novoAmbiente(t)
	for range 2 { // repetir não duplica
		por := a.listar(t, "atend-a")
		if len(por) != 4 {
			t.Fatalf("papéis = %v, quero 4", por)
		}
		for _, p := range []string{PapelAtendimento, PapelOperador, PapelLeitor, PapelAvisoCliente} {
			if g := por[p]; g.Ligado || g.VersaoPublicada != 1 {
				t.Errorf("%s = %+v, quero desligado na versão 1", p, g)
			}
		}
	}
	// Cenário 32: a versão guarda só as do escritório; as do nicho vêm fixas na leitura, e só no Atendimento.
	var palavras int
	err := a.pool.QueryRow(t.Context(), `SELECT cardinality(v.palavras_passagem) FROM versoes_agente v
		JOIN agentes ag ON ag.id = v.agente_id WHERE ag.tenant_id = $1 AND ag.papel = 'atendimento'`, a.tenantA).Scan(&palavras)
	if err != nil || palavras != 0 {
		t.Errorf("palavras gravadas na versão 1 = %d, %v; quero 0", palavras, err)
	}
	por := a.listar(t, "atend-a")
	if len(por[PapelAtendimento].PalavrasDoNicho) == 0 || len(por[PapelOperador].PalavrasDoNicho) != 0 {
		t.Errorf("palavras do nicho: atendimento %v, operador %v", por[PapelAtendimento].PalavrasDoNicho, por[PapelOperador].PalavrasDoNicho)
	}
	if g := por[PapelAtendimento]; g.Rascunho != nil || g.BloqueioPublicar != MotivoSemRascunho || g.Publicada.Instrucoes != advocacia.Atendimento {
		t.Errorf("atendimento novo = %+v", g)
	}
}

// Cenário 33: ligar vale para o escritório que ligou e não toca no outro; desligar não apaga versão.
func TestLigarEDesligar(t *testing.T) {
	a := novoAmbiente(t)
	resp := a.chamar(t, http.MethodPut, "/v1/agentes/operador/ligado", "admin-a", `{"ligado":true}`)
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"ligado":true`) {
		t.Fatalf("ligar = %d %s", resp.Code, resp.Body)
	}
	if !a.listar(t, "admin-a")[PapelOperador].Ligado {
		t.Error("operador de A não ficou ligado")
	}
	if a.listar(t, "admin-b")[PapelOperador].Ligado {
		t.Error("ligar em A ligou o operador de B")
	}
	a.chamar(t, http.MethodPut, "/v1/agentes/operador/ligado", "admin-a", `{"ligado":false}`)
	if g := a.listar(t, "admin-a")[PapelOperador]; g.Ligado || g.VersaoPublicada != 1 {
		t.Errorf("depois de desligar = %+v", g)
	}
}

func TestRotasSegurancaECorpo(t *testing.T) {
	a := novoAmbiente(t)
	casos := []struct {
		nome, metodo, caminho, cookie, corpo string
		quer                                 int
	}{
		{"listar sem sessão", http.MethodGet, "/v1/agentes", "", "", 401},
		{"ligar sem sessão", http.MethodPut, "/v1/agentes/operador/ligado", "", `{"ligado":true}`, 401},
		{"ligar como atendente", http.MethodPut, "/v1/agentes/operador/ligado", "atend-a", `{"ligado":true}`, 403},
		{"corpo grande", http.MethodPut, "/v1/agentes/operador/ligado", "admin-a", `{"ligado":true,"x":"` + strings.Repeat("a", 300) + `"}`, 413},
		{"sem ligado", http.MethodPut, "/v1/agentes/operador/ligado", "admin-a", `{}`, 400},
		{"campo a mais", http.MethodPut, "/v1/agentes/operador/ligado", "admin-a", `{"ligado":true,"x":1}`, 400},
		{"json ruim", http.MethodPut, "/v1/agentes/operador/ligado", "admin-a", `{`, 400},
		{"papel fora", http.MethodPut, "/v1/agentes/vendas/ligado", "admin-a", `{"ligado":true}`, 400},
	}
	for _, c := range casos {
		resp := a.chamar(t, c.metodo, c.caminho, c.cookie, c.corpo)
		if resp.Code != c.quer {
			t.Errorf("%s = %d, quero %d", c.nome, resp.Code, c.quer)
		}
		if bytes.Contains(resp.Body.Bytes(), []byte("agentes")) && resp.Code >= 400 {
			t.Errorf("%s vazou detalhe interno: %s", c.nome, resp.Body)
		}
	}
	if a.listar(t, "admin-a")[PapelOperador].Ligado {
		t.Error("atendente conseguiu ligar o operador")
	}
}

// Decisão 010: sem ANTHROPIC_API_KEY nenhum papel liga; desligar continua permitido.
func TestLigarSemChaveDaIA(t *testing.T) {
	a := novoAmbienteComChave(t, false)
	resp := a.chamar(t, http.MethodPut, "/v1/agentes/atendimento/ligado", "admin-a", `{"ligado":true}`)
	if resp.Code != http.StatusConflict || !strings.Contains(resp.Body.String(), "O atendimento automático ainda não foi configurado no servidor") {
		t.Errorf("ligar sem chave = %d %s, quero 409 com o motivo", resp.Code, resp.Body)
	}
	if a.listar(t, "admin-a")[PapelAtendimento].Ligado {
		t.Error("ligou sem chave")
	}
	if resp := a.chamar(t, http.MethodPut, "/v1/agentes/atendimento/ligado", "admin-a", `{"ligado":false}`); resp.Code != http.StatusOK {
		t.Errorf("desligar sem chave = %d %s", resp.Code, resp.Body)
	}
}
