package migrations

import "testing"

// A 0137 sobe com uma visualização e um limite gravados, desce sem sobrar tabela nem coluna e sobe de novo.
func TestClickNMVisualizacoes_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 137); err != nil {
		t.Fatalf("aplicar 0137: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	usuario := inserir(t, conn, sqlUsuario, tenant)
	if _, err := conn.Exec(ctx, `INSERT INTO visualizacoes (tenant_id, tipo, nome, minhas, criada_por)
		VALUES ($1, 'lista', 'Minhas tarefas', true, $2)`, tenant, usuario); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `UPDATE status_tarefa SET limite_andamento = 3 WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}

	if _, err := provedor.DownTo(ctx, 136); err != nil {
		t.Fatalf("desfazer 0137: %v", err)
	}
	var sobrou int
	if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM pg_tables WHERE schemaname = current_schema()
			AND tablename = 'visualizacoes')
		+ (SELECT count(*) FROM information_schema.columns WHERE table_schema = current_schema()
			AND table_name = 'status_tarefa' AND column_name = 'limite_andamento')`).Scan(&sobrou); err != nil || sobrou != 0 {
		t.Fatalf("o que a 0137 criou ficou depois do Down: %d (%v)", sobrou, err)
	}
	if _, err := provedor.UpTo(ctx, 137); err != nil {
		t.Fatalf("reaplicar 0137: %v", err)
	}
}
