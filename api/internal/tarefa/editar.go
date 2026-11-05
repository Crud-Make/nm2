package tarefa

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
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
}

// mudanca monta a edição ou devolve o status e o título do erro (400 formato, 422 regra).
func (c corpoEditar) mudanca(p *db.EditarTarefaParams) (int, string) {
	vazio := c.Descricao == nil && !c.ResponsavelID.presente && c.Prioridade == nil && !c.Prazo.presente && c.PrecisaAjuda == nil &&
		c.vazio()
	if vazio || !uuidOpcional(c.ResponsavelID.valor, &p.ResponsavelID) {
		return http.StatusBadRequest, "Dados da tarefa inválidos"
	}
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
	return c.aplicar(p)
}

// Editar muda os campos presentes; responsável novo publica tarefa.atribuida.v1 na mesma transação (item 7).
func Editar(ctx context.Context, b Transacional, d Donos, tenant pgtype.UUID, p db.EditarTarefaParams) (Tarefa, error) {
	if p.MudarResponsavel {
		if err := d.conferirResponsavel(ctx, tenant, p.ResponsavelID); err != nil {
			return Tarefa{}, err
		}
	}
	p.TenantID, p.DuracaoPadrao = tenant, duracaoPadrao
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		r, err := db.New(tx).EditarTarefa(ctx, p)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if v, ok := errors.AsType[*ErrVinculo](vinculoDaFK(err)); ok {
			return v
		}
		if err != nil {
			return fmt.Errorf("editar tarefa: %w", err)
		}
		if !r.ResponsavelID.Valid || r.ResponsavelID == r.ResponsavelAnterior {
			return nil
		}
		// a chave leva o anterior e o novo: devolver a quem já teve a tarefa é outra atribuição
		chave := r.ID.String() + "|" + idOuVazio(r.ResponsavelAnterior) + "|" + r.ResponsavelID.String()
		dados := eventos.Dados{"tarefaId": r.ID.String(), "responsavelId": r.ResponsavelID.String()}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: EventoAtribuida, Chave: chave, Dados: dados})
	})
	if err != nil {
		return Tarefa{}, err
	}
	return Ver(ctx, b, tenant, p.ID)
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
		p := db.EditarTarefaParams{ID: id}
		if st, titulo := c.mudanca(&p); titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		t, err := Editar(r.Context(), b, d, tenant, p)
		if err != nil {
			falhar(w, r, "editar tarefa", err)
			return
		}
		responder(w, http.StatusOK, t)
	}
}
