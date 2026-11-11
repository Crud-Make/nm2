package tarefa

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// As escritas do checklist são idempotentes pela semântica no PATCH e no DELETE; no POST a Idempotency-Key só tem o
// formato conferido, sem tabela (como o PUT lugar da A1).

func criarChecklistHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		id, ok := tarefaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Nome  string   `json:"nome"`
			Itens []string `json:"itens"`
		}
		if err := lerCorpo(r, &c); err != nil || len(c.Itens) > 100 {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		ck, err := CriarChecklist(r.Context(), b, quem, id, c.Nome, c.Itens)
		responderOuFalhar(w, r, "criar checklist", http.StatusCreated, ck, err)
	}
}

func editarChecklistHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoChecklist(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := checklistVisivel(r.Context(), b, quem, id); err != nil {
			responderOuFalhar(w, r, "ver checklist", 0, nil, err)
			return
		}
		var c struct {
			Nome    *string  `json:"nome"`
			Posicao *Posicao `json:"posicao"`
		}
		if err := lerCorpo(r, &c); err != nil || (c.Nome == nil && c.Posicao == nil) {
			recusarCorpo(w, err)
			return
		}
		ck, err := EditarChecklist(r.Context(), b, quem, id, c.Nome, c.Posicao)
		responderOuFalhar(w, r, "editar checklist", http.StatusOK, ck, err)
	}
}

func apagarChecklistHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoChecklist(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		responderOuFalhar(w, r, "apagar checklist", http.StatusNoContent, nil, ApagarChecklist(r.Context(), b, quem, id))
	}
}

func criarItemHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		id, ok := idDoChecklist(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := checklistVisivel(r.Context(), b, quem, id); err != nil {
			responderOuFalhar(w, r, "ver checklist", 0, nil, err)
			return
		}
		var c struct {
			Texto         string      `json:"texto"`
			PaiID         pgtype.UUID `json:"paiId"`
			ResponsavelID pgtype.UUID `json:"responsavelId"`
			Posicao       *Posicao    `json:"posicao"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		it, err := CriarItem(r.Context(), b, quem, id, NovoItem{c.Texto, c.PaiID, c.ResponsavelID, c.Posicao})
		responderOuFalhar(w, r, "criar item", http.StatusCreated, it, err)
	}
}

func editarItemHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoChecklist(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := itemVisivel(r.Context(), b, quem, id); err != nil {
			responderOuFalhar(w, r, "ver item", 0, nil, err)
			return
		}
		var c struct {
			Texto         *string  `json:"texto"`
			ResponsavelID opcional `json:"responsavelId"`
			Feito         *bool    `json:"feito"`
			PaiID         opcional `json:"paiId"`
			Posicao       *Posicao `json:"posicao"`
		}
		err := lerCorpo(r, &c)
		e := EdicaoItem{Texto: c.Texto, MudarResponsavel: c.ResponsavelID.presente, MudarPai: c.PaiID.presente, Feito: c.Feito, Posicao: c.Posicao}
		vazio := c.Texto == nil && !e.MudarResponsavel && c.Feito == nil && !e.MudarPai && c.Posicao == nil
		if err != nil || vazio || !uuidOpcional(c.ResponsavelID.valor, &e.ResponsavelID) || !uuidOpcional(c.PaiID.valor, &e.PaiID) {
			recusarCorpo(w, err)
			return
		}
		it, err := EditarItem(r.Context(), b, quem, id, e)
		responderOuFalhar(w, r, "editar item", http.StatusOK, it, err)
	}
}

func apagarItemHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoChecklist(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		responderOuFalhar(w, r, "apagar item", http.StatusNoContent, nil, ApagarItem(r.Context(), b, quem, id))
	}
}

// idDoChecklist lê o {id} do checklist ou do item; inválido é 404, como o inexistente.
func idDoChecklist(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloChecklistNaoEncontrado)
		return id, false
	}
	return id, true
}
