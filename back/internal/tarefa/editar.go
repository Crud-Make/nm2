package tarefa

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// opcional separa campo ausente (fica como está) de null (limpa) no PATCH.
type opcional struct {
	presente bool
	valor    *string
}

func (o *opcional) UnmarshalJSON(b []byte) error {
	o.presente = true
	if bytes.Equal(b, []byte("null")) {
		return nil
	}
	return json.Unmarshal(b, &o.valor)
}

type corpoEditar struct {
	Descricao     *string  `json:"descricao"`
	ResponsavelID opcional `json:"responsavelId"`
	Prioridade    *string  `json:"prioridade"`
	Prazo         opcional `json:"prazo"`
	PrecisaAjuda  *bool    `json:"precisaAjuda"`
	corpoEditarEvento
	corpoEditarClickNM
}

// Edicao é o PATCH conferido: as colunas (nulo = não muda) e as listas (nil = não muda).
type Edicao struct {
	Campos db.EditarTarefaParams
	Listas
}

// mudanca monta a edição ou devolve o status e o título do erro (400 formato, 422 regra).
func (c corpoEditar) mudanca(e *Edicao) (int, string) {
	p := &e.Campos
	vazio := c.Descricao == nil && !c.ResponsavelID.presente && c.Prioridade == nil && !c.Prazo.presente && c.PrecisaAjuda == nil &&
		c.corpoEditarEvento.vazio() && c.corpoEditarClickNM.vazio()
	if vazio || !uuidOpcional(c.ResponsavelID.valor, &p.ResponsavelID) || (c.ResponsavelID.presente && c.ResponsavelIDs != nil) {
		return http.StatusBadRequest, "Dados da tarefa inválidos"
	}
	if st, titulo := c.basico(p); titulo != "" {
		return st, titulo
	}
	if st, titulo := c.corpoEditarEvento.aplicar(p); titulo != "" {
		return st, titulo
	}
	var st int
	var titulo string
	if e.Listas, st, titulo = c.corpoEditarClickNM.aplicar(p); titulo != "" {
		return st, titulo
	}
	if e.ResponsavelIDs != nil {
		p.MudarResponsavel, p.ResponsavelID = true, primeiroDe(e.ResponsavelIDs)
	}
	return 0, ""
}

// basico são os campos da 045: descrição, prioridade, prazo, responsável e "precisa de ajuda".
func (c corpoEditar) basico(p *db.EditarTarefaParams) (int, string) {
	p.MudarResponsavel, p.MudarPrazo = c.ResponsavelID.presente, c.Prazo.presente
	if c.PrecisaAjuda != nil {
		p.PrecisaAjuda = pgtype.Bool{Bool: *c.PrecisaAjuda, Valid: true}
	}
	if c.Descricao != nil {
		d := strings.TrimSpace(*c.Descricao)
		if titulo := descricaoInvalida(d); titulo != "" {
			return http.StatusUnprocessableEntity, titulo
		}
		p.Descricao = pgtype.Text{String: d, Valid: true}
	}
	if c.Prioridade != nil {
		if !prioridades[*c.Prioridade] {
			return http.StatusUnprocessableEntity, tituloPrioridade
		}
		p.Prioridade = pgtype.Text{String: *c.Prioridade, Valid: true}
	}
	if c.Prazo.valor != nil && !prazoDe(*c.Prazo.valor, &p.Prazo) {
		return http.StatusUnprocessableEntity, tituloPrazo
	}
	return 0, ""
}

// Editar muda os campos presentes na transação: confere pai, datas e tipo, grava as listas, o histórico e o
// tarefa.atualizada.v1; responsável novo publica tarefa.atribuida.v1 (item 7; spec 055-B, itens 10 e 17).
func Editar(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, id pgtype.UUID, e Edicao) (Tarefa, error) {
	if err := d.conferirPessoas(ctx, quem.TenantID, []pgtype.UUID{e.Campos.ResponsavelID}, e.ResponsavelIDs, e.ObservadorIDs); err != nil {
		return Tarefa{}, err
	}
	e.Campos.TenantID, e.Campos.ID, e.Campos.DuracaoPadrao = quem.TenantID, id, duracaoPadrao
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		return editarNaTransacao(ctx, tx, quem, e)
	})
	if err != nil {
		return Tarefa{}, err
	}
	return Ver(ctx, b, quem.TenantID, id)
}

func editarHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c corpoEditar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		var e Edicao
		if st, titulo := c.mudanca(&e); titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := Editar(r.Context(), b, d, quem, id, e)
		if err != nil {
			falhar(w, r, "editar tarefa", err)
			return
		}
		responder(w, http.StatusOK, t)
	}
}
