package tarefa

import (
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Handlers do duplicar e dos templates de estrutura (spec 055-A2, item 9).

func duplicarNoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		tipo, id, ok := donoVisivel(w, r, b)
		if !ok {
			return
		}
		var p PedidoDuplicarNo
		if err := LerCorpo(r, &p); err != nil || p.ComTarefas == nil {
			RecusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		n, err := DuplicarNo(r.Context(), b, quem, tipo, id, p, chave)
		if err != nil {
			FalharClickNM(w, r, "duplicar nó", err)
			return
		}
		Responder(w, http.StatusCreated, n)
	}
}

func salvarTemplateHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		tipo, id, ok := donoVisivel(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Nome *string `json:"nome"`
		}
		if err := LerCorpo(r, &c); err != nil || c.Nome == nil {
			RecusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		m, err := SalvarComoTemplate(r.Context(), b, quem, tipo, id, *c.Nome, chave)
		if err != nil {
			FalharClickNM(w, r, "salvar template de estrutura", err)
			return
		}
		Responder(w, http.StatusCreated, m)
	}
}

func listarModelosEstruturaHTTP(b Transacional) http.HandlerFunc {
	tipos := map[string]bool{"": true, noEspaco: true, noPasta: true, noLista: true}
	return func(w http.ResponseWriter, r *http.Request) {
		tipo := r.URL.Query().Get("tipo")
		if !tipos[tipo] {
			sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		m, err := ListarModelosEstrutura(r.Context(), b, tenant, tipo)
		if err != nil {
			FalharClickNM(w, r, "listar templates de estrutura", err)
			return
		}
		Responder(w, http.StatusOK, map[string]any{"itens": m})
	}
}
