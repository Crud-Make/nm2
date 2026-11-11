package minutas

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxPerfil é o x-limites do POST e do PUT de /v1/perfis-escrita.
const corpoMaxPerfil = 32 << 10

type corpoPerfil struct {
	Nome              string          `json:"nome"`
	Campos            json.RawMessage `json:"campos"`
	PecaIDs           []string        `json:"pecaIds"`
	ChaveIdempotencia string          `json:"chaveIdempotencia"`
}

// lerCorpoPerfil responde 400 (JSON ou id malformado) ou 422 (campos fora do esquema) e devolve falso quando não serve.
func lerCorpoPerfil(w http.ResponseWriter, r *http.Request) (corpoPerfil, EntradaPerfil, bool) {
	var c corpoPerfil
	if !lerJSON(w, r, &c) {
		return c, EntradaPerfil{}, false
	}
	ids, ok := lerIDs(c.PecaIDs)
	if !ok {
		sessao.Problema(w, http.StatusBadRequest, "pecaIds invalido")
		return c, EntradaPerfil{}, false
	}
	campos, err := lerCampos(c.Campos)
	if err != nil {
		sessao.Problema(w, http.StatusUnprocessableEntity, "nome, campos ou pecas fora do limite")
		return c, EntradaPerfil{}, false
	}
	return c, EntradaPerfil{Nome: c.Nome, Campos: campos, PecaIDs: ids}, true
}

func lerIDs(textos []string) ([]pgtype.UUID, bool) {
	ids := make([]pgtype.UUID, 0, len(textos))
	for _, s := range textos {
		var id pgtype.UUID
		if id.Scan(s) != nil {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

// idPerfil lê o {id}; malformado responde 404, como o que não existe.
func idPerfil(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "perfil nao encontrado")
		return id, false
	}
	return id, true
}

func (m *Modulo) listarPerfisHTTP(w http.ResponseWriter, r *http.Request) {
	itens, err := m.ListarPerfis(r.Context(), quemDe(r))
	if err != nil {
		responderErro(w, r, "listar perfis", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) criarPerfilHTTP(w http.ResponseWriter, r *http.Request) {
	c, e, ok := lerCorpoPerfil(w, r)
	if !ok {
		return
	}
	var chave pgtype.UUID
	if chave.Scan(c.ChaveIdempotencia) != nil {
		sessao.Problema(w, http.StatusBadRequest, "chaveIdempotencia invalida")
		return
	}
	p, err := m.CriarPerfil(r.Context(), quemDe(r), e, chave)
	responderPerfil(w, r, http.StatusCreated, p, err)
}

func (m *Modulo) verPerfilHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idPerfil(w, r)
	if !ok {
		return
	}
	p, err := m.VerPerfil(r.Context(), quemDe(r), id)
	responderPerfil(w, r, http.StatusOK, p, err)
}

func (m *Modulo) editarPerfilHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idPerfil(w, r)
	if !ok {
		return
	}
	// O 404 do perfil alheio vem antes de ler o corpo (Security Gate).
	if _, err := m.VerPerfil(r.Context(), quemDe(r), id); err != nil {
		responderPerfil(w, r, http.StatusOK, PerfilEscrita{}, err)
		return
	}
	_, e, ok := lerCorpoPerfil(w, r)
	if !ok {
		return
	}
	p, err := m.EditarPerfil(r.Context(), quemDe(r), id, e)
	responderPerfil(w, r, http.StatusOK, p, err)
}

func (m *Modulo) apagarPerfilHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idPerfil(w, r)
	if !ok {
		return
	}
	if err := m.ApagarPerfil(r.Context(), quemDe(r), id); err != nil {
		responderPerfil(w, r, 0, PerfilEscrita{}, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// responderPerfil traduz os erros dos casos de uso do perfil; sem erro, responde o perfil com o status.
func responderPerfil(w http.ResponseWriter, r *http.Request, status int, p PerfilEscrita, err error) {
	peca, pecaFora := errors.AsType[PecaInvalida](err)
	switch {
	case err == nil:
		responder(w, status, p)
	case errors.Is(err, ErrPerfilNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "perfil nao encontrado")
	case errors.Is(err, ErrNomeRepetido):
		problemaComDetalhe(w, http.StatusConflict, "nome repetido", "Já existe um perfil seu com esse nome.")
	case errors.Is(err, ErrPerfilInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "nome, campos ou pecas fora do limite")
	case pecaFora:
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "peca invalida", peca.Error())
	default:
		responderErro(w, r, "perfil de escrita", err)
	}
}
