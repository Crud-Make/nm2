// Package clickupteste é um ClickUp falso (httptest) com fixtures realistas, para os testes do cliente e do importador.
package clickupteste

import (
	"embed"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// Token é o único token que o servidor falso aceita.
const Token = "pk_teste_000000_FALSO"

// Ids das fixtures, para o importador conferir o mapa.
const (
	WorkspaceID   = "9001"
	EspacoID      = "7001"
	PastaID       = "8001"
	ListaID       = "9101"
	ListaSemPasta = "9102"
	// EspacoDois e ListaDoEspacoDois só existem com ComDoisEspacos.
	EspacoDois        = "7002"
	ListaDoEspacoDois = "9201"
	ComentarioID      = "c1"
	// ConteudoAnexo é o corpo de /anexos/procuracao.pdf.
	ConteudoAnexo = "%PDF-1.4 procuracao"
)

//go:embed fixtures/*.json
var fixtures embed.FS

// falha é uma resposta forçada para os próximos pedidos à API.
type falha struct {
	status int
	reset  time.Time
}

// Servidor é o ClickUp falso; conta os pedidos e devolve as falhas enfileiradas antes das fixtures.
type Servidor struct {
	*httptest.Server
	mu        sync.Mutex
	falhas    []falha
	restantes int
	reset     time.Time
	pedidos   int
	// doisEspacos põe no workspace o espaço 7002, com a lista 9201 que usa o campo cf-texto do 7001
	doisEspacos bool
	// semDocs faz a API v3 de Docs responder 404 (plano sem a API)
	semDocs bool
	// assignees anota o parâmetro assignee de cada pedido a /time_entries
	assignees []string
	// trocas são as mudanças feitas nas fixtures depois de subir (Trocar)
	trocas map[string][]troca
	// mudadasDesde anota o date_updated_gt de cada pedido a /list/{id}/task
	mudadasDesde []string
	// acessos são as respostas de /acls por "tipo/id" (Privar, SemCampoPrivado...); sem uma, o item não é privado
	acessos map[string]acesso
	// espacos são os das pastas e listas que mudaram de lugar (MudarDeEspaco)
	espacos map[string]string
	// noArquivo troca o que vem com archived=true e false (MudarArquivo)
	noArquivo func(arquivado, pedido bool) bool
	historicoDeStatus
}

// Novo sobe o servidor falso com TLS (o cliente só baixa anexo por https) e o fecha no fim do teste.
func Novo(t testing.TB) *Servidor {
	t.Helper()
	s := &Servidor{restantes: -1}
	rotas := http.NewServeMux()
	rotas.HandleFunc("GET /api/v2/", s.api)
	rotas.HandleFunc("GET /api/v3/", s.docs)
	rotas.HandleFunc("GET /api/v2/task/{id}", s.tarefa)
	rotas.HandleFunc("GET /api/v2/task/{id}/time_in_status", tempoEmStatus(s))
	rotas.HandleFunc("GET /api/v2/task/bulk_time_in_status/task_ids", tempoEmStatus(s))
	rotas.HandleFunc("GET /api/v2/list/{id}", s.lugar)
	rotas.HandleFunc("GET /api/v2/folder/{id}", s.lugar)
	rotas.HandleFunc("GET /api/v3/workspaces/{ws}/{tipo}/{id}/acls", s.acls)
	rotas.HandleFunc("GET /api/v3/workspaces/{ws}/{tipo}/{id}/acls/effective", s.acls)
	rotas.HandleFunc("GET /anexos/procuracao.pdf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte(ConteudoAnexo))
	})
	rotas.HandleFunc("GET /anexos/grande.mp4", anexoGrande)
	rotas.HandleFunc("GET /anexos/status/{status}", func(w http.ResponseWriter, r *http.Request) {
		status, _ := strconv.Atoi(r.PathValue("status"))
		w.WriteHeader(status)
	})
	s.Server = httptest.NewTLSServer(rotas)
	t.Cleanup(s.Close)
	return s
}

