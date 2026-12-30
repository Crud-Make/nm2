package clickup

import (
	"context"
	"encoding/json"
	"net/url"
)

// Equipe é um grupo de pessoas do ClickUp (group_assignees). Membros vazio = a tarefa não os trouxe; Equipes os lê.
type Equipe struct {
	ID      ID        `json:"id"`
	Nome    string    `json:"name"`
	Membros []Usuario `json:"members"`
}

// UnmarshalJSON aceita o objeto ou só o id: a documentação diz "object" em Get Task e "string" em Get Tasks.
func (q *Equipe) UnmarshalJSON(b []byte) error {
	type equipe Equipe
	if json.Unmarshal(b, &q.ID) == nil {
		return nil
	}
	return json.Unmarshal(b, (*equipe)(q))
}

// Equipes lista os grupos de pessoas do workspace, com os membros (developer.clickup.com/reference/getteams1).
func (m *Mascarado) Equipes(ctx context.Context, workspaceID string) ([]Equipe, error) {
	var r struct {
		Groups []Equipe `json:"groups"`
	}
	err := m.cru.obter(ctx, "/group", url.Values{"team_id": {workspaceID}}, &r)
	return cada(r.Groups, m.limparEquipe), err
}

func (m *Mascarado) limparEquipe(q *Equipe) { m.limpar(&q.Nome) }
