package tarefa

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxPasta é o corpo-max de vincularTarefaAPasta no contrato.
const corpoMaxPasta = 256

// PastaHTTP serve vincularTarefaAPasta (spec 100, item 15).
type PastaHTTP struct {
	Banco Transacional
	Pasta PastaDoCliente
}

// RotasClickNMPasta entrega POST /v1/clicknm/tarefas/{id}/pasta, de equipe (atendente).
func RotasClickNMPasta(v sessao.Validador, p PastaHTTP) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), p.vincularHTTP)
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/clicknm/tarefas/{id}/pasta", Handler: LimitarCorpo(corpoMaxPasta, h)}}
}

func (p PastaHTTP) vincularHTTP(w http.ResponseWriter, r *http.Request) {
	var tarefa, cliente pgtype.UUID
	if tarefa.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, TituloNaoEncontrada)
		return
	}
	var c struct {
		ClienteID string `json:"clienteId"`
	}
	if err := LerCorpo(r, &c); err != nil || cliente.Scan(c.ClienteID) != nil {
		RecusarCorpo(w, err)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	v, err := VincularAPasta(r.Context(), p.Banco, p.Pasta, quem, AutorPasta{UsuarioID: quem.UsuarioID}, tarefa, cliente)
	if err != nil {
		falharPasta(w, r, err)
		return
	}
	Responder(w, http.StatusOK, v)
}

// falharPasta: recusa com o status dela (409, 422), 404 e 500 sem detalhe.
func falharPasta(w http.ResponseWriter, r *http.Request, err error) {
	if e, ok := errors.AsType[*ErrRegraClickNM](err); ok {
		ProblemaRegra(w, e)
		return
	}
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, TituloNaoEncontrada)
		return
	}
	falhar(w, r, "clicknm: vincular tarefa à pasta", err)
}
