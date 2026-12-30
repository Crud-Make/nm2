package importada

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// Passou de 200, sai a conta do que ficou de fora: as primeiras subtarefas e os primeiros itens, e os comentários mais novos.
func TestVerTarefa_DemandaAlemDoTeto(t *testing.T) {
	d := novaDemanda(t)
	d.gravar(t, `WITH f AS (INSERT INTO tarefas (tenant_id, descricao, origem, tarefa_pai_id, ordem)
			SELECT $1, 'Subtarefa ' || n, 'pessoa', $2, lpad(n::text, 4, '0') FROM generate_series(1, 230) n RETURNING id, ordem)
		INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, texto, criado_em) SELECT $1, id, 'Comentário ' || ordem, '2026-12-05T10:00:00Z'::timestamptz + ordem::int * interval '1 minute' FROM f`, d.tarefa)
	d.gravar(t, `WITH c AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'A', 'a'), ($1, $2, 'B', 'b'), ($1, $2, 'C', 'c') RETURNING id)
		INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) SELECT $1, id, 'Item ' || n, lpad(n::text, 4, '0') FROM c, generate_series(1, 150) n`, d.tarefa)
	nm, _ := d.ler(t, d.admin)
	if n := len(nm.Subtarefas); n != 200 || nm.SubtarefasDeFora != 30 || nm.Subtarefas[199].Titulo != "Subtarefa 200" {
		t.Errorf("%d subtarefas, %d de fora", n, nm.SubtarefasDeFora)
	}
	if len(nm.Checklists) != 2 || len(nm.Checklists[0].Itens) != 150 || len(nm.Checklists[1].Itens) != 50 || nm.ItensDeChecklistDeFora != 250 {
		t.Errorf("%d checklists, %d itens de fora", len(nm.Checklists), nm.ItensDeChecklistDeFora)
	}
	// os 2 da tarefa são de antes e não perdem o lugar para os 230 das subtarefas; n é a posição entre todos os 232
	cs := nm.Comentarios
	if len(cs) != 202 || cs[0].Texto != "Falei com a cliente." || cs[2].N != 33 || cs[2].Texto != "Comentário 0031" || cs[201].N != 232 {
		t.Errorf("%d comentários: %+v", len(cs), cs[:min(3, len(cs))])
	}
	if nm.ComentariosAntigosDeFora != 0 || nm.ComentariosDeSubtarefasDeFora != 30 {
		t.Errorf("%d da tarefa e %d das subtarefas de fora; quer 0 e 30", nm.ComentariosAntigosDeFora, nm.ComentariosDeSubtarefasDeFora)
	}
}

