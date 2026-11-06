package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const tituloNaoEVotacao = "O campo não é de votação"

// VotarCampo dá (votar) ou tira o voto da pessoa no campo de votação; repetir não muda nada. Devolve quem votou.
func VotarCampo(ctx context.Context, b Banco, quem sessao.Identidade, tarefa, campo pgtype.UUID, votar bool) (ValorCampo, error) {
	c, err := campoDaTarefa(ctx, b, quem, tarefa, campo)
	if err != nil {
		return ValorCampo{}, err
	}
	if c.Tipo != tipoCampoVotacao {
		return ValorCampo{}, regraCampo(c.ID, tituloNaoEVotacao)
	}
	q := db.New(b)
	p := db.VotarParams{TenantID: quem.TenantID, CampoID: campo, TarefaID: tarefa, UsuarioID: quem.UsuarioID}
	if votar {
		_, err = q.Votar(ctx, p)
	} else {
		_, err = q.Desvotar(ctx, db.DesvotarParams(p))
	}
	if err != nil {
		return ValorCampo{}, fmt.Errorf("votar no campo: %w", err)
	}
	votos, err := votosDaTarefa(ctx, q, quem.TenantID, tarefa)
	if err != nil {
		return ValorCampo{}, err
	}
	return valorDosVotos(c.ID, votos), nil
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
