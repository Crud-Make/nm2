package migrations

import "testing"

// A 0138 sobe com uma importação, o mapa e uma tarefa importada; desce sem sobrar tabela (a importada vira pessoa,
// para o CHECK antigo caber) e sobe de novo.
func TestClickNMImportacoes_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 138); err != nil {
		t.Fatalf("aplicar 0138: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	importacao := inserir(t, conn, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome)
		VALUES ($1, 'clickup', '9001', 'Escritório') RETURNING id`, tenant)
	tarefa := inserir(t, conn, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo)
		VALUES ($1, 'T', 'importacao', 'abc', 'Importada do ClickUp') RETURNING id`, tenant)
	if _, err := conn.Exec(ctx, `INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
		VALUES ($1, 'clickup', 'tarefa', 'abc', $2, $3)`, tenant, tarefa, importacao); err != nil {
		t.Fatal(err)
	}

	if _, err := provedor.DownTo(ctx, 136); err != nil {
		t.Fatalf("desfazer 0138: %v", err)
	}
	var sobrou int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_tables WHERE schemaname = current_schema()
		AND tablename IN ('importacoes', 'importacoes_mapa')`).Scan(&sobrou); err != nil || sobrou != 0 {
		t.Fatalf("tabelas da 0138 depois do Down: %d (%v)", sobrou, err)
	}
	var origem string
	if err := conn.QueryRow(ctx, `SELECT origem FROM tarefas WHERE id = $1`, tarefa).Scan(&origem); err != nil || origem != "pessoa" {
		t.Fatalf("origem da importada depois do Down: %q (%v)", origem, err)
	}
	if _, err := provedor.UpTo(ctx, 138); err != nil {
		t.Fatalf("reaplicar 0138: %v", err)
	}
}
