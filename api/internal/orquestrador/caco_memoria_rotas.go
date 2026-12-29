package orquestrador

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RotasMemoria entrega a tela "O que o Caco lembra" (spec 078): cada pessoa vê as suas e as do escritório.
func (n *Memorias) RotasMemoria(v sessao.Validador) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	const base = "/v1/caco/memorias"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base, Handler: proteger(120, n.listarMemoriasHTTP)},
		{Metodo: http.MethodPatch, Caminho: base + "/{id}", Handler: sessao.LimitarCorpo(2048, proteger(60, n.editarMemoriaHTTP))},
		{Metodo: http.MethodDelete, Caminho: base + "/{id}", Handler: proteger(60, n.esquecerMemoriaHTTP)},
	}
}

func (n *Memorias) listarMemoriasHTTP(w http.ResponseWriter, r *http.Request) {
	escopo := r.URL.Query().Get("escopo")
	switch escopo {
	case "":
		escopo = "todas"
	case "minhas", "escritorio", "todas":
	default:
		sessao.Problema(w, http.StatusBadRequest, "escopo inválido")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	itens, err := n.ListarMemorias(r.Context(), quem, escopo)
	responderInterna(w, r, map[string]any{"itens": itens}, err)
}

func (n *Memorias) editarMemoriaHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaProposta(w, r)
	if !ok {
		return
	}
	var c struct {
		Texto *string `json:"texto"`
		Tipo  *string `json:"tipo"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		recusarCorpo(w, err)
		return
	}
	var texto, tipo string
	if c.Texto != nil {
		texto = *c.Texto
		if texto == "" || utf8.RuneCountInString(texto) > textoMaxMemoria {
			sessao.Problema(w, http.StatusBadRequest, "texto deve ter de 1 a 500 caracteres")
			return
		}
	}
	if c.Tipo != nil {
		if tipo = *c.Tipo; !tiposEditaveis[tipo] {
			sessao.Problema(w, http.StatusBadRequest, "tipo inválido")
			return
		}
	}
	quem, _ := sessao.Ler(r.Context())
	m, err := n.EditarMemoria(r.Context(), quem, id, texto, tipo)
	if errors.Is(err, errMemoriaPrivada) {
		sessao.Problema(w, http.StatusBadRequest, tituloMemoriaPrivada)
		return
	}
	if errors.Is(err, errSoADirecao) {
		sessao.Problema(w, http.StatusForbidden, tituloSoADirecao)
		return
	}
	responderInterna(w, r, m, err)
}

func (n *Memorias) esquecerMemoriaHTTP(w http.ResponseWriter, r *http.Request) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	err := n.EsquecerMemoria(r.Context(), quem, id)
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return
	}
	if errors.Is(err, errSoADirecao) {
		sessao.Problema(w, http.StatusForbidden, tituloSoADirecao)
		return
	}
	if err != nil {
		falhar(w, r, "memória do Caco", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
