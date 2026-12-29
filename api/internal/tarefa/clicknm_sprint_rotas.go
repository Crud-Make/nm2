package tarefa

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const corpoMaxSprints = 1024

// RotasClickNMSprints são as rotas das sprints (spec 055-J): configurar é do gestor, ler é da equipe.
func RotasClickNMSprints(v sessao.Validador, b Transacional) []rota.Rota {
	proteger := func(minimo sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, minimo, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/espacos/{id}/sprints", Handler: LimitarCorpo(corpoMaxSprints, proteger(sessao.Gestor, 30, ativarSprintsHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/pastas/{id}/sprints", Handler: proteger(sessao.Atendente, 120, verSprintsHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/pastas/{id}/sprints", Handler: LimitarCorpo(corpoMaxSprints, proteger(sessao.Gestor, 30, editarSprintsHTTP(b)))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/pastas/{id}/sprints/proxima", Handler: proteger(sessao.Gestor, 30, proximaSprintHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/listas/{id}/sprint/travar-previsao", Handler: proteger(sessao.Gestor, 30, travarPrevisaoHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/listas/{id}/sprint/mover-abertas", Handler: LimitarCorpo(corpoMaxSprints, proteger(sessao.Gestor, 30, moverAbertasHTTP(b)))},
	}
}

// lerConfigSprints lê o corpo da config; no ativar o corpo vazio vale a padrão, no PATCH é 400.
func lerConfigSprints(w http.ResponseWriter, r *http.Request, opcional bool) (EntradaConfigSprints, bool) {
	var e EntradaConfigSprints
	err := LerCorpo(r, &e)
	if opcional && errors.Is(err, io.EOF) {
		return e, true
	}
	if err != nil || e.vazia() {
		RecusarCorpo(w, err)
		return e, false
	}
	if t := e.conferir(); t != "" {
		sessao.Problema(w, http.StatusUnprocessableEntity, t)
		return e, false
	}
	return e, true
}

func ativarSprintsHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		espaco, ok := noVisivel(w, r, b, noEspaco)
		if !ok {
			return
		}
		e, ok := lerConfigSprints(w, r, true)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		s, criou, err := AtivarSprints(r.Context(), b, quem, espaco, e)
		if err != nil {
			FalharClickNM(w, r, "ativar sprints", err)
			return
		}
		status := http.StatusOK
		if criou {
			status = http.StatusCreated
		}
		Responder(w, status, s)
	}
}

func verSprintsHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pasta, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		s, err := VerSprintsDaPasta(r.Context(), b, quem, pasta)
		if err != nil {
			FalharClickNM(w, r, "ver sprints", err)
			return
		}
		Responder(w, http.StatusOK, s)
	}
}

func editarSprintsHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pasta, ok := noVisivel(w, r, b, noPasta)
		if !ok {
			return
		}
		e, ok := lerConfigSprints(w, r, false)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		s, err := EditarConfigSprints(r.Context(), b, quem, pasta, e)
		if err != nil {
			FalharClickNM(w, r, "editar sprints", err)
			return
		}
		Responder(w, http.StatusOK, s)
	}
}

func proximaSprintHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pasta, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		chave, ok := ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		s, err := CriarProximaSprint(r.Context(), b, quem, pasta, chave)
		if err != nil {
			FalharClickNM(w, r, "criar próxima sprint", err)
			return
		}
		Responder(w, http.StatusCreated, s)
	}
}

func travarPrevisaoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lista, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		s, err := TravarPrevisao(r.Context(), b, quem, lista)
		if err != nil {
			FalharClickNM(w, r, "travar previsão", err)
			return
		}
		Responder(w, http.StatusOK, s)
	}
}

func moverAbertasHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lista, ok := noVisivel(w, r, b, noLista)
		if !ok {
			return
		}
		var c struct {
			Mover   *bool `json:"mover"`
			Lembrar *bool `json:"lembrar"`
		}
		if err := LerCorpo(r, &c); err != nil || c.Lembrar == nil {
			RecusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		res, err := MoverAbertasSprintFechada(r.Context(), b, quem, lista, c.Mover == nil || *c.Mover, *c.Lembrar)
		if err != nil {
			FalharClickNM(w, r, "mover abertas", err)
			return
		}
		Responder(w, http.StatusOK, res)
	}
}
