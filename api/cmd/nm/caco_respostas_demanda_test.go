package main

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// semearDemanda grava os clientes das perguntas sobre a demanda (spec 115, itens 13 e 14): um com a história inteira e uma tarefa de espaço
// privado, duas de nome igual, um com o processamento travado e um cuja pendência fica atrás de trinta mais antigas. Nada aqui está vencido nem vence
// antes do prazo do processo, para os casos antigos seguirem com a resposta deles.
func semearDemanda(t *testing.T, pool *pgxpool.Pool, helena, rui, lia sessao.Identidade) {
	t.Helper()
	tenant := helena.TenantID
	jeronimo, tiburcio := novaPasta(t, pool, tenant, "Jerônimo Aroeira Pinto", lia.UsuarioID), novaPasta(t, pool, tenant, "Tibúrcio Cajazeira Nunes", rui.UsuarioID)
	severina, valdemar := novaPasta(t, pool, tenant, "Severina Baraúna Costa", lia.UsuarioID), novaPasta(t, pool, tenant, "Valdemar Imburana Reis", lia.UsuarioID)
	novaPasta(t, pool, tenant, "Severina Baraúna Costa", rui.UsuarioID)
	feirantes := novaPasta(t, pool, tenant, "Associação Exemplo dos Feirantes", lia.UsuarioID)
	gravarTeste(t, pool, `UPDATE clientes SET processamento_autorizado = false WHERE tenant_id = $1 AND id = $2`, tenant, valdemar)

	// criada, prazo e feita em dias; feita zero é aberta
	tarefa := func(descricao, prioridade string, dono, cliente pgtype.UUID, criada, prazo, feita int) pgtype.UUID {
		return novoID(t, pool, `WITH ta AS (INSERT INTO tarefas (tenant_id, descricao, origem, lista_id, status_id, prioridade, responsavel_id, criada_por, cliente_id,
				criada_em, prazo, status, concluida_em, concluida_por)
				SELECT $1, $2, 'pessoa', l.id, s.id, $3, $4, $4, $5, now() - $6::int * interval '1 day', now() + $7::int * interval '1 day',
					CASE WHEN $8::int > 0 THEN 'concluida' ELSE 'pendente' END, CASE WHEN $8::int > 0 THEN now() - $8::int * interval '1 day' END,
					CASE WHEN $8::int > 0 THEN $4::uuid END
				FROM listas l JOIN status_tarefa s ON s.espaco_id = l.espaco_id AND s.ordem = CASE WHEN $8::int > 0 THEN 2 ELSE 0 END
				WHERE l.tenant_id = $1 AND l.entrada RETURNING id),
			r AS (INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) SELECT $1, id, $4 FROM ta)
			SELECT id FROM ta`, tenant, descricao, prioridade, dono, cliente, criada, prazo, feita)
	}
	comentario := func(tarefa pgtype.UUID, autor sessao.Identidade, texto string, dias int) {
		gravarTeste(t, pool, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, criado_em)
			VALUES ($1, $2, $3, $4, now() - $5::int * interval '1 day')`, tenant, tarefa, autor.UsuarioID, texto, dias)
	}
	tarefa("Protocolar o pedido de revisão do aluguel", "media", lia.UsuarioID, jeronimo, 40, -18, 20)
	comentario(tarefa("Retirar a matrícula do imóvel no cartório", "media", rui.UsuarioID, jeronimo, 60, 20, 0), rui, "O cartório só entrega com a guia paga", 25)
	replica := tarefa("Preparar a réplica do Jerônimo", "alta", lia.UsuarioID, jeronimo, 10, 9, 0)
	comentario(replica, lia, "Falei com o cliente: ele traz o contrato de aluguel na quinta", 2)
	gravarTeste(t, pool, `WITH s AS (SELECT to_jsonb(max(id::text) FILTER (WHERE nome = 'A fazer')) AS antes, to_jsonb(max(id::text) FILTER (WHERE nome = 'Fazendo')) AS depois
			FROM status_tarefa WHERE tenant_id = $1)
		INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, autor_id, fonte, em)
		SELECT $1::uuid, $2::uuid, 'responsaveis', jsonb_build_array($3::uuid), jsonb_build_array($4::uuid), $5::uuid, 'pessoa', now() - interval '9 days'
		UNION ALL SELECT $1, $2, 'statusId', s.antes, s.depois, $4, 'pessoa', now() - interval '8 days' FROM s`, tenant, replica, rui.UsuarioID, lia.UsuarioID, helena.UsuarioID)
	gravarTeste(t, pool, `UPDATE tarefas SET status_id = (SELECT id FROM status_tarefa WHERE tenant_id = $1 AND nome = 'Fazendo') WHERE tenant_id = $1 AND id = $2`, tenant, replica)
	tarefa("Responder a notificação da prefeitura", "urgente", lia.UsuarioID, pgtype.UUID{}, 3, 7, 0)
	tarefa("Enviar a notificação ao vizinho", "media", lia.UsuarioID, severina, 30, -10, 12)
	tarefa("Separar os extratos do Valdemar", "media", lia.UsuarioID, valdemar, 30, -10, 11)
	novoID(t, pool, `WITH e AS (INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'Diretoria', 'b', true) RETURNING id),
			s AS (INSERT INTO status_tarefa (tenant_id, espaco_id, nome, grupo, ordem) SELECT $1, id, 'Aberta', 'nao_iniciado', 0 FROM e RETURNING id),
			l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Só da direção', 'a' FROM e RETURNING id)
		INSERT INTO tarefas (tenant_id, descricao, origem, lista_id, status_id, responsavel_id, criada_por, cliente_id, prazo)
			SELECT $1, 'Negociar a saída do sócio do Jerônimo', 'pessoa', l.id, s.id, $2, $2, $3, now() + interval '11 days' FROM l, s RETURNING id`, tenant, helena.UsuarioID, jeronimo)

	gravarTeste(t, pool, `INSERT INTO pendencias_cliente (tenant_id, cliente_id, tipo, descricao, criado_em, resolvida_em, resolvida_por)
		SELECT $1::uuid, $2::uuid, 'outro', 'Falta o número do registro do imóvel', now() - interval '12 days', NULL::timestamptz, NULL::uuid
		UNION ALL SELECT $1, $2, 'outro', 'Conferir o endereço do imóvel', now() - interval '30 days', now() - interval '7 days', $3::uuid
		UNION ALL SELECT $1, $4::uuid, 'falta_documento', 'Trocar a conta de luz vencida', now(), NULL, NULL
		UNION ALL SELECT $1, $5::uuid, 'outro', 'Conferir a ficha do feirante ' || n, now() - interval '5 days', NULL, NULL FROM generate_series(1, 30) n`,
		tenant, jeronimo, lia.UsuarioID, tiburcio, feirantes)
	gravarTeste(t, pool, `INSERT INTO itens_barema (tenant_id, cliente_id, modelo_nome, rotulo, ordem, status, criado_em)
		VALUES ($1, $2, 'Documentos da ação', 'Contrato de aluguel', 0, 'pendente', now() - interval '12 days')`, tenant, jeronimo)
}
