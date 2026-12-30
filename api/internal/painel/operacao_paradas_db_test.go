package painel

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 116, item 23: o item marcado, o anexo posto e o que andou nas subtarefas de qualquer nível, da equipe toda e concluídas inclusive,
// movem a tarefa. O que a importação grava sozinha não move, e a volta na árvore não trava a leitura.
func TestOperacao_ParadasContaOQueAndouEmbaixo(t *testing.T) {
	m := novaMesaOperacao(t)
	ana, beto := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	antiga, ontem := m.agora.AddDate(0, 0, -50), m.agora.AddDate(0, 0, -1)
	raiz := func(desc string) pgtype.UUID { return m.tarefaCom(t, m.a, desc, ana, "media", nil, antiga) }
	sub := func(pai pgtype.UUID, status string) pgtype.UUID {
		return inserir(t, m.pool, `UPDATE tarefas SET tarefa_pai_id = $2, criada_em = $3 WHERE id = $1 RETURNING id`,
			m.tarefaAberta(t, m.a, "Subtarefa", beto, nil, nil, status), pai, antiga)
	}
	comentar := func(tarefa pgtype.UUID, dias int) {
		inserir(t, m.pool, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, texto, criado_em) VALUES ($1, $2, 'x', $3) RETURNING id`,
			m.a, tarefa, m.agora.AddDate(0, 0, -dias))
	}
	mudar := func(tarefa pgtype.UUID, fonte string) {
		inserir(t, m.pool, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, fonte, em) VALUES ($1, $2, 'status', $3, $4) RETURNING id`, m.a, tarefa, fonte, ontem)
	}
	marcar := func(tarefa pgtype.UUID, quem any) {
		inserir(t, m.pool, `WITH k AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'Documentos', 'a') RETURNING id)
			INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem, feito_em, feito_por) SELECT $1, id, 'RG', 'a', $3, $4 FROM k RETURNING id`, m.a, tarefa, ontem, quem)
	}
	anexar := func(tarefa pgtype.UUID, quem any) {
		inserir(t, m.pool, `WITH mi AS (INSERT INTO midias (tenant_id, mime, estado) VALUES ($1, 'application/pdf', 'indisponivel') RETURNING id)
			INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome, enviado_por, criado_em) SELECT $1, $2, id, 'RG.pdf', $4, $3 FROM mi RETURNING id`, m.a, tarefa, ontem, quem)
	}
	comentar(sub(sub(raiz("Neta comentada"), "concluida"), "pendente"), 1)
	mudar(sub(raiz("Subtarefa concluída ontem"), "concluida"), "pessoa")
	marcar(raiz("Item marcado"), ana)
	marcar(sub(raiz("Item marcado embaixo"), "pendente"), beto)
	anexar(raiz("Anexo posto"), beto)
	inserir(t, m.pool, `UPDATE tarefas SET criada_em = $2 WHERE id = $1 RETURNING id`, sub(raiz("Subtarefa nova"), "pendente"), ontem)

	marcar(raiz("Item da importação"), nil)
	anexar(raiz("Anexo da importação"), nil)
	mudar(sub(raiz("Subtarefa importada"), "pendente"), "sistema")
	inserir(t, m.pool, `UPDATE tarefas SET criada_em = $2, origem = 'importacao', chave_origem = 'x', motivo = 'Importada' WHERE id = $1 RETURNING id`,
		sub(raiz("Subtarefa que a importação criou"), "pendente"), ontem)
	comentar(sub(raiz("Comentada embaixo há trinta"), "pendente"), 30)
	volta := raiz("Volta na árvore")
	inserir(t, m.pool, `UPDATE tarefas SET tarefa_pai_id = $2 WHERE id = $1 RETURNING id`, volta, sub(volta, "pendente"))

	p := m.ver(t, "ana", OperacaoParadas, "", "").parte(t, "tarefas paradas")
	tempo := map[string]string{}
	for _, it := range p.Itens {
		tempo[it.Nome] = it.Tempo
	}
	quer := []string{"Anexo da importação", "Comentada embaixo há trinta", "Item da importação", "Subtarefa importada", "Subtarefa que a importação criou", "Volta na árvore"}
	var nomes []string
	for nome := range tempo {
		nomes = append(nomes, nome)
	}
	if slices.Sort(nomes); !slices.Equal(nomes, quer) || p.Total != len(quer) {
		t.Errorf("paradas de Ana (%d) = %q, quer %q", p.Total, nomes, quer)
	}
	if tempo["Comentada embaixo há trinta"] != "há 30 dias" || tempo["Item da importação"] != "há 50 dias" {
		t.Errorf("há quanto tempo = %v", tempo)
	}
}
