package tarefa

import (
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

type corpoTag struct {
	Nome *string `json:"nome"`
	Cor  *string `json:"cor"`
}

func listarTagsHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		ts, err := ListarTags(r.Context(), b, quem, id)
		responderOuFalhar(w, r, "listar tags", http.StatusOK, map[string]any{"itens": ts}, err)
	}
}

func criarTagHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := espacoVisivel(r.Context(), db.New(b), quem, id); err != nil {
			responderOuFalhar(w, r, "ver espaço", 0, nil, err)
			return
		}
		var c corpoTag
		if err := lerCorpo(r, &c); err != nil || c.Nome == nil || c.Cor == nil {
			recusarCorpo(w, err)
			return
		}
		t, err := CriarTag(r.Context(), b, quem, id, *c.Nome, *c.Cor)
		responderOuFalhar(w, r, "criar tag", http.StatusCreated, t, err)
	}
}

func editarTagHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := tagVisivel(r.Context(), db.New(b), quem, id); err != nil {
			responderOuFalhar(w, r, "ver tag", 0, nil, err)
			return
		}
		var c corpoTag
		if err := lerCorpo(r, &c); err != nil || (c.Nome == nil && c.Cor == nil) {
			recusarCorpo(w, err)
			return
		}
		t, err := EditarTag(r.Context(), b, quem, id, c.Nome, c.Cor)
		responderOuFalhar(w, r, "editar tag", http.StatusOK, t, err)
	}
}

func apagarTagHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		responderOuFalhar(w, r, "apagar tag", http.StatusNoContent, nil, ApagarTag(r.Context(), b, quem, id))
	}
}

func listarTiposHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		ts, err := ListarTipos(r.Context(), b, tenant)
		responderOuFalhar(w, r, "listar tipos", http.StatusOK, map[string]any{"itens": ts}, err)
	}
}

func criarTipoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		var c struct {
			Nome  *string `json:"nome"`
			Icone *string `json:"icone"`
		}
		if err := lerCorpo(r, &c); err != nil || c.Nome == nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := CriarTipo(r.Context(), b, quem, *c.Nome, c.Icone)
		responderOuFalhar(w, r, "criar tipo", http.StatusCreated, t, err)
	}
}

func editarTipoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if err := tipoExiste(r.Context(), b, tenant, id); err != nil {
			responderOuFalhar(w, r, "ver tipo", 0, nil, err)
			return
		}
		var c struct {
			Nome  *string  `json:"nome"`
			Icone opcional `json:"icone"`
		}
		if err := lerCorpo(r, &c); err != nil || (c.Nome == nil && !c.Icone.presente) {
			recusarCorpo(w, err)
			return
		}
		t, err := EditarTipo(r.Context(), b, tenant, id, c.Nome, c.Icone.presente, c.Icone.valor)
		responderOuFalhar(w, r, "editar tipo", http.StatusOK, t, err)
	}
}

func apagarTipoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		responderOuFalhar(w, r, "apagar tipo", http.StatusNoContent, nil, ApagarTipo(r.Context(), b, tenant, id))
	}
}
