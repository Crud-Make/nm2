package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const tituloCampoNaoEncontrado = "Campo não encontrado"

// ValorCampo é o valor de um campo na tarefa (schema ValorCampo); Valor nulo = sem valor.
type ValorCampo struct {
	CampoID   string          `json:"campoId"`
	Valor     json.RawMessage `json:"valor"`
	Calculado bool            `json:"calculado"`
}

// campoDaTarefa confere a tarefa (espaço privado, 055-A1) e devolve o campo em vigor na lista dela; senão, 404.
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

// prefixoCampo é o começo do nome da linha de histórico de valor de campo ("campo:<id>").
const prefixoCampo = "campo:"

// PreencherCampo grava o valor (nulo limpa) com histórico "campo:<id>" e tarefa.atualizada.v1; o mesmo valor não grava.
func PreencherCampo(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, tarefa, campo pgtype.UUID, bruto []byte) (ValorCampo, error) {
	c, err := campoDaTarefa(ctx, b, quem, tarefa, campo)
	if err != nil {
		return ValorCampo{}, err
	}
	var v ValorCampo
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		v, err = conferirEGravar(ctx, tx, d, quem, tarefa, campo, bruto)
		return err
	})
	if err != nil {
		return ValorCampo{}, err
	}
	vs := []ValorCampo{v}
	err = mascararRelacoes(ctx, b, quem, vs, map[string]bool{c.ID: c.Tipo == tipoCampoRelacao})
	return vs[0], err
}

// conferirEGravar trava o campo antes de conferir: a opção removida ao mesmo tempo (EditarCampo) não entra no valor.
func conferirEGravar(ctx context.Context, tx pgx.Tx, d Donos, quem sessao.Identidade, tarefa, campo pgtype.UUID, bruto []byte) (ValorCampo, error) {
	linha, err := db.New(tx).TravarCampo(ctx, db.TravarCampoParams{TenantID: quem.TenantID, ID: campo})
	if errors.Is(err, pgx.ErrNoRows) {
		return ValorCampo{}, &ErrVinculo{tituloCampoNaoEncontrado} // foi para a lixeira ao mesmo tempo
	}
	if err != nil {
		return ValorCampo{}, fmt.Errorf("travar campo: %w", err)
	}
	c, err := campoDe(linha)
	if err != nil {
		return ValorCampo{}, err
	}
	novo, err := valorConferido(ctx, tx, d, quem, tarefa, c, bruto)
	if err != nil {
		return ValorCampo{}, err
	}
	novo, err = gravarValorNaTarefa(ctx, tx, quem, tarefa, c, novo)
	return ValorCampo{CampoID: c.ID, Valor: novo}, err
}

// gravarValorNaTarefa trava a tarefa (o "antes" sem corrida) e grava ou apaga; na relação, guarda as tarefas ocultas.
func gravarValorNaTarefa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa pgtype.UUID, c CampoPersonalizado, novo []byte) ([]byte, error) {
	antes, err := travarLinha(ctx, tx, quem.TenantID, tarefa)
	if err != nil {
		return nil, err
	}
	q, campo := db.New(tx), mustUUID(c.ID)
	atual, err := valorGravado(ctx, q, quem.TenantID, tarefa, campo)
	if err == nil && c.Tipo == tipoCampoRelacao {
		novo, err = comOcultas(ctx, tx, quem, c.ID, atual, novo)
	}
	if err != nil || mesmoJSON(atual, novo) {
		return novo, err
	}
	if novo == nil {
		_, err = q.ApagarValorCampo(ctx, db.ApagarValorCampoParams{TenantID: quem.TenantID, TarefaID: tarefa, CampoID: campo})
	} else {
		_, err = q.GravarValorCampo(ctx, db.GravarValorCampoParams{TenantID: quem.TenantID, TarefaID: tarefa, CampoID: campo,
			Valor: novo, AtualizadoPor: quem.UsuarioID})
	}
	if err != nil {
		return nil, fmt.Errorf("gravar valor do campo: %w", err)
	}
	return novo, registrarEscrita(ctx, tx, quem, antes, Mudanca{Campo: prefixoCampo + c.ID, Antes: bruto(atual), Depois: bruto(novo)})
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
