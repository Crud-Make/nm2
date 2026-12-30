package clickup_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

type transporteQueAnota struct {
	base   http.RoundTripper
	pedido string
}

func (a *transporteQueAnota) RoundTrip(r *http.Request) (*http.Response, error) {
	a.pedido = r.Method + " " + r.URL.RequestURI()
	return a.base.RoundTrip(r)
}

// A equipe vem como objeto, com ou sem os membros, ou só com o id; null é não ter equipe.
func TestEquipeDaTarefa(t *testing.T) {
	var lida clickup.Tarefa
	if err := json.Unmarshal([]byte(`{"group_assignees":[{"id":"g1","name":"Cível","members":[{"id":102,"email":"bruno@escritorio.test"}]},
		{"id":"g2","name":"Trabalhista","members":null},"g3"],"checklists":[{"id":"ck","items":[{"id":"i1","group_assignee":{"id":"g1","name":"Cível"}},
		{"id":"i2","group_assignee":null},{"id":"i3"}]}]}`), &lida); err != nil {
		t.Fatal(err)
	}
	if es := lida.Equipes; len(es) != 3 || es[0].Nome != "Cível" || len(es[0].Membros) != 1 || es[0].Membros[0].ID != "102" ||
		es[1].ID != "g2" || len(es[1].Membros) != 0 || es[2].ID != "g3" {
		t.Errorf("equipes = %+v", es)
	}
	if is := lida.Checklists[0].Itens; is[0].Equipe == nil || is[0].Equipe.ID != "g1" || is[1].Equipe != nil || is[2].Equipe != nil {
		t.Errorf("itens = %+v", is)
	}
	if err := json.Unmarshal([]byte(`{"group_assignees":null}`), &lida); err != nil || len(lida.Equipes) != 0 {
		t.Errorf("null = %+v, %v; quer nenhuma equipe", lida.Equipes, err)
	}
}

func TestEquipesDoWorkspace(t *testing.T) {
	s := clickupteste.Novo(t)
	s.Trocar("groups.json", `[]`, `[{"id":"g1","team_id":"9001","name":"Portal senha: abacate-123","members":[{"id":102,"username":"Bruno Lima","email":"bruno@escritorio.test"}]}]`)
	anota := &transporteQueAnota{base: s.Client().Transport}
	m, err := clickup.NovoMascarado(s.Cliente(clickupteste.Token, clickup.ComHTTP(&http.Client{Transport: anota})), conhecimento.MascararCredenciais)
	if err != nil {
		t.Fatal(err)
	}
	es, err := m.Equipes(t.Context(), clickupteste.WorkspaceID)
	if err != nil || len(es) != 1 || es[0].Membros[0].Email != "bruno@escritorio.test" || anota.pedido != "GET /api/v2/group?team_id=9001" {
		t.Fatalf("%s = %+v, %v", anota.pedido, es, err)
	}
	if strings.Contains(es[0].Nome, "abacate-123") {
		t.Errorf("nome = %q, quer sem a senha", es[0].Nome)
	}
}
