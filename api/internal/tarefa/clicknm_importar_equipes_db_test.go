package tarefa

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// Spec 102, cenário 21: o que é de uma equipe do ClickUp entra com os membros que têm par; senão, o relatório aponta.

const (
	brunoNoClickUp = `{"id":102,"username":"Bruno Lima","email":"bruno@escritorio.test"}`
	carlaNoClickUp = `{"id":103,"username":"Carla Externa","email":"carla@fora.test"}`
	semEquipe      = `"group_assignees":[]`
)

// comEquipesDoClickUp dá uma equipe a cada tarefa e a dois itens de checklist de t1; só a de t1 vem com os membros na tarefa.
func comEquipesDoClickUp(t *testing.T) *importacaoTeste {
	t.Helper()
	it := novaImportacaoTeste(t)
	comEquipe(t, it)
	it.s.Trocar("groups.json", `[]`, `[{"id":"g-civel","team_id":"9001","name":"Cível","members":[`+brunoNoClickUp+`,`+carlaNoClickUp+`]},
		{"id":"g-fora","team_id":"9001","name":"Parceiros","members":[`+carlaNoClickUp+`]},
		{"id":"g-vazia","team_id":"9001","name":"Trabalhista","members":null}]`)
	for _, c := range []struct{ fixture, de, para string }{
		{paginaT1, semEquipe, `"group_assignees":[{"id":"g-dentro","name":"Interna","members":[` + brunoNoClickUp + `]}]`},
		{paginaT1, `"assignee":null,"group_assignee":null`, `"assignee":null,"group_assignee":{"id":"g-civel","name":"Cível"}`},
		{paginaT1, `"profilePicture":null},"group_assignee":null`, `"profilePicture":null},"group_assignee":{"id":"g-fora","name":"Parceiros"}`},
		{"tasks_9101_1.json", semEquipe, `"group_assignees":[{"id":"g-civel","name":"Cível"}]`}, // t2
		{"tasks_9101_1.json", semEquipe, `"group_assignees":["g-vazia"]`},                       // t3: só o id
		{"tasks_9102_0.json", semEquipe, `"group_assignees":[{"id":"g-fora","name":"Parceiros"}]`},
	} {
		it.s.Trocar(c.fixture, c.de, c.para)
	}
	return it
}

// responsaveis são os e-mails dos responsáveis da tarefa do ClickUp no NM, em ordem.
func (it *importacaoTeste) responsaveis(t *testing.T, externo string) string {
	t.Helper()
	return it.texto(t, `SELECT coalesce(string_agg(u.email, ' ' ORDER BY u.email), '') FROM tarefas x
		JOIN tarefas_responsaveis r ON r.tarefa_id = x.id JOIN usuarios u ON u.id = r.usuario_id
		WHERE x.tenant_id = $1 AND x.chave_origem = '`+externo+`'`)
}

func (it *importacaoTeste) responsavelDoItem(t *testing.T, externo string) string {
	t.Helper()
	return it.texto(t, `SELECT coalesce(u.email, '') FROM checklist_itens i JOIN importacoes_mapa m ON m.id_interno = i.id AND m.tenant_id = i.tenant_id
		LEFT JOIN usuarios u ON u.id = i.responsavel_id WHERE i.tenant_id = $1 AND m.id_externo = '`+externo+`'`)
}

// daEquipe são as linhas do relatório que falam de equipe do ClickUp, como "tipo id tarefa motivo", em ordem.
func daEquipe(r *relatorioImportacao) []string {
	var ls []string
	for _, f := range r.Falhas {
		if strings.Contains(f.Motivo, "equipe") {
			ls = append(ls, strings.Join([]string{f.Tipo, f.IDExterno, f.TarefaIDExterno, f.Motivo}, " "))
		}
	}
	slices.Sort(ls)
	return ls
}

