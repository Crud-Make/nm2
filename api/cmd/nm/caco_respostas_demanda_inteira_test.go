package main

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func init() { semeadoresDaBateria = append(semeadoresDaBateria, semearDemandaInteira) }

// semearDemandaInteira pendura numa tarefa do Tibúrcio o que o ClickUp espalha: subtarefas em dois níveis, uma delas de espaço privado, com
// comentário, e um checklist (spec 116, itens 10 a 12). Sem prazo e criada agora, não entra nas listas dos casos antigos.
func semearDemandaInteira(t *testing.T, pool *pgxpool.Pool, p pessoasDaBateria) {
	t.Helper()
	const recurso, pericia, clinica, privada = "0192f0a1-7c3e-7000-8000-000000000116", "0192f0a1-7c3e-7000-8000-000000000117",
		"0192f0a1-7c3e-7000-8000-000000000118", "0192f0a1-7c3e-7000-8000-000000000119"
	tenant := p.Rui.TenantID
	for _, x := range []struct {
		id, titulo string
		pai        any
		dono       sessao.Identidade
		feita      bool
		comentario string
	}{
		{recurso, "Montar o recurso do Tibúrcio", nil, p.Rui, false, "Protocolei o pedido de vista do processo"},
		{pericia, "Marcar a perícia", recurso, p.Lia, true, "Perícia marcada para o dia 14 às 9h"},
		{clinica, "Avisar a clínica", pericia, p.Rui, false, "A clínica pediu o encaminhamento do médico"},
		{privada, "Combinar os honorários do perito", recurso, p.Helena, false, "O perito aceitou o parcelamento"},
	} {
		gravarTeste(t, pool, `WITH ta AS (INSERT INTO tarefas (tenant_id, id, descricao, origem, lista_id, status_id, responsavel_id, criada_por, cliente_id,
				tarefa_pai_id, status, concluida_em, concluida_por)
				SELECT $1, $2::uuid, $3, 'pessoa', l.id, s.id, $5, $5, c.id, $4::uuid, CASE WHEN $6 THEN 'concluida' ELSE 'pendente' END,
					CASE WHEN $6 THEN now() END, CASE WHEN $6 THEN $5::uuid END
				FROM listas l JOIN status_tarefa s ON s.espaco_id = l.espaco_id AND s.ordem = CASE WHEN $6 THEN 2 ELSE 0 END
				JOIN clientes c ON c.tenant_id = l.tenant_id AND c.nome = 'Tibúrcio Cajazeira Nunes'
				WHERE l.tenant_id = $1 AND CASE WHEN $8 THEN l.nome = 'Só da direção' ELSE l.entrada END RETURNING tenant_id, id),
			r AS (INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) SELECT tenant_id, id, $5 FROM ta)
			INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto) SELECT tenant_id, id, $5, $7 FROM ta`,
			tenant, x.id, x.titulo, x.pai, x.dono.UsuarioID, x.feita, x.comentario, x.id == privada)
	}
	gravarTeste(t, pool, `WITH c AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, 'Documentos do recurso', 'a') RETURNING id)
		INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem, feito_em) SELECT $1, c.id, i.texto, i.ordem, i.feito FROM c,
			(VALUES ('Cópia do RG', 'a', now()), ('Laudo do ortopedista', 'b', NULL), ('Extrato do FGTS', 'c', NULL)) i (texto, ordem, feito)`, tenant, recurso)
	// gravada por último: a última providência do Tibúrcio é uma mudança de status, não um comentário (spec 116, item 24)
	gravarTeste(t, pool, `WITH st AS (INSERT INTO status_tarefa (tenant_id, espaco_id, nome, grupo, ordem)
				SELECT $1, espaco_id, 'Revisão final', 'ativo', 9 FROM listas WHERE tenant_id = $1 AND entrada RETURNING id),
			ta AS (INSERT INTO tarefas (tenant_id, descricao, origem, lista_id, status_id, status, responsavel_id, criada_por, cliente_id)
				SELECT $1, 'Revisar os cálculos do Tibúrcio', 'pessoa', l.id, st.id, 'em_andamento', $2, $2, c.id FROM st, listas l, clientes c
				WHERE l.tenant_id = $1 AND l.entrada AND c.tenant_id = $1 AND c.nome = 'Tibúrcio Cajazeira Nunes' RETURNING id)
		INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, depois, autor_id, fonte) SELECT $1, ta.id, m.campo, m.depois, $2, 'pessoa' FROM ta, st,
			LATERAL (VALUES ('status', '"em_andamento"'::jsonb), ('statusId', to_jsonb(st.id))) m (campo, depois)`, tenant, p.Lia.UsuarioID)
}
