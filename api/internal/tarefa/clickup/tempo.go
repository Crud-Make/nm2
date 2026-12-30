package clickup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// JanelaTempo é o maior intervalo que o importador pede de uma vez em TimeEntries (spec 055-G, "Importação").
const JanelaTempo = 30 * 24 * time.Hour

// TagTempo é uma tag de lançamento; a API a devolve como objeto ({name, tag_fg, tag_bg}) ou como texto.
type TagTempo struct {
	Nome string
}

// UnmarshalJSON aceita o objeto com name ou o texto.
func (t *TagTempo) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		t.Nome = s
		return nil
	}
	var o struct {
		Nome string `json:"name"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		return fmt.Errorf("clickup: tag de lançamento: %w", err)
	}
	t.Nome = o.Nome
	return nil
}

// RefTarefa é a tarefa do lançamento; lançamento sem tarefa deixa o ID vazio (a API manda objeto, nulo ou texto).
type RefTarefa struct {
	ID   string
	Nome string
}

// UnmarshalJSON lê o id e o nome do objeto task; qualquer outro formato fica sem tarefa.
func (r *RefTarefa) UnmarshalJSON(b []byte) error {
	if !bytes.HasPrefix(bytes.TrimSpace(b), []byte("{")) {
		return nil
	}
	var o struct {
		ID   ID     `json:"id"`
		Nome string `json:"name"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		return fmt.Errorf("clickup: tarefa do lançamento: %w", err)
	}
	r.ID, r.Nome = string(o.ID), o.Nome
	return nil
}

// LancamentoTempo é uma time entry; Duracao em ms, negativa quando o cronômetro ainda está rodando.
type LancamentoTempo struct {
	ID        ID         `json:"id"`
	Tarefa    RefTarefa  `json:"task"`
	Usuario   Usuario    `json:"user"`
	Faturavel bool       `json:"billable"`
	Inicio    Numero     `json:"start"`
	Fim       Numero     `json:"end"`
	Duracao   Numero     `json:"duration"`
	Descricao string     `json:"description"`
	Tags      []TagTempo `json:"tags"`
	// TinhaCredencial: como em Tarefa, na descrição.
	TinhaCredencial bool `json:"-"`
}

// Rodando diz se o cronômetro do lançamento ainda não parou.
func (l LancamentoTempo) Rodando() bool {
	return l.Duracao < 0
}

// TimeEntries lê os lançamentos de tempo do workspace com início entre de e ate (ms, os dois inclusive), das pessoas
// de assignees: sem elas, o ClickUp só devolve as do dono do token. A rota não pagina; quem chama limita o intervalo a
// JanelaTempo (GET /team/{team_Id}/time_entries, developer.clickup.com/reference/gettimeentrieswithinadaterange).
func (c *Cliente) TimeEntries(ctx context.Context, workspaceID string, assignees []string, de, ate time.Time) ([]LancamentoTempo, error) {
	consulta := url.Values{
		"start_date": {strconv.FormatInt(de.UnixMilli(), 10)},
		"end_date":   {strconv.FormatInt(ate.UnixMilli(), 10)},
	}
	if len(assignees) > 0 {
		consulta.Set("assignee", strings.Join(assignees, ","))
	}
	var r struct {
		Data []LancamentoTempo `json:"data"`
	}
	if err := c.obter(ctx, "/team/"+url.PathEscape(workspaceID)+"/time_entries", consulta, &r); err != nil {
		return nil, err
	}
	return r.Data, nil
}
