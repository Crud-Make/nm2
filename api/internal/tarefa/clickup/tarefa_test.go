package clickup_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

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

func TestEquipesPedeAsDoWorkspace(t *testing.T) {
	s := clickupteste.Novo(t)
	s.Trocar("groups.json", `[]`, `[{"id":"g1","team_id":"9001","name":"Cível","members":[{"id":102,"username":"Bruno Lima","email":"bruno@escritorio.test"}]}]`)
	anota := &transporteQueAnota{base: s.Client().Transport}
	es, err := s.Cliente(clickupteste.Token, clickup.ComHTTP(&http.Client{Transport: anota})).Equipes(t.Context(), clickupteste.WorkspaceID)
	if err != nil || len(es) != 1 || es[0].Membros[0].Email != "bruno@escritorio.test" || anota.pedido != "GET /api/v2/group?team_id=9001" {
		t.Fatalf("%s = %+v, %v", anota.pedido, es, err)
	}
}

// itensComPai são os itens como "id<pai", na ordem lida.
func itensComPai(c clickup.Checklist) string {
	var ls []string
	for _, i := range c.Itens {
		ls = append(ls, i.ID+"<"+i.Pai)
	}
	return strings.Join(ls, " ")
}

// O item de dentro vem em children (inteiro ou só o id) ou solto, com parent: dos dois jeitos entra uma vez, logo depois do de cima.
func TestItemDeChecklistDentroDeOutro(t *testing.T) {
	for nome, c := range map[string]struct{ itens, quero string }{
		"soltos": {`{"id":"c","orderindex":0,"parent":"a"},{"id":"b","orderindex":1},{"id":"a","orderindex":0,"parent":null,"children":[]}`, "a< c<a b<"},
		"aninhado em dois níveis": {`{"id":"b","orderindex":1},{"id":"a","orderindex":0,"children":[{"id":"a2","orderindex":1},
			{"id":"a1","orderindex":0,"parent":"a","children":[{"id":"a1x","orderindex":5}]}]}`, "a< a1<a a1x<a1 a2<a b<"},
		"solto e aninhado":            {`{"id":"a","children":[{"id":"a1","parent":"a"}]},{"id":"a1","orderindex":1,"parent":"a"}`, "a< a1<a"},
		"solto antes do de cima":      {`{"id":"a1","parent":"a"},{"id":"a","children":[{"id":"a1","parent":"a"}]}`, "a< a1<a"},
		"children com o id, solto":    {`{"id":"a","children":["a1"]},{"id":"a1","orderindex":1,"parent":null}`, "a< a1<a"},
		"children nulo":               {`{"id":"a","children":null}`, "a<"},
		"o de cima fora da lista":     {`{"id":"a1","parent":"sumiu"},{"id":"b"}`, "a1<sumiu b<"},
		"um dentro do outro, em laço": {`{"id":"a","parent":"b"},{"id":"b","parent":"a"},{"id":"c"}`, "c< a<b b<a"},
	} {
		var lido clickup.Checklist
		if err := json.Unmarshal([]byte(`{"id":"ck","name":"Documentos","orderindex":2,"items":[`+c.itens+`]}`), &lido); err != nil {
			t.Errorf("%s: %v", nome, err)
			continue
		}
		if ls := itensComPai(lido); ls != c.quero || lido.Nome != "Documentos" || lido.Ordem != 2 {
			t.Errorf("%s = %q em %+v, quer %q", nome, ls, lido, c.quero)
		}
	}
	var sem clickup.Checklist
	if err := json.Unmarshal([]byte(`{"id":"ck","items":null}`), &sem); err != nil || len(sem.Itens) != 0 {
		t.Errorf("sem itens = %+v, %v", sem, err)
	}
}

// A senha no item de dentro sai pelo que diz o item de cima.
func TestSenhaNoItemDeDentroDaChecklist(t *testing.T) {
	s := clickupteste.Novo(t)
	s.Trocar("tasks_9101_0.json", `"name":"Procuração","orderindex":0`,
		`"name":"Senha do portal","orderindex":0,"children":[{"id":"ck1-i1a","name":"abacate-123","orderindex":0}],"resolvido":0`)
	s.Trocar("tasks_9101_0.json", `"date_created":"1730000000000","children":[]}`, `"date_created":"1730000000000"}`)
	ts, _, err := mascarado(t, s).Tarefas(t.Context(), clickupteste.ListaID, 0, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if is := ts[0].Checklists[0].Itens; len(is) != 3 || is[1].ID != "ck1-i1a" || strings.Contains(emJSON(t, is), "abacate-123") || !ts[0].TinhaCredencial {
		t.Errorf("itens = %+v, quer o de dentro sem a senha", is)
	}
}