func TestResponsavelQueEEquipeDoClickUp(t *testing.T) {
	it := comEquipesDoClickUp(t)
	const semPar, semMembros = ": ninguém dela está na equipe do NM", ": ele não devolveu os membros dela"
	quero := []string{"item_checklist ck1-i2 t1 entrou sem a equipe Parceiros do ClickUp" + semPar,
		"tarefa t3 t3 entrou sem a equipe Trabalhista do ClickUp" + semMembros, "tarefa t4 t4 entrou sem a equipe Parceiros do ClickUp" + semPar}
	for rodada := range 3 {
		if rodada > 0 {
			it.retomar(t)
		}
		l, r := it.rodarAteOFim(t)
		if ls := daEquipe(&r); !slices.Equal(ls, quero) || !l.SincronizadaAte.Valid {
			t.Fatalf("rodada %d, marco %v: relatório =\n%s\nquer\n%s", rodada, l.SincronizadaAte.Valid, strings.Join(ls, "\n"), strings.Join(quero, "\n"))
		}
		for externo, email := range map[string]string{"t1": "ana@escritorio.test bruno@escritorio.test", "t2": "bruno@escritorio.test", "t3": "", "t4": ""} {
			if e := it.responsaveis(t, externo); e != email {
				t.Errorf("rodada %d: responsáveis de %s = %q, quer %q", rodada, externo, e, email)
			}
		}
		// o item com equipe sem par fica com a pessoa dele
		if a, b := it.responsavelDoItem(t, "ck1-i1"), it.responsavelDoItem(t, "ck1-i2"); a != "bruno@escritorio.test" || b != "bruno@escritorio.test" {
			t.Errorf("rodada %d: itens com %q e %q, quer o Bruno nos dois", rodada, a, b)
		}
	}
	if n := it.t.pedidos("/api/v2/group"); n != 6 {
		t.Errorf("pedidos de equipe = %d, quer 1 por execução do job (a prévia e a gravação de cada rodada)", n)
	}
}

// Quem entra na equipe do NM depois vira responsável também do que é da equipe do ClickUp, na tarefa e no item.
func TestMembroDaEquipeQueEntrouDepois(t *testing.T) {
	it := comEquipesDoClickUp(t)
	it.s.Trocar(paginaT1, `"username":"Bruno Lima","email":"bruno@escritorio.test","color":"#00ff00","initials":"BL","profilePicture":null},"group_assignee"`,
		`"username":"Fora","email":"fora@fora.test","color":"#00ff00","initials":"BL","profilePicture":null},"group_assignee"`)
	it.rodarAteOFim(t)
	it.carlaNaEquipe(t)
	r := it.completa(t)
	if e, i := it.responsaveis(t, "t4"), it.responsavelDoItem(t, "ck1-i2"); e != "carla@fora.test" || i != "carla@fora.test" {
		t.Errorf("t4 com %q e o item com %q, quer a Carla nos dois", e, i)
	}
	if ls := daEquipe(&r); !slices.Equal(ls, []string{
		"item_checklist ck1-i1 t1 entrou com um responsável só: o item de checklist não aceita os outros da equipe Cível do ClickUp",
		"tarefa t3 t3 entrou sem a equipe Trabalhista do ClickUp: ele não devolveu os membros dela"}) {
		t.Errorf("relatório = %q, quer o item que agora tem dois da equipe e a equipe sem membros", ls)
	}
	if cs := it.conflitos(t); len(cs) != 0 {
		t.Errorf("conflitos = %+v", cs)
	}
}

// O ClickUp recusando as equipes (plano ou permissão), a tarefa entra e o relatório aponta; fora do ar, o job tenta de novo.
func TestEquipesRecusadas(t *testing.T) {
	it := comEquipesDoClickUp(t)
	it.t.falharEm, it.t.statusEm = "/group", http.StatusForbidden
	_, r := it.rodarAteOFim(t)
	if ls := daEquipe(&r); len(ls) != 5 || !slices.Contains(ls, "tarefa t2 t2 entrou sem a equipe Cível do ClickUp: ele não devolveu os membros dela") {
		t.Errorf("relatório = %q, quer as 5 sem membros (a de t1 veio com os dela)", ls)
	}
	it = comEquipesDoClickUp(t)
	it.t.falharEm, it.t.statusEm = "/group", http.StatusServiceUnavailable
	if err := it.rodar(t, 1); err == nil {
		t.Error("503 nas equipes devia devolver erro para o River tentar de novo")
	}
}

// O nome da equipe também passa pela máscara antes do relatório.
func TestNomeDaEquipeSemSenha(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar("groups.json", `[]`, `[{"id":"g1","name":"Suporte senha: `+senhaFicticia+`","members":[]}]`)
	it.s.Trocar("tasks_9102_0.json", semEquipe, `"group_assignees":["g1"]`)
	it.s.Trocar(paginaT1, semEquipe, `"group_assignees":[{"id":"g2","name":"Portal senha: `+senhaFicticia+`"}]`)
	_, r := it.rodarAteOFim(t)
	if ls := daEquipe(&r); len(ls) != 2 || strings.Contains(strings.Join(ls, " "), senhaFicticia) {
		t.Errorf("relatório = %q, quer as duas equipes sem a senha", ls)
	}
	it.semNome(t, senhaFicticia)
}
