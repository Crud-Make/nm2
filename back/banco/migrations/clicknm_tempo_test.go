package migrations

import "testing"

// A 0139 sobe com um lançamento, uma estimativa e o mapa do tempo; desce sem sobrar tabela nem mapa do tempo (para o
// CHECK antigo caber) e sobe de novo.
func TestClickNMTempo_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 139); err != nil {
		t.Fatalf("aplicar 0139: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	usuario := inserir(t, conn, sqlUsuario, tenant)
	importacao := inserir(t, conn, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome)
		VALUES ($1, 'clickup', '9001', 'Escritório') RETURNING id`, tenant)
	tarefa := inserir(t, conn, `INSERT INTO tarefas (tenant_id, descricao, origem, motivo) VALUES ($1, 'T', 'pessoa', 'm') RETURNING id`, tenant)
	lancamento := inserir(t, conn, `INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg)
		VALUES ($1, $2, $3, now() - interval '1 hour', now(), 3600) RETURNING id`, tenant, tarefa, usuario)
	if _, err := conn.Exec(ctx, `INSERT INTO tarefas_estimativas (tenant_id, tarefa_id, usuario_id, minutos)
		VALUES ($1, $2, $3, 90)`, tenant, tarefa, usuario); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
		VALUES ($1, 'clickup', 'tempo', 'te1', $2, $3)`, tenant, lancamento, importacao); err != nil {
		t.Fatal(err)
	}

	if _, err := provedor.DownTo(ctx, 138); err != nil {
		t.Fatalf("desfazer 0139: %v", err)
	}
	var sobrou int
	if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM pg_tables WHERE schemaname = current_schema()
			AND tablename IN ('tempo_lancamentos', 'tarefas_estimativas'))
		+ (SELECT count(*) FROM importacoes_mapa WHERE tipo = 'tempo')`).Scan(&sobrou); err != nil || sobrou != 0 {
		t.Fatalf("o que a 0139 criou ficou depois do Down: %d (%v)", sobrou, err)
	}
	if _, err := provedor.UpTo(ctx, 139); err != nil {
		t.Fatalf("reaplicar 0139: %v", err)
	}
}
