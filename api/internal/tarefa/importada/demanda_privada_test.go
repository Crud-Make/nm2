package importada

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// comEscondidas pendura na demanda, em cada lugar em que uma tarefa aparece (de cima, subtarefa, dependência, relação, campo e
// histórico), uma que todos veem, uma do espaço privado Sócios e uma da Rosa, cliente travada. Os títulos das duas últimas levam
// "sigilo" e "travado". Debaixo da privada há uma subtarefa do espaço aberto.
func (d demanda) comEscondidas(t *testing.T) {
	t.Helper()
	rosa := d.novo(t, `INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'Rosa Lima', false) RETURNING id`)
	privada := tarefaDoNM(t, d.pool, d.tenant, d.ana, "Sócios", "Acordo em sigilo")
	d.gravar(t, `UPDATE espacos SET privado = true WHERE tenant_id = $1 AND nome = 'Sócios'`)
	d.gravar(t, `UPDATE tarefas_comentarios SET texto = 'Comentário em sigilo' WHERE tenant_id = $1 AND tarefa_id = $2`, privada)
	naLista := func(titulo string) pgtype.UUID { // outra tarefa do espaço privado, solta
		return d.novo(t, `INSERT INTO tarefas (tenant_id, descricao, origem, lista_id, status_id)
			SELECT tenant_id, $3, 'pessoa', lista_id, status_id FROM tarefas WHERE tenant_id = $1 AND id = $2 RETURNING id`, privada, titulo)
	}
	solta := func(titulo string, cliente any) pgtype.UUID {
		return d.novo(t, `INSERT INTO tarefas (tenant_id, descricao, origem, cliente_id) VALUES ($1, $2, 'pessoa', $3) RETURNING id`, titulo, cliente)
	}
	d.gravar(t, `UPDATE tarefas SET tarefa_pai_id = $3 WHERE tenant_id = $1 AND id = $2`, d.tarefa, naLista("De cima em sigilo"))
	d.comentar(t, d.filha(t, d.tarefa, "a", "Perícia"), 10, "Perícia marcada.")
	d.gravar(t, `UPDATE tarefas SET tarefa_pai_id = $3, ordem = 'b', status = 'concluida', concluida_em = now() WHERE tenant_id = $1 AND id = $2`, privada, d.tarefa)
	minuta := d.novo(t, `INSERT INTO tarefas (tenant_id, descricao, origem, tarefa_pai_id) VALUES ($1, 'Minuta, embaixo da em sigilo', 'pessoa', $2) RETURNING id`, privada)
	d.comentar(t, minuta, 11, "Comentário embaixo da em sigilo")
	travada := d.filha(t, d.tarefa, "c", "Defesa do travado")
	d.gravar(t, `UPDATE tarefas SET cliente_id = $3, status = 'concluida', concluida_em = now() WHERE tenant_id = $1 AND id = $2`, travada, rosa)
	d.comentar(t, travada, 12, "Comentário do travado")
	d.gravar(t, `INSERT INTO tarefas_dependencias (tenant_id, tarefa_id, espera_por_id) VALUES ($1, $2, $3), ($1, $2, $4), ($1, $5, $2), ($1, $6, $2)`,
		d.tarefa, naLista("Espera em sigilo"), solta("Laudo", nil), solta("Bloqueada do travado", rosa), solta("Recurso", nil))
	d.gravar(t, `INSERT INTO tarefas_relacoes (tenant_id, tarefa_a_id, tarefa_b_id) SELECT $1, least($2, x), greatest($2, x) FROM unnest($3::uuid[]) x`,
		d.tarefa, []pgtype.UUID{naLista("Ligada em sigilo"), solta("Ligada do travado", rosa), solta("Caso parecido", nil)})
	citadas := `["` + privada.String() + `","` + travada.String() + `","` + solta("Caso irmão", nil).String() + `"]`
	d.campo(t, "Irmãs", "relacao", `{}`, citadas)
	d.campo(t, "Só escondidas", "relacao", `{}`, `["`+travada.String()+`"]`)
	andamento := d.campo(t, "Andamento", "progresso", `{"modo":"subtarefas"}`, "")
	d.campo(t, "Dobro", "formula", `{"expressao":"{`+andamento.String()+`} * 2"}`, "")
	mudou(t, d.pool, d.tenant, d.tarefa, "bloqueia", "", `{"id":"`+travada.String()+`","descricao":"Defesa do travado"}`)
	mudou(t, d.pool, d.tenant, d.tarefa, "esperaPor", "", `{"id":"`+privada.String()+`","descricao":"Acordo em sigilo"}`)
}

