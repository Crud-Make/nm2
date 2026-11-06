package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const tituloCampoNaoEncontrado = "Campo não encontrado"

// ValorCampo é o valor de um campo na tarefa (schema ValorCampo); Valor nulo = sem valor.
type ValorCampo struct {
	CampoID   string          `json:"campoId"`
	Valor     json.RawMessage `json:"valor"`
	Calculado bool            `json:"calculado"`
}

// campoDaTarefa confere a tarefa (espaço privado, 055-A1) e devolve o campo se ele vale na lista dela; fora de vigor
// (de outra lista, na lixeira, de outro tenant) é 404.
func campoDaTarefa(ctx context.Context, b Banco, quem sessao.Identidade, tarefa, campo pgtype.UUID) (CampoPersonalizado, error) {
	a, err := tarefaVisivel(ctx, b, quem, tarefa)
	if err != nil {
		return CampoPersonalizado{}, err
	}
	cs, err := camposEmVigor(ctx, db.New(b), quem, a.ListaID)
	if err != nil {
		return CampoPersonalizado{}, err
	}
	for _, c := range cs {
		if c.ID == campo.String() {
			return c.CampoPersonalizado, nil
		}
	}
	return CampoPersonalizado{}, &ErrVinculo{tituloCampoNaoEncontrado}
}

// PreencherCampo grava o valor conferido pelo tipo (nulo limpa); o mesmo valor volta sem gravar nem histórico. A
// escrita grava o histórico "campo:<id>" e publica tarefa.atualizada.v1 (spec 055-C).
func PreencherCampo(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, tarefa, campo pgtype.UUID, bruto []byte) (ValorCampo, error) {
	c, err := campoDaTarefa(ctx, b, quem, tarefa, campo)
	if err != nil {
		return ValorCampo{}, err
	}
	novo, err := valorConferido(ctx, b, d, quem, tarefa, c, bruto)
	if err != nil {
		return ValorCampo{}, err
	}
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error { return gravarValorNaTarefa(ctx, tx, quem, tarefa, campo, novo) })
	return ValorCampo{CampoID: c.ID, Valor: novo}, err
}

// gravarValorNaTarefa trava a tarefa (o "antes" sem corrida), compara com o gravado e grava ou apaga.
func gravarValorNaTarefa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa, campo pgtype.UUID, novo []byte) error {
	antes, err := travarLinha(ctx, tx, quem.TenantID, tarefa)
	if err != nil {
		return err
	}
	q := db.New(tx)
	atual, err := valorGravado(ctx, q, quem.TenantID, tarefa, campo)
	if err != nil || mesmoJSON(atual, novo) {
		return err
	}
	if novo == nil {
		_, err = q.ApagarValorCampo(ctx, db.ApagarValorCampoParams{TenantID: quem.TenantID, TarefaID: tarefa, CampoID: campo})
	} else {
		_, err = q.GravarValorCampo(ctx, db.GravarValorCampoParams{TenantID: quem.TenantID, TarefaID: tarefa, CampoID: campo,
			Valor: novo, AtualizadoPor: quem.UsuarioID})
	}
	if err != nil {
		return fmt.Errorf("gravar valor do campo: %w", err)
	}
	return registrarEscrita(ctx, tx, quem, antes, Mudanca{Campo: "campo:" + campo.String(), Antes: bruto(atual), Depois: bruto(novo)})
}

// valorGravado é o valor atual do campo na tarefa; nil = sem valor.
func valorGravado(ctx context.Context, q *db.Queries, tenant, tarefa, campo pgtype.UUID) ([]byte, error) {
	vs, err := q.ValoresDaTarefa(ctx, db.ValoresDaTarefaParams{TenantID: tenant, TarefaID: tarefa})
	if err != nil {
		return nil, fmt.Errorf("valores da tarefa: %w", err)
	}
	for _, v := range vs {
		if v.CampoID == campo {
			return v.Valor, nil
		}
	}
	return nil, nil
}

// mesmoJSON compara pelo conteúdo: o jsonb volta com outra ordem de chaves e espaços.
func mesmoJSON(a, b []byte) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	var va, vb any
	if json.Unmarshal(a, &va) != nil || json.Unmarshal(b, &vb) != nil {
		return false
	}
	return reflect.DeepEqual(va, vb)
}