// A cota é uma só: o que já saía antes da spec 116 (descrição, comentários, anexos e histórico da tarefa) entra primeiro e inteiro; o
// resto entra na ordem até não caber, e o que não coube é contado.
func TestVerTarefa_DemandaAlemDaCota(t *testing.T) {
	d := novaDemanda(t)
	d.gravar(t, `UPDATE tarefas_historico SET depois = '"alta"' WHERE tenant_id = $1`)
	d.gravar(t, `UPDATE tarefas_comentarios SET texto = 'x' WHERE tenant_id = $1`)
	const doHistorico = len("prioridade: media → alta") - len("→") + 1 // em runas
	// sobram 1.300 para o que é da spec 116
	sobra := 1_300
	d.gravar(t, `UPDATE tarefas SET descricao_rica = to_jsonb(repeat('d', $3)) WHERE tenant_id = $1 AND id = $2`, d.tarefa, cotaPorParte-5*9_000-2-doHistorico-len("Laudo.pdf")-sobra)
	for dia := range 5 {
		d.comentar(t, d.tarefa, 10+dia, strings.Repeat("c", 9_000))
	}
	importadateste.Gravar(t, d.pool, `WITH m AS (INSERT INTO midias (tenant_id, mime, estado) VALUES ($1, 'application/pdf', 'indisponivel') RETURNING id)
		INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome) SELECT $1, $2, id, 'Laudo.pdf' FROM m`, d.tenant, d.tarefa)
	// dois itens de 500 cabem (sobram 300), o terceiro não, nem o curto depois dele
	d.gravar(t, `WITH c AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'Documentos', 'a') RETURNING id)
		INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) SELECT $1, id, i, o FROM c, unnest(ARRAY[repeat('i', 500), repeat('i', 500), repeat('i', 500), 'curto'],
			ARRAY['a', 'b', 'c', 'd']) x (i, o)`, d.tarefa)
	// duas subtarefas de 100 com o status de 10 cabem (sobram 80), a terceira não
	var subs []pgtype.UUID
	for n := range 4 {
		subs = append(subs, d.filha(t, d.tarefa, fmt.Sprint(n), strings.Repeat("s", 100)))
	}
	d.campo(t, "Vara", "texto", `{}`, `"2ª"`) // 6 cabem (sobram 74)
	d.campo(t, "Resumo", "texto", `{}`, `"`+strings.Repeat("r", 100)+`"`)
	d.comentar(t, subs[0], 20, "Comentário que não coube.")
	d.comentar(t, subs[3], 21, "Nem o da subtarefa que não coube.")
	nm, _ := d.ler(t, d.admin)
	if nm.DescricaoCaracteresDeFora+nm.ComentariosAntigosDeFora+nm.AnexosAntigosDeFora+nm.HistoricoAntigoDeFora != 0 || len(nm.Comentarios) != 7 || len(nm.Anexos) != 1 || len(nm.Historico) != 1 {
		t.Errorf("o que já saía perdeu o lugar: %d comentários, %d anexos, %d mudanças", len(nm.Comentarios), len(nm.Anexos), len(nm.Historico))
	}
	if len(nm.Checklists) != 1 || len(nm.Checklists[0].Itens) != 2 || nm.ItensDeChecklistDeFora != 2 {
		t.Errorf("%d itens de checklist de fora; quer 2", nm.ItensDeChecklistDeFora)
	}
	if len(nm.Subtarefas) != 2 || nm.SubtarefasDeFora != 2 || len(nm.Campos) != 1 || nm.CamposDeFora != 1 || nm.ComentariosDeSubtarefasDeFora != 2 {
		t.Errorf("de fora: %d subtarefas, %d campos, %d comentários delas; quer 2, 1 e 2", nm.SubtarefasDeFora, nm.CamposDeFora, nm.ComentariosDeSubtarefasDeFora)
	}
}

// A data que é só a hora em que a tarefa entrou no NM não sai como a da criação nem a da conclusão, na de cima e na subtarefa.
func TestVerTarefa_DataDaImportacao(t *testing.T) {
	d := novaDemanda(t)
	d.filha(t, d.tarefa, "a", "Pedir o CNIS")
	d.gravar(t, `UPDATE tarefas SET origem = 'importacao', chave_origem = 'clickup:86datas' || coalesce(ordem, ''), motivo = 'Importada', status = 'concluida',
		criada_em = '2026-12-01T12:00:00Z', concluida_em = '2026-12-01T12:00:00Z' WHERE tenant_id = $1`)
	nm, _ := d.ler(t, d.admin)
	if nm.CriadaEm != nil || nm.ConcluidaEm != nil || nm.ImportadaEm == nil || nm.ImportadaEm.Day() != 1 {
		t.Errorf("do Markdown: criada %v, concluída %v, importada %v", nm.CriadaEm, nm.ConcluidaEm, nm.ImportadaEm)
	}
	if s := nm.Subtarefas[0]; !s.Concluida || s.ConcluidaEm != nil {
		t.Errorf("subtarefa do Markdown = %+v", s)
	}
	// a do ClickNM grava o histórico, fonte sistema, na mesma hora; com a data do ClickUp, as duas horas são outras
	d.gravar(t, `UPDATE tarefas SET chave_origem = '86datas', concluida_em = '2026-12-04T12:00:00Z' WHERE tenant_id = $1 AND id = $2`, d.tarefa)
	d.gravar(t, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, depois, fonte, em) VALUES ($1, $2, 'descricao', '"x"', 'sistema', '2026-12-01T12:00:00Z')`, d.tarefa)
	if nm, _ = d.ler(t, d.admin); nm.CriadaEm != nil || nm.ImportadaEm == nil || nm.ConcluidaEm == nil || nm.ConcluidaEm.Day() != 4 {
		t.Errorf("do ClickNM sem a data: criada %v, importada %v, concluída %v", nm.CriadaEm, nm.ImportadaEm, nm.ConcluidaEm)
	}
	d.gravar(t, `UPDATE tarefas SET criada_em = '2025-03-02T12:00:00Z' WHERE tenant_id = $1 AND id = $2`, d.tarefa)
	if nm, _ = d.ler(t, d.admin); nm.CriadaEm == nil || nm.CriadaEm.Year() != 2025 || nm.ImportadaEm != nil {
		t.Errorf("com a data do ClickUp: criada %v, importada %v", nm.CriadaEm, nm.ImportadaEm)
	}
}