// ComDoisEspacos acrescenta o espaço EspacoDois, cuja lista ListaDoEspacoDois usa o campo cf-texto (o mesmo da
// ListaID): o campo do workspace inteiro no ClickUp.
func (s *Servidor) ComDoisEspacos() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.doisEspacos = true
}

// Base é o endereço da API v2 falsa, para clickup.Novo.
func (s *Servidor) Base() string {
	return s.URL + "/api/v2"
}

// Cliente devolve um clickup.Cliente apontado para o servidor, que aceita anexos dele.
func (s *Servidor) Cliente(token string, opcoes ...clickup.Opcao) *clickup.Cliente {
	base := []clickup.Opcao{clickup.ComHTTP(s.Client()), clickup.ComAnexos(s.Client(), "127.0.0.1")}
	return clickup.Novo(s.Base(), token, append(base, opcoes...)...)
}

// Falhar faz os próximos n pedidos à API responderem com status (401, 500, 503...).
func (s *Servidor) Falhar(status, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for range n {
		s.falhas = append(s.falhas, falha{status: status})
	}
}

// Limitar faz o próximo pedido responder 429 com X-RateLimit-Reset em reset.
func (s *Servidor) Limitar(reset time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.falhas = append(s.falhas, falha{status: http.StatusTooManyRequests, reset: reset})
}

// Restantes faz as respostas trazerem X-RateLimit-Remaining = n e X-RateLimit-Reset = reset (n < 0 desliga).
func (s *Servidor) Restantes(n int, reset time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restantes, s.reset = n, reset
}

// Pedidos conta os pedidos que chegaram à API.
func (s *Servidor) Pedidos() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pedidos
}

func (s *Servidor) proximaFalha(w http.ResponseWriter) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pedidos++
	if s.restantes >= 0 {
		w.Header().Set("X-RateLimit-Limit", "100")
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(s.restantes))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(s.reset.Unix(), 10))
	}
	if len(s.falhas) == 0 {
		return false
	}
	f := s.falhas[0]
	s.falhas = s.falhas[1:]
	escreverFalha(w, f)
	return true
}

func escreverFalha(w http.ResponseWriter, f falha) {
	w.Header().Set("Content-Type", "application/json")
	switch f.status {
	case http.StatusUnauthorized:
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(`{"err":"Token invalid","ECODE":"OAUTH_025"}`))
	case http.StatusTooManyRequests:
		w.Header().Set("X-RateLimit-Limit", "100")
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(f.reset.Unix(), 10))
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(`{"err":"Rate limit reached","ECODE":"APP_002"}`))
	default:
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(`{"err":"Internal Server Error","ECODE":"SHARD_001"}`))
	}
}

func (s *Servidor) api(w http.ResponseWriter, r *http.Request) {
	if s.recusou(w, r) {
		return
	}
	if rotaTempo(strings.TrimPrefix(r.URL.Path, "/api/v2")) {
		s.tempo(w, r)
		return
	}
	nome, vazio := fixtureOuMeta(strings.TrimPrefix(r.URL.Path, "/api/v2"), r.URL.Query().Get("page"))
	s.mu.Lock()
	if s.doisEspacos && nome == "spaces_"+WorkspaceID+".json" {
		nome = "spaces_" + WorkspaceID + "_dois_espacos.json"
	}
	s.mu.Unlock()
	corpo, err := fs.ReadFile(fixtures, "fixtures/"+nome)
	switch {
	case err != nil && vazio != "":
		corpo = []byte(vazio)
	case err != nil:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"err":"Item not found","ECODE":"ITEM_015"}`))
		return
	}
	corpo = soDoArquivo(s, s.trocar(nome, corpo), r.URL.Query().Get("archived"))
	if strings.HasPrefix(nome, "tasks_") {
		corpo = semAnexos(soMudadas(s, corpo, r.URL.Query().Get("date_updated_gt")))
		if r.URL.Query().Get("include_timl") != "true" {
			corpo = soDeOrigem(corpo, strings.Split(nome, "_")[1])
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(strings.ReplaceAll(string(corpo), "{{BASE}}", s.URL)))
}
