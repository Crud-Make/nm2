package clickup_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup/clickupteste"
)

func TestTimeEntriesPorJanelaEAssignee(t *testing.T) {
	srv := clickupteste.Novo(t)
	c := srv.Cliente(clickupteste.Token)
	de, ate := time.UnixMilli(1729800000000), time.UnixMilli(1729800000000).Add(clickup.JanelaTempo)
	todos := deve(c.TimeEntries(t.Context(), clickupteste.WorkspaceID, []string{"101", "102", "103"}, de, ate))(t)
	// te1, te3 (Bruno), te4 (rodando), te5 e te6; te2 é de dezembro e te7 de antes da janela
	igual(t, "lançamentos na janela", len(todos), 5)
	te1 := todos[0]
	igual(t, "tarefa", te1.Tarefa.ID, "t1")
	igual(t, "e-mail", te1.Usuario.Email, "ana@escritorio.test")
	igual(t, "duração", te1.Duracao, 3600000)
	igual(t, "fim", te1.Fim.Hora(), time.UnixMilli(1730003600000).UTC())
	igual(t, "faturável", te1.Faturavel, true)
	igual(t, "tag", te1.Tags[0].Nome, "audiencia")
	igual(t, "rodando", todos[2].Rodando(), true)
	igual(t, "assignee", srv.Assignees()[0], "101,102,103")
	soDono := deve(c.TimeEntries(t.Context(), clickupteste.WorkspaceID, nil, de, ate))(t)
	igual(t, "sem assignee, só do dono do token", len(soDono), 4)
}

func TestLancamentoSemTarefaETagEmTexto(t *testing.T) {
	var l clickup.LancamentoTempo
	if err := json.Unmarshal([]byte(`{"id":"x","task":null,"tags":["a",{"name":"b"}],"start":1,"duration":"60000"}`), &l); err != nil {
		t.Fatal(err)
	}
	igual(t, "sem tarefa", l.Tarefa.ID, "")
	igual(t, "tag em texto", l.Tags[0].Nome, "a")
	igual(t, "tag em objeto", l.Tags[1].Nome, "b")
	if err := json.Unmarshal([]byte(`{"task":"0"}`), &l); err != nil || l.Tarefa.ID != "" {
		t.Fatalf("task em texto = %+v, %v; quer sem tarefa", l.Tarefa, err)
	}
}
