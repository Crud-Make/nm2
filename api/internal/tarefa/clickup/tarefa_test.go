package clickup_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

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
	ts, _, err := mascarado(t, s).Tarefas(t.Context(), clickupteste.ListaID, 0, time.Time{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if is := ts[0].Checklists[0].Itens; len(is) != 3 || is[1].ID != "ck1-i1a" || strings.Contains(emJSON(t, is), "abacate-123") || !ts[0].TinhaCredencial {
		t.Errorf("itens = %+v, quer o de dentro sem a senha", is)
	}
}
