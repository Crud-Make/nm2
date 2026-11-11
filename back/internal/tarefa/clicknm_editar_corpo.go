package tarefa

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// campo separa ausente (não muda) de null (limpa) num campo que não é texto.
type campo[T any] struct {
	presente bool
	valor    *T
}

func (c *campo[T]) UnmarshalJSON(b []byte) error {
	c.presente = true
	if bytes.Equal(b, []byte("null")) {
		return nil
	}
	c.valor = new(T)
	return json.Unmarshal(b, c.valor)
}

// corpoEditarClickNM são os campos da 055-B no PATCH.
type corpoEditarClickNM struct {
	TarefaPaiID    opcional             `json:"tarefaPaiId"`
	TipoID         opcional             `json:"tipoId"`
	DescricaoRica  campo[DescricaoRica] `json:"descricaoRica"`
	ResponsavelIDs *[]string            `json:"responsavelIds"`
	ObservadorIDs  *[]string            `json:"observadorIds"`
	TagIDs         *[]string            `json:"tagIds"`
	PrazoComHora   *bool                `json:"prazoComHora"`
	EstimativaMin  campo[int32]         `json:"estimativaMin"`
	Pontos         campo[int32]         `json:"pontos"`
	Recorrencia    campo[Recorrencia]   `json:"recorrencia"`
	Arquivada      *bool                `json:"arquivada"`
}

func (c corpoEditarClickNM) vazio() bool {
	return !c.TarefaPaiID.presente && !c.TipoID.presente && !c.DescricaoRica.presente && c.ResponsavelIDs == nil &&
		c.ObservadorIDs == nil && c.TagIDs == nil && c.PrazoComHora == nil && !c.EstimativaMin.presente &&
		!c.Pontos.presente && !c.Recorrencia.presente && c.Arquivada == nil
}

// aplicar põe os campos presentes na edição e devolve as listas a trocar, ou o status e o título do erro.
func (c corpoEditarClickNM) aplicar(p *db.EditarTarefaParams) (Listas, int, string) {
	var l Listas
	var ok [3]bool
	l.ResponsavelIDs, ok[0] = idsDoCorpo(c.ResponsavelIDs, 20)
	l.ObservadorIDs, ok[1] = idsDoCorpo(c.ObservadorIDs, 50)
	l.TagIDs, ok[2] = idsDoCorpo(c.TagIDs, 50)
	if !ok[0] || !ok[1] || !ok[2] || !uuidOpcional(c.TarefaPaiID.valor, &p.TarefaPaiID) || !uuidOpcional(c.TipoID.valor, &p.TipoID) {
		return l, http.StatusBadRequest, "Dados da tarefa inválidos"
	}
	p.MudarPai, p.MudarTipoID, p.MudarEstimativa, p.MudarPontos = c.TarefaPaiID.presente, c.TipoID.presente, c.EstimativaMin.presente, c.Pontos.presente
	if t := numeroInvalido(c.EstimativaMin.valor, c.Pontos.valor); t != "" {
		return l, http.StatusUnprocessableEntity, t
	}
	p.EstimativaMin, p.Pontos = int4(c.EstimativaMin.valor), int4(c.Pontos.valor)
	if c.PrazoComHora != nil {
		p.PrazoComHora = pgtype.Bool{Bool: *c.PrazoComHora, Valid: true}
	}
	if c.Arquivada != nil {
		p.MudarArquivada, p.Arquivada = true, *c.Arquivada
	}
	var t string
	p.MudarDescricaoRica, p.MudarRecorrencia = c.DescricaoRica.presente, c.Recorrencia.presente
	if c.DescricaoRica.valor != nil {
		if p.DescricaoRica, t = c.DescricaoRica.valor.valida(); t != "" {
			return l, http.StatusUnprocessableEntity, t
		}
	}
	if c.Recorrencia.valor != nil {
		if p.Recorrencia, t = c.Recorrencia.valor.valida(); t != "" {
			return l, http.StatusUnprocessableEntity, t
		}
	}
	return l, 0, ""
}
