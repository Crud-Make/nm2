package clickup

import (
	"context"
	"net/url"
	"slices"
)

// PastaDeMetas é uma pasta de goals do ClickUp; a lista de goals traz as pastas com as metas dentro.
type PastaDeMetas struct {
	ID    ID     `json:"id"`
	Nome  string `json:"name"`
	Metas []Meta `json:"goals"`
	// TinhaCredencial: como em Tarefa, no nome da pasta.
	TinhaCredencial bool `json:"-"`
}

// AcaoDoAlvo é o last_action de um key result: o valor atual também vem nele.
type AcaoDoAlvo struct {
	Atual      *Numero `json:"steps_current"`
	AtualFloat *Numero `json:"steps_current_float"`
}

// AlvoDeMeta é um key result (target). Tipo é number, currency, boolean, percentage, automatic (tarefas) ou list;
// as listas ligadas vêm em subcategory_ids (o pedido de criação as chama list_ids).
type AlvoDeMeta struct {
	ID         ID         `json:"id"`
	Nome       string     `json:"name"`
	Tipo       string     `json:"type"`
	Unidade    string     `json:"unit"`
	Inicio     Numero     `json:"steps_start"`
	Fim        Numero     `json:"steps_end"`
	Atual      *Numero    `json:"steps_current"`
	Concluido  bool       `json:"completed"`
	Tarefas    []ID       `json:"task_ids"`
	Listas     []ID       `json:"subcategory_ids"`
	ListasIDs  []ID       `json:"list_ids"`
	UltimaAcao AcaoDoAlvo `json:"last_action"`
}

// ValorAtual é o steps_current do alvo, ou o do last_action quando a raiz não o traz.
func (a AlvoDeMeta) ValorAtual() float64 {
	for _, n := range []*Numero{a.Atual, a.UltimaAcao.AtualFloat, a.UltimaAcao.Atual} {
		if n != nil {
			return float64(*n)
		}
	}
	return float64(a.Inicio)
}

// ListasLigadas junta subcategory_ids e list_ids sem repetir.
func (a AlvoDeMeta) ListasLigadas() []string {
	var ids []string
	for _, id := range append(append([]ID{}, a.Listas...), a.ListasIDs...) {
		if s := string(id); s != "" && !slices.Contains(ids, s) {
			ids = append(ids, s)
		}
	}
	return ids
}

// Meta é um goal do ClickUp. Prazo em ms (nulo = sem prazo); Alvos só vem preenchido em Meta (um goal por pedido).
type Meta struct {
	ID        ID           `json:"id"`
	Nome      string       `json:"name"`
	Descricao string       `json:"description"`
	Cor       string       `json:"color"`
	Prazo     *Numero      `json:"due_date"`
	Privada   bool         `json:"private"`
	Arquivada bool         `json:"archived"`
	PastaID   ID           `json:"folder_id"`
	Donos     []Usuario    `json:"owners"`
	Alvos     []AlvoDeMeta `json:"key_results"`
	// TinhaCredencial: como em Tarefa, na meta ou num alvo.
	TinhaCredencial bool `json:"-"`
}

// Metas lê os goals do workspace, concluídos inclusive: soltos e as pastas com os seus
// (GET /team/{team_id}/goal, developer.clickup.com/reference/getgoals).
func (c *Cliente) Metas(ctx context.Context, workspaceID string) (soltas []Meta, pastas []PastaDeMetas, err error) {
	var r struct {
		Goals   []Meta         `json:"goals"`
		Folders []PastaDeMetas `json:"folders"`
	}
	consulta := url.Values{"include_completed": {"true"}}
	if err := c.obter(ctx, "/team/"+url.PathEscape(workspaceID)+"/goal", consulta, &r); err != nil {
		return nil, nil, err
	}
	return r.Goals, r.Folders, nil
}

// Meta lê um goal com os key results e os donos (GET /goal/{goal_id}, developer.clickup.com/reference/getgoal).
func (c *Cliente) Meta(ctx context.Context, metaID string) (Meta, error) {
	var r struct {
		Goal Meta `json:"goal"`
	}
	if err := c.obter(ctx, "/goal/"+url.PathEscape(metaID), nil, &r); err != nil {
		return Meta{}, err
	}
	return r.Goal, nil
}
