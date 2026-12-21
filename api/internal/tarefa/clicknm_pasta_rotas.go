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

// PastaHTTP serve vincularTarefaAPasta (spec 096, item 15).
type PastaHTTP struct {
	Banco Transacional
	Pasta PastaDoCliente
}

// RotasClickNMPasta entrega POST /v1/clicknm/tarefas/{id}/pasta, de equipe (atendente).
func RotasClickNMPasta(v sessao.Validador, p PastaHTTP) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), p.vincularHTTP)
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/clicknm/tarefas/{id}/pasta", Handler: limitarCorpo(corpoMaxPasta, h)}}
}

func (p PastaHTTP) vincularHTTP(w http.ResponseWriter, r *http.Request) {
	var tarefa, cliente pgtype.UUID
	if tarefa.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return
	}
	var c struct {
		ClienteID string `json:"clienteId"`
	}
	if err := lerCorpo(r, &c); err != nil || cliente.Scan(c.ClienteID) != nil {
		recusarCorpo(w, err)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if _, err := tarefaVisivel(r.Context(), p.Banco, quem, tarefa); err != nil {
		falharPasta(w, r, err)
		return
	}
	v, err := VincularAPasta(r.Context(), p.Banco, p.Pasta, quem, AutorPasta{UsuarioID: quem.UsuarioID}, tarefa, cliente)
	if err != nil {
		falharPasta(w, r, err)
		return
	}
	responder(w, http.StatusOK, v)
}

// falharPasta: recusa com o status dela (409, 422), 404 e 500 sem detalhe.
func falharPasta(w http.ResponseWriter, r *http.Request, err error) {
	if e, ok := errors.AsType[*ErrRegraClickNM](err); ok {
		ProblemaRegra(w, e)
		return
	}
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		return
	}
	falhar(w, r, "clicknm: vincular tarefa à pasta", err)
}
