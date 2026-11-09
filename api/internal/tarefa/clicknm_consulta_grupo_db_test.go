package tarefa

import (
	"fmt"
	"slices"
	"testing"
)

// Spec 055-D, consulta: agrupar por cada tipo, ordenar, paginar por grupo e as subtarefas nos três modos.

// resumo é chave → nomes do grupo, na ordem da resposta, e as chaves na ordem.
func resumo(r ResultadoConsulta) (map[string][]string, []string) {
	m, chaves := map[string][]string{}, []string{}
	for _, g := range r.Grupos {
		chaves = append(chaves, g.Chave)
		m[g.Chave] = []string{}
		for _, t := range g.Tarefas {
			m[g.Chave] = append(m[g.Chave], t.Descricao)
		}
	}
	return m, chaves
}

func (s *cenarioConsulta) grupos(t *testing.T, dono DonoVisualizacao, cfg string) (map[string][]string, []string, ResultadoConsulta) {
	t.Helper()
	r, err := s.consultar(t, s.c.quem(), dono, cfg, nil, 1)
	if err != nil {
		t.Fatalf("%s: %v", cfg, err)
	}
	m, c := resumo(r)
	return m, c, r
}

func agruparPor(tipo, campoID string) string {
	if campoID != "" {
		return fmt.Sprintf(`{"agruparPor":{"tipo":%q,"campoId":%q}}`, tipo, campoID)
	}
	return fmt.Sprintf(`{"agruparPor":{"tipo":%q}}`, tipo)
}

func TestConsultaAgrupar(t *testing.T) {
	s := novoCenarioConsulta(t)
	lista := DonoVisualizacao{Tipo: noLista, ID: s.c.lista.String()}
	m, chaves, r := s.grupos(t, lista, agruparPor("status", ""))
	if !slices.Equal(chaves, []string{s.aberto.String(), s.ativo.String()}) || !slices.Equal(m[s.aberto.String()], []string{"Alfa"}) {
		t.Errorf("status: %v %v, quero os status abertos em vigor com Alfa no primeiro", chaves, m)
	}
	if r.Grupos[0].Rotulo == "" || r.Grupos[0].Cor == "" || r.Total != 2 {
		t.Errorf("status sem rótulo, cor ou total: %+v", r.Grupos[0])
	}
	if _, chaves, _ = s.grupos(t, lista, `{"agruparPor":{"tipo":"status"},"incluirFechadas":true}`); len(chaves) != 3 {
		t.Errorf("status com fechadas: %v, quero os 3", chaves)
	}
	casos := []struct {
		cfg    string
		chaves []string
		grupo  string
		nomes  []string
	}{
		{agruparPor("prioridade", ""), []string{"urgente", "alta", "media", "baixa"}, "media", []string{"Delta", "Privada"}},
		{agruparPor("prazo", ""), ordemPrazos, "sem_prazo", []string{"Privada"}},
		{agruparPor("responsavel", ""), []string{s.outra.UsuarioID.String(), s.c.usuario.String(), chaveVazio}, chaveVazio, []string{"Delta", "Privada"}},
		{agruparPor("tag", ""), []string{s.tag2.String(), s.tag1.String(), chaveVazio}, s.tag1.String(), []string{"Alfa"}},
		{agruparPor("nenhum", ""), []string{chaveTodas}, chaveTodas, []string{"Alfa", "Bravo", "Delta", "Privada"}},
		{`{}`, []string{chaveTodas}, chaveTodas, []string{"Alfa", "Bravo", "Delta", "Privada"}},
		{agruparPor("campo", s.campos[tipoCampoListaSuspensa].String()), []string{s.op1, s.op2, chaveVazio}, s.op2, []string{"Bravo"}},
		{agruparPor("campo", s.campos[tipoCampoEtiquetas].String()), []string{s.op1, s.op2, chaveVazio}, s.op2, []string{"Alfa", "Bravo"}},
		{agruparPor("campo", s.campos[tipoCampoPessoas].String()), []string{s.outra.UsuarioID.String(), chaveVazio}, chaveVazio, []string{"Bravo", "Delta", "Privada"}},
		{agruparPor("campo", s.campos[tipoCampoCaixa].String()), []string{"true", "false"}, "false", []string{"Bravo", "Delta", "Privada"}},
	}
	for _, k := range casos {
		m, chaves, _ := s.grupos(t, escritorioDono, k.cfg)
		got := slices.Clone(m[k.grupo])
		slices.Sort(got)
		if !slices.Equal(chaves, k.chaves) || !slices.Equal(got, k.nomes) {
			t.Errorf("%s: chaves %v, %s = %v; quero %v e %v", k.cfg, chaves, k.grupo, got, k.chaves, k.nomes)
		}
	}
}

func TestConsultaRotulosDoCampo(t *testing.T) {
	s := novoCenarioConsulta(t)
	_, _, r := s.grupos(t, escritorioDono, agruparPor("campo", s.campos[tipoCampoListaSuspensa].String()))
	if r.Grupos[0].Rotulo != "Um" || r.Grupos[0].Cor != "#ff0000" {
		t.Errorf("grupo da opção: %+v, quero o nome e a cor da opção", r.Grupos[0])
	}
	_, _, r = s.grupos(t, escritorioDono, agruparPor("campo", s.campos[tipoCampoPessoas].String()))
	if r.Grupos[0].Rotulo != "Caio" {
		t.Errorf("grupo de pessoa: %+v, quero o nome", r.Grupos[0])
	}
}

