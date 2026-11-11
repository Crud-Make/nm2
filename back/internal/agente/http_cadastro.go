package agente

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max do contrato nas rotas do cadastro (spec 029).
const (
	corpoMaxCadastro = 8192
	corpoMaxNumeros  = 4096
)

// rotasCadastro são criar, editar, duplicar, arquivar e ligar a números (spec 029, cenários 1 e 5 a 8): só admin.
func (m *Modulo) rotasCadastro(v sessao.Validador) []rota.Rota {
	adm := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/agentes", Handler: limitarCorpo(corpoMaxCadastro, adm(m.criarHTTP))},
		{Metodo: http.MethodPut, Caminho: "/v1/agentes/{papel}/cadastro", Handler: limitarCorpo(corpoMaxCadastro, adm(m.editarCadastroHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/agentes/{papel}/duplicar", Handler: adm(m.duplicarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/agentes/{papel}/arquivar", Handler: adm(m.arquivarHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/agentes/{papel}/numeros", Handler: limitarCorpo(corpoMaxNumeros, adm(m.definirNumerosHTTP))},
	}
}

type cadastroJSON struct {
	Nome     *string   `json:"nome"`
	Assunto  *string   `json:"assunto"`
	Exemplos *[]string `json:"exemplos"`
}

// lerCadastro: false = a resposta (413 ou 400) já foi escrita.
func lerCadastro(w http.ResponseWriter, r *http.Request) (Cadastro, bool) {
	var c cadastroJSON
	if !lerCorpo(w, r, corpoMaxCadastro, &c) {
		return Cadastro{}, false
	}
	if c.Nome == nil || c.Assunto == nil || c.Exemplos == nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return Cadastro{}, false
	}
	return Cadastro{Nome: *c.Nome, Assunto: *c.Assunto, Exemplos: *c.Exemplos}, true
}

func (m *Modulo) criarHTTP(w http.ResponseWriter, r *http.Request) {
	c, ok := lerCadastro(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	a, err := m.Criar(r.Context(), quem.TenantID, c)
	if err != nil {
		falhar(w, r, "criar", err)
		return
	}
	responder(w, http.StatusCreated, paraJSON(a))
}

func (m *Modulo) editarCadastroHTTP(w http.ResponseWriter, r *http.Request) {
	if !m.agenteDoCaminho(w, r) {
		return
	}
	c, ok := lerCadastro(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	a, err := m.EditarCadastro(r.Context(), tenant, r.PathValue("papel"), c)
	if err != nil {
		falhar(w, r, "editar cadastro", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(a))
}

func (m *Modulo) duplicarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	a, err := m.Duplicar(r.Context(), tenant, r.PathValue("papel"))
	if err != nil {
		falhar(w, r, "duplicar", err)
		return
	}
	responder(w, http.StatusCreated, paraJSON(a))
}

func (m *Modulo) arquivarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	a, err := m.Arquivar(r.Context(), tenant, r.PathValue("papel"))
	if err != nil {
		falhar(w, r, "arquivar", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(a))
}

func (m *Modulo) definirNumerosHTTP(w http.ResponseWriter, r *http.Request) {
	if !m.agenteDoCaminho(w, r) {
		return
	}
	var corpo numerosJSON
	if !lerCorpo(w, r, corpoMaxNumeros, &corpo) {
		return
	}
	if corpo.Todos == nil || corpo.Numeros == nil || corpo.Instagram == nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	n := Numeros{Todos: *corpo.Todos, Numeros: *corpo.Numeros, Instagram: *corpo.Instagram}
	a, err := m.DefinirNumeros(r.Context(), tenant, r.PathValue("papel"), n)
	if err != nil {
		falhar(w, r, "definir números", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(a))
}

// agenteDoCaminho dá 404 ao agente criado de outro escritório antes de ler o corpo; o papel do sistema é sempre do
// escritório da sessão e passa direto (pode nem existir ainda: o caso de uso o garante). false = a resposta já foi escrita.
func (m *Modulo) agenteDoCaminho(w http.ResponseWriter, r *http.Request) bool {
	chave := r.PathValue("papel")
	if conferirPapel(chave) == nil {
		return true
	}
	tenant, _ := sessao.TenantID(r.Context())
	if _, err := chaveParaEscrever(r.Context(), m.pool, tenant, chave); err != nil {
		falhar(w, r, "achar agente", err)
		return false
	}
	return true
}
