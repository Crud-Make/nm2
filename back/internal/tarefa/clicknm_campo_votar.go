package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const tituloNaoEVotacao = "O campo não é de votação"

// VotarCampo dá (votar) ou tira o voto da pessoa; repetir não muda nada. O voto grava o histórico e publica o evento.
func VotarCampo(ctx context.Context, b Transacional, quem sessao.Identidade, tarefa, campo pgtype.UUID, votar bool) (ValorCampo, error) {
	c, err := campoDaTarefa(ctx, b, quem, tarefa, campo)
	if err != nil {
		return ValorCampo{}, err
	}
	if c.Tipo != tipoCampoVotacao {
		return ValorCampo{}, regraCampo(c.ID, tituloNaoEVotacao)
	}
	var v ValorCampo
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		v, err = gravarVoto(ctx, tx, quem, tarefa, campo, votar)
		return err
	})
	return v, err
}

// gravarVoto trava a tarefa (quem votou antes, sem corrida) e grava o histórico "campo:<id>" com quem votou.
func gravarVoto(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa, campo pgtype.UUID, votar bool) (ValorCampo, error) {
	linha, err := travarLinha(ctx, tx, quem.TenantID, tarefa)
	if err != nil {
		return ValorCampo{}, err
	}
	q := db.New(tx)
	antes, err := votosDaTarefa(ctx, q, quem.TenantID, tarefa)
	if err != nil {
		return ValorCampo{}, err
	}
	p := db.VotarParams{TenantID: quem.TenantID, CampoID: campo, TarefaID: tarefa, UsuarioID: quem.UsuarioID}
	var n int64
	if votar {
		n, err = q.Votar(ctx, p)
	} else {
		n, err = q.Desvotar(ctx, db.DesvotarParams(p))
	}
	if err != nil {
		return ValorCampo{}, fmt.Errorf("votar no campo: %w", err)
	}
	depois, err := votosDaTarefa(ctx, q, quem.TenantID, tarefa)
	if err != nil || n == 0 {
		return valorDosVotos(campo.String(), depois), err
	}
	id := campo.String()
	m := Mudanca{Campo: prefixoCampo + id, Antes: antes[id], Depois: depois[id]}
	return valorDosVotos(id, depois), registrarEscrita(ctx, tx, quem, linha, m)
}

// votosDaTarefa: quem votou em cada campo de votação da tarefa, na ordem do voto.
func votosDaTarefa(ctx context.Context, q *db.Queries, tenant, tarefa pgtype.UUID) (map[string][]pgtype.UUID, error) {
	ls, err := q.QuemVotou(ctx, db.QuemVotouParams{TenantID: tenant, TarefaID: tarefa})
	if err != nil {
		return nil, fmt.Errorf("votos da tarefa: %w", err)
	}
	votos := make(map[string][]pgtype.UUID, len(ls))
	for _, l := range ls {
		votos[l.CampoID.String()] = l.Usuarios
	}
	return votos, nil
}

// valorDosVotos: a votação é sempre calculada; sem voto, lista vazia.
func valorDosVotos(campoID string, votos map[string][]pgtype.UUID) ValorCampo {
	ids := votos[campoID]
	if ids == nil {
		ids = []pgtype.UUID{}
	}
	j, _ := json.Marshal(ids) // ids do banco sempre viram JSON
	return ValorCampo{CampoID: campoID, Valor: j, Calculado: true}
}