func TestConsultaOrdenar(t *testing.T) {
	s := novoCenarioConsulta(t)
	ordem := func(cfg string) []string {
		m, _, _ := s.grupos(t, escritorioDono, cfg)
		return m[chaveTodas]
	}
	numero := s.campos[tipoCampoNumero].String()
	casos := []struct {
		cfg  string
		quer []string
	}{
		{`{"ordenarPor":[{"campo":"nome","direcao":"desc"}]}`, []string{"Privada", "Delta", "Bravo", "Alfa"}},
		{`{"ordenarPor":[{"campo":"prioridade","direcao":"asc"},{"campo":"nome","direcao":"asc"}]}`, []string{"Bravo", "Alfa", "Delta", "Privada"}},
		{`{"ordenarPor":[{"campo":"prazo","direcao":"asc"}]}`, []string{"Alfa", "Bravo", "Delta", "Privada"}},
		{`{"ordenarPor":[{"campo":"prazo","direcao":"desc"}]}`, []string{"Delta", "Bravo", "Alfa", "Privada"}},
		{`{"ordenarPor":[{"campo":"campo","campoId":"` + numero + `","direcao":"desc"}]}`, []string{"Delta", "Alfa", "Bravo", "Privada"}},
		{`{"ordenarPor":[{"campo":"campo","campoId":"` + s.campos[tipoCampoTexto].String() + `","direcao":"asc"}]}`, []string{"Alfa", "Bravo"}},
	}
	for _, k := range casos {
		if got := ordem(k.cfg); !slices.Equal(got[:len(k.quer)], k.quer) {
			t.Errorf("%s: %v, quero %v", k.cfg, got, k.quer)
		}
	}
}

func TestConsultaPaginaPorGrupo(t *testing.T) {
	s := novoCenarioConsulta(t)
	lista := novaLista(t, s.pool, s.c, s.pasta, "c")
	for i := range 205 {
		s.semear(t, s.c.tenant, semente{nome: fmt.Sprintf("T%03d", i), lista: lista, status: s.aberto, ordem: fmt.Sprintf("a%03d", i)})
	}
	dono := DonoVisualizacao{Tipo: noLista, ID: lista.String()}
	r, err := s.consultar(t, s.c.quem(), dono, `{}`, nil, 1)
	if err != nil || r.Total != 205 || len(r.Grupos) != 1 || r.Grupos[0].Total != 205 || len(r.Grupos[0].Tarefas) != porGrupoConsulta {
		t.Fatalf("sem grupo: %v total %d, quero 1 grupo com 50 de 205", err, r.Total)
	}
	todas := chaveTodas
	for pagina, quer := range map[int][2]string{1: {"T000", "T199"}, 2: {"T200", "T204"}} {
		r, err := s.consultar(t, s.c.quem(), dono, `{}`, &todas, pagina)
		ts := r.Grupos[0].Tarefas
		if err != nil || len(r.Grupos) != 1 || ts[0].Descricao != quer[0] || ts[len(ts)-1].Descricao != quer[1] {
			t.Errorf("página %d: %v, quero de %s a %s", pagina, err, quer[0], quer[1])
		}
	}
	r, err = s.consultar(t, s.c.quem(), dono, `{}`, &todas, 3)
	if err != nil || len(r.Grupos) != 1 || len(r.Grupos[0].Tarefas) != 0 {
		t.Errorf("página 3: %v %+v, quero o grupo vazio", err, r.Grupos)
	}
}

func TestConsultaSubtarefas(t *testing.T) {
	s := novoCenarioConsulta(t)
	lista := DonoVisualizacao{Tipo: noLista, ID: s.c.lista.String()}
	m, _, r := s.grupos(t, lista, `{"subtarefas":"recolhidas"}`)
	if !slices.Equal(m[chaveTodas], []string{"Alfa", "Bravo"}) || r.Grupos[0].Tarefas[0].Subtarefas.Total != 1 {
		t.Errorf("recolhidas: %v, quero só as pais com a contagem", m)
	}
	m, _, r = s.grupos(t, lista, `{"subtarefas":"expandidas"}`)
	ts := r.Grupos[0].Tarefas
	if !slices.Equal(m[chaveTodas], []string{"Alfa", "Sub", "Bravo"}) || ts[1].TarefaPaiID != ts[0].ID || r.Total != 2 {
		t.Errorf("expandidas: %v, quero a Sub logo depois da Alfa e fora do total", m)
	}
	m, _, _ = s.grupos(t, lista, `{"subtarefas":"como_linhas","ordenarPor":[{"campo":"nome","direcao":"asc"}]}`)
	if !slices.Equal(m[chaveTodas], []string{"Alfa", "Bravo", "Sub"}) {
		t.Errorf("como linhas: %v, quero a Sub solta", m)
	}
	f := `"filtros":{"ligacao":"e","condicoes":[{"campo":"responsavel","operador":"e","valores":["` + s.outra.UsuarioID.String() + `"]}]}`
	if m, _, _ = s.grupos(t, lista, `{`+f+`}`); !slices.Equal(m[chaveTodas], []string{"Bravo"}) {
		t.Errorf("filtro sem incluirSubtarefas: %v, quero só Bravo", m)
	}
	if m, _, _ = s.grupos(t, lista, `{"incluirSubtarefas":true,`+f+`}`); !slices.Equal(m[chaveTodas], []string{"Alfa", "Bravo"}) {
		t.Errorf("filtro com incluirSubtarefas: %v, quero Alfa (pela Sub) e Bravo", m)
	}
}