// Spec 116, item 11: a tarefa que quem pede não vê não aparece em lugar nenhum da demanda, nem o que está embaixo dela, e nenhuma
// conta a denuncia. A de espaço privado só a direção, o gestor e o membro veem; a de cliente travado, só a direção.
func TestVerTarefa_DemandaComEscondidas(t *testing.T) {
	d := novaDemanda(t)
	d.comEscondidas(t)
	membro := importadateste.Atendente(t, d.pool, d.tenant)
	d.gravar(t, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $2 FROM espacos WHERE tenant_id = $1 AND privado`, membro.UsuarioID)
	const daTarefa = 2 // os comentários da própria tarefa
	comPrivada := []string{"1 Perícia", "1 Acordo em sigilo", "2 Minuta, embaixo da em sigilo"}
	for nome, c := range map[string]struct {
		quem                      sessao.Identidade
		deCima, somem             string
		arvore, ligadas, campos   []string
		mudancas                  []string
		comentarios, dasEscondida int
	}{
		"direção": {quem: d.admin, deCima: "De cima em sigilo", arvore: append(slices.Clone(comPrivada), "1 Defesa do travado"),
			ligadas: []string{"bloqueia Bloqueada do travado", "bloqueia Recurso", "espera por Espera em sigilo", "espera por Laudo",
				"ligada a Ligada em sigilo", "ligada a Ligada do travado", "ligada a Caso parecido"},
			campos:   []string{"Irmãs: Acordo em sigilo, Defesa do travado, Caso irmão", "Só escondidas: Defesa do travado", "Andamento: 66%", "Dobro: 132"},
			mudancas: []string{"bloqueia: vazio → “Defesa do travado”", "espera por: vazio → “Acordo em sigilo”"}, comentarios: daTarefa + 5},
		"gestor": {quem: sessao.Identidade{TenantID: d.tenant, Papel: sessao.Gestor}, somem: "travado", deCima: "De cima em sigilo", arvore: comPrivada,
			ligadas:  []string{"bloqueia Recurso", "espera por Espera em sigilo", "espera por Laudo", "ligada a Ligada em sigilo", "ligada a Caso parecido"},
			campos:   []string{"Irmãs: Acordo em sigilo, Caso irmão", "Andamento: 50%"},
			mudancas: []string{"bloqueia: vazio → (sem acesso)", "espera por: vazio → “Acordo em sigilo”"}, comentarios: daTarefa + 4},
		"atendente do espaço": {quem: membro, somem: "travado", deCima: "De cima em sigilo", arvore: comPrivada,
			ligadas:  []string{"bloqueia Recurso", "espera por Espera em sigilo", "espera por Laudo", "ligada a Ligada em sigilo", "ligada a Caso parecido"},
			campos:   []string{"Irmãs: Acordo em sigilo, Caso irmão", "Andamento: 50%"},
			mudancas: []string{"bloqueia: vazio → (sem acesso)", "espera por: vazio → “Acordo em sigilo”"}, comentarios: daTarefa + 4},
		"atendente de fora": {quem: importadateste.Atendente(t, d.pool, d.tenant), somem: "sigilo travado", arvore: []string{"1 Perícia"},
			ligadas:  []string{"bloqueia Recurso", "espera por Laudo", "ligada a Caso parecido"},
			campos:   []string{"Irmãs: Caso irmão", "Andamento: 0%"},
			mudancas: []string{"bloqueia: vazio → (sem acesso)", "espera por: vazio → (sem acesso)"}, comentarios: daTarefa + 1},
	} {
		nm, resposta := d.ler(t, c.quem)
		deCima := ""
		if nm.TarefaDeCima != nil {
			deCima = nm.TarefaDeCima.Titulo
		}
		var mudancas []string
		for _, h := range nm.Historico[1:] { // a primeira é a que o cenário já grava
			mudancas = append(mudancas, h.Mudanca)
		}
		if !slices.Equal(arvore(nm), c.arvore) || deCima != c.deCima || !slices.Equal(ordenadas(ligadas(nm)), ordenadas(c.ligadas)) {
			t.Errorf("%s: de cima %q, árvore %q, ligadas %q", nome, deCima, arvore(nm), ligadas(nm))
		}
		if !slices.Equal(preenchidos(nm), c.campos) || !slices.Equal(mudancas, c.mudancas) || len(nm.Comentarios) != c.comentarios {
			t.Errorf("%s: campos %q, mudanças %q, %d comentários", nome, preenchidos(nm), mudancas, len(nm.Comentarios))
		}
		if n := nm.SubtarefasDeFora + nm.DependenciasDeFora + nm.CamposDeFora + nm.ComentariosAntigosDeFora + nm.ComentariosDeSubtarefasDeFora; n != 0 {
			t.Errorf("%s: a conta denuncia %d", nome, n)
		}
		for _, some := range strings.Fields(c.somem) {
			if strings.Contains(resposta, some) {
				t.Errorf("%s leu %q: %s", nome, some, resposta)
			}
		}
	}
}

func ordenadas(s []string) []string { return slices.Sorted(slices.Values(s)) }

// Outro escritório com os mesmos ids (a chave é tenant e id) não muda uma letra da demanda deste.
func TestVerTarefa_DemandaDeUmEscritorioSo(t *testing.T) {
	d := novaDemanda(t)
	d.tresNiveis(t)
	d.comEscondidas(t)
	d.campo(t, "Vara", "texto", `{}`, `"2ª Vara"`)
	d.gravar(t, `WITH g AS (INSERT INTO tags_tarefa (tenant_id, espaco_id, nome) SELECT $1, id, 'mutirão' FROM espacos WHERE tenant_id = $1 AND nome = 'Cível' RETURNING id)
		INSERT INTO tarefas_tags (tenant_id, tarefa_id, tag_id) SELECT $1, $2, id FROM g`, d.tarefa)
	d.gravar(t, `WITH c AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'Documentos', 'a') RETURNING id)
		INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) SELECT $1, id, 'Laudo', 'a' FROM c`, d.tarefa)
	_, antes := d.ler(t, d.admin)
	outro, _ := importadateste.EscritorioDoClickUp(t, d.pool)
	for _, copia := range []string{
		`INSERT INTO espacos (tenant_id, id, nome, ordem) SELECT $2, id, 'ALHEIO', ordem FROM espacos WHERE tenant_id = $1`,
		`INSERT INTO listas (tenant_id, id, espaco_id, nome, ordem) SELECT $2, id, espaco_id, 'ALHEIO', ordem FROM listas WHERE tenant_id = $1`,
		`INSERT INTO status_tarefa (tenant_id, id, lista_id, nome, grupo, ordem) SELECT $2, id, lista_id, 'ALHEIO', grupo, ordem FROM status_tarefa WHERE tenant_id = $1 AND lista_id IS NOT NULL`,
		`INSERT INTO tarefas (tenant_id, id, descricao, origem, lista_id, status_id, tarefa_pai_id, ordem) SELECT $2, id, 'ALHEIO', origem, lista_id, status_id, tarefa_pai_id, ordem FROM tarefas WHERE tenant_id = $1`,
		`INSERT INTO tarefas (tenant_id, descricao, origem, tarefa_pai_id) SELECT $2, 'ALHEIO a mais', 'pessoa', id FROM tarefas WHERE tenant_id = $1`,
		`INSERT INTO tarefas_comentarios (tenant_id, id, tarefa_id, texto) SELECT $2, id, tarefa_id, 'ALHEIO' FROM tarefas_comentarios WHERE tenant_id = $1`,
		`INSERT INTO tarefas_dependencias (tenant_id, tarefa_id, espera_por_id) SELECT $2, tarefa_id, espera_por_id FROM tarefas_dependencias WHERE tenant_id = $1`,
		`INSERT INTO tarefas_relacoes (tenant_id, tarefa_a_id, tarefa_b_id) SELECT $2, tarefa_a_id, tarefa_b_id FROM tarefas_relacoes WHERE tenant_id = $1`,
		`INSERT INTO campos (tenant_id, id, espaco_id, nome, tipo, config) SELECT $2, id, espaco_id, 'ALHEIO ' || nome, tipo, config FROM campos WHERE tenant_id = $1`,
		`INSERT INTO tarefas_campos_valores (tenant_id, tarefa_id, campo_id, valor) SELECT $2, tarefa_id, campo_id, '"ALHEIO"' FROM tarefas_campos_valores WHERE tenant_id = $1`,
		`INSERT INTO checklists (tenant_id, id, tarefa_id, nome, ordem) SELECT $2, id, tarefa_id, 'ALHEIO', ordem FROM checklists WHERE tenant_id = $1`,
		`INSERT INTO checklist_itens (tenant_id, id, checklist_id, texto, ordem) SELECT $2, id, checklist_id, 'ALHEIO', ordem FROM checklist_itens WHERE tenant_id = $1`,
		`INSERT INTO tags_tarefa (tenant_id, id, espaco_id, nome) SELECT $2, id, espaco_id, 'ALHEIO' FROM tags_tarefa WHERE tenant_id = $1`,
		`INSERT INTO tarefas_tags (tenant_id, tarefa_id, tag_id) SELECT $2, tarefa_id, tag_id FROM tarefas_tags WHERE tenant_id = $1`,
		`INSERT INTO tarefas_historico (tenant_id, id, tarefa_id, campo, depois, fonte) SELECT $2, id, tarefa_id, campo, '"ALHEIO"', fonte FROM tarefas_historico WHERE tenant_id = $1`,
	} {
		d.gravar(t, copia, outro)
	}
	if _, depois := d.ler(t, d.admin); depois != antes {
		t.Errorf("com os mesmos ids em outro escritório a resposta mudou:\nantes  %s\ndepois %s", antes, depois)
	}
	r, err := Ler(t.Context(), d.pool, sessao.Identidade{TenantID: outro, Papel: sessao.Admin}, d.tarefa.String())
	if err != nil || len(r.NoNM) != 1 || r.NoNM[0].Titulo != "ALHEIO" || slices.ContainsFunc(arvore(r.NoNM[0]), func(s string) bool { return !strings.Contains(s, "ALHEIO") }) {
		t.Errorf("o outro escritório leu %+v, %v", r, err)
	}
}
