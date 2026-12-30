package main

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func init() { semeadoresDaBateria = append(semeadoresDaBateria, semearProvidencias) }

// semearProvidencias cria duas pastas arquivadas, que não entram na carteira dos casos antigos (spec 116, itens 25 e 34 a 36): a da Dalvina, com
// o advogado que saiu do escritório e o laudo que a Lia anexou por último, e a do Genivaldo, com mais coisa feita do que cabe numa resposta.
func semearProvidencias(t *testing.T, pool *pgxpool.Pool, p pessoasDaBateria) {
	t.Helper()
	tenant := p.Rui.TenantID
	otavio := novoID(t, pool, `INSERT INTO usuarios (tenant_id, nome, email, senha_hash, papel, ativo)
		VALUES ($1, 'Otávio Mangaba', uuidv7() || '@exemplo.test', 'x', 'atendente', false) RETURNING id`, tenant)
	dalvina := novaPasta(t, pool, tenant, "Dalvina Sucupira Prates", otavio)
	genivaldo := novaPasta(t, pool, tenant, "Genivaldo Umbuzeiro Lins", p.Rui.UsuarioID)
	gravarTeste(t, pool, `UPDATE clientes SET arquivado_em = now() WHERE tenant_id = $1 AND id = ANY($2::uuid[])`, tenant, []pgtype.UUID{dalvina, genivaldo})
	gravarTeste(t, pool, `WITH ta AS (INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, status, criada_em, concluida_em, concluida_por)
				VALUES ($1, $2, 'Reunir os exames da Dalvina', 'pessoa', 'concluida', '2026-02-01T13:00:00Z', '2026-03-02T13:00:00Z', $3) RETURNING id),
			m AS (INSERT INTO midias (tenant_id, mime, estado) VALUES ($1, 'application/pdf', 'indisponivel') RETURNING id)
		INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome, enviado_por, criado_em)
		SELECT $1, ta.id, m.id, 'Laudo do ortopedista.pdf', $4, '2026-03-09T13:00:00Z' FROM ta, m`, tenant, dalvina, otavio, p.Lia.UsuarioID)
	gravarTeste(t, pool, `WITH ta AS (INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, status, criada_em, concluida_em, concluida_por)
				VALUES ($1, $2, 'Preparar o inventário do Genivaldo', 'pessoa', 'concluida', '2026-02-01T13:00:00Z', '2026-02-02T13:00:00Z', $3) RETURNING id)
		INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, criado_em)
		SELECT $1, ta.id, $3, CASE n WHEN 5 THEN 'Recebi a procuração com firma reconhecida' WHEN 12 THEN 'Pedi a certidão de casamento atualizada'
			ELSE 'Passo interno ' || n || ' do inventário' END, '2026-02-03T13:00:00Z'::timestamptz + n * interval '1 day'
		FROM ta, generate_series(1, 45) n`, tenant, genivaldo, p.Rui.UsuarioID)
	// a que cita o Genivaldo e ninguém ligou a ele (item 25); concluída, para não entrar no que está aberto nos casos antigos
	gravarTeste(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem, status, criada_em, concluida_em, concluida_por, responsavel_id)
		VALUES ($1, 'Emitir a guia do ITCMD de Genivaldo Umbuzeiro Lins', 'pessoa', 'concluida', '2026-02-01T13:00:00Z', '2026-02-04T13:00:00Z', $2, $2)`,
		tenant, p.Lia.UsuarioID)
}
