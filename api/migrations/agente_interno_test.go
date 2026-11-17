package migrations

import "testing"

// A 0150 sobe aceitando a conversa do agente (uma por pessoa), a mensagem do agente sem autor e a origem
// agente_interno; desce apagando a conversa do agente e voltando a tarefa para pessoa; e sobe de novo.
func TestAgenteInterno_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 150); err != nil {
		t.Fatalf("aplicar 0150: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	usuario := inserir(t, conn, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'ana@t.br', 'Ana', 'atendente', 'x') RETURNING id`, tenant)
	const sqlAgente = `INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por)
		VALUES ($1, 'agente', 'Agente da equipe', $2) RETURNING id`
	conversa := inserir(t, conn, sqlAgente, tenant, usuario)
	if _, err := conn.Exec(ctx, sqlAgente, tenant, usuario); err == nil {
		t.Fatal("aceitou duas conversas do agente para a mesma pessoa")
	}
	inserir(t, conn, `INSERT INTO chat_mensagens (tenant_id, conversa_id, texto, do_agente, proposta_id)
		VALUES ($1, $2, 'Oi', true, uuidv7()) RETURNING id`, tenant, conversa)
	tarefa := inserir(t, conn, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo)
		VALUES ($1, 'Ligar', 'agente_interno', uuidv7()::text, 'm') RETURNING id`, tenant)
	pedido := inserir(t, conn, `INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id)
		VALUES ($1, $2, $3, uuidv7()) RETURNING id`, tenant, usuario, conversa)
	if _, err := conn.Exec(ctx, `INSERT INTO propostas_agente_interno (tenant_id, pedido_id, usuario_id, conversa_id,
		status, rascunho) VALUES ($1, $2, $3, $4, 'aceita', '{}')`, tenant, pedido, usuario, conversa); err == nil {
		t.Fatal("aceitou proposta aceita sem tarefa nem decidida_em")
	}

	if _, err := provedor.Down(ctx); err != nil {
		t.Fatalf("desfazer 0150: %v", err)
	}
	var conversas int
	var origem string
	if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM chat_conversas), (SELECT origem FROM tarefas WHERE id = $1)`,
		tarefa).Scan(&conversas, &origem); err != nil {
		t.Fatal(err)
	}
	if conversas != 0 || origem != "pessoa" {
		t.Fatalf("depois do Down: %d conversas, origem %q", conversas, origem)
	}
	if _, err := provedor.UpTo(ctx, 150); err != nil {
		t.Fatalf("reaplicar 0150: %v", err)
	}
}
