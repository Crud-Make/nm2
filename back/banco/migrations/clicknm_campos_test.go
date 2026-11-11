package migrations

import "testing"

// A 0136 sobe com um campo, valor e voto gravados, desce sem sobrar tabela e sobe de novo.
func TestClickNMCampos_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 136); err != nil {
		t.Fatalf("aplicar 0136: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	usuario := inserir(t, conn, sqlUsuario, tenant)
	tarefa := inserir(t, conn, sqlTarefaSem, tenant)
	campo := inserir(t, conn, `INSERT INTO campos (tenant_id, nome, tipo) VALUES ($1, 'Votos', 'votacao') RETURNING id`, tenant)
	if _, err := conn.Exec(ctx, `INSERT INTO tarefas_campos_valores (tenant_id, tarefa_id, campo_id, valor)
		VALUES ($1, $2, $3, 'true')`, tenant, tarefa, campo); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO campos_votos (tenant_id, campo_id, tarefa_id, usuario_id)
		VALUES ($1, $2, $3, $4)`, tenant, campo, tarefa, usuario); err != nil {
		t.Fatal(err)
	}

	if _, err := provedor.DownTo(ctx, 135); err != nil {
		t.Fatalf("desfazer 0136: %v", err)
	}
	var sobrou int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_tables WHERE schemaname = current_schema()
		AND tablename IN ('campos', 'campos_listas', 'tarefas_campos_valores', 'campos_votos')`).Scan(&sobrou); err != nil || sobrou != 0 {
		t.Fatalf("tabelas da 0136 depois do Down: %d (%v)", sobrou, err)
	}
	if _, err := provedor.UpTo(ctx, 136); err != nil {
		t.Fatalf("reaplicar 0136: %v", err)
	}
}
