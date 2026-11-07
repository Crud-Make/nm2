package migrations

import "testing"

// A 0144 sobe com pasta, meta, dono, alvos, tarefa escolhida, histórico e o mapa das metas; desce sem sobrar tabela nem
// mapa das metas (para o CHECK antigo caber) e sobe de novo.
func TestClickNMMetas_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 144); err != nil {
		t.Fatalf("aplicar 0144: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	usuario := inserir(t, conn, sqlUsuario, tenant)
	importacao := inserir(t, conn, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome)
		VALUES ($1, 'clickup', '9001', 'Escritório') RETURNING id`, tenant)
	tarefa := inserir(t, conn, `INSERT INTO tarefas (tenant_id, descricao, origem, motivo) VALUES ($1, 'T', 'pessoa', 'm') RETURNING id`, tenant)
	pasta := inserir(t, conn, `INSERT INTO metas_pastas (tenant_id, nome, ordem) VALUES ($1, 'Q1', 0) RETURNING id`, tenant)
	meta := inserir(t, conn, `INSERT INTO metas (tenant_id, numero, pasta_id, nome, criado_por)
		VALUES ($1, 1, $2, 'Crescer', $3) RETURNING id`, tenant, pasta, usuario)
	numero := inserir(t, conn, `INSERT INTO metas_alvos (tenant_id, meta_id, nome, tipo, ordem, inicio, alvo, atual)
		VALUES ($1, $2, 'Clientes', 'numero', 0, 0, 10, 2) RETURNING id`, tenant, meta)
	tarefas := inserir(t, conn, `INSERT INTO metas_alvos (tenant_id, meta_id, nome, tipo, ordem)
		VALUES ($1, $2, 'Entregas', 'tarefas', 1) RETURNING id`, tenant, meta)
	for _, c := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO metas_contador (tenant_id, ultimo) VALUES ($1, 1)`, []any{tenant}},
		{`INSERT INTO metas_donos (tenant_id, meta_id, usuario_id) VALUES ($1, $2, $3)`, []any{tenant, meta, usuario}},
		{`INSERT INTO metas_alvos_tarefas (tenant_id, alvo_id, tarefa_id) VALUES ($1, $2, $3)`, []any{tenant, tarefas, tarefa}},
		{`INSERT INTO metas_alvos_historico (tenant_id, alvo_id, atual, usuario_id) VALUES ($1, $2, 2, $3)`,
			[]any{tenant, numero, usuario}},
		{`INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
			VALUES ($1, 'clickup', 'meta', 'g1', $2, $5), ($1, 'clickup', 'meta_alvo', 'k1', $3, $5),
			       ($1, 'clickup', 'meta_pasta', 'f1', $4, $5)`, []any{tenant, meta, numero, pasta, importacao}},
	} {
		if _, err := conn.Exec(ctx, c.sql, c.args...); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := provedor.DownTo(ctx, 143); err != nil {
		t.Fatalf("desfazer 0144: %v", err)
	}
	var sobrou int
	if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM pg_tables WHERE schemaname = current_schema()
			AND tablename LIKE 'metas\_%' AND tablename <> 'metas_financeiras')
		+ (SELECT count(*) FROM pg_tables WHERE schemaname = current_schema() AND tablename = 'metas')
		+ (SELECT count(*) FROM importacoes_mapa WHERE tipo IN ('meta_pasta', 'meta', 'meta_alvo'))`).Scan(&sobrou); err != nil || sobrou != 0 {
		t.Fatalf("o que a 0144 criou ficou depois do Down: %d (%v)", sobrou, err)
	}
	if _, err := provedor.UpTo(ctx, 144); err != nil {
		t.Fatalf("reaplicar 0144: %v", err)
	}
}
