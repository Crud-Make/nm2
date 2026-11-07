package migrations

import "testing"

// A 0142 sobe com um formulário publicado, um envio e uma tarefa de origem formulario; desce sem sobrar tabela (a
// tarefa vira pessoa, para o CHECK antigo caber) e sobe de novo.
func TestClickNMFormularios_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 142); err != nil {
		t.Fatalf("aplicar 0142: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	espaco := inserir(t, conn, `INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, 'Equipe', 'a') RETURNING id`, tenant)
	lista := inserir(t, conn, `INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Pedidos', 'a')
		RETURNING id`, tenant, espaco)
	formulario := inserir(t, conn, `INSERT INTO formularios (tenant_id, lista_id, nome, token, publicado_em)
		VALUES ($1, $2, 'Pedido', repeat('a', 43), now()) RETURNING id`, tenant, lista)
	tarefa := inserir(t, conn, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo, lista_id)
		VALUES ($1, 'T', 'formulario', 'envio', 'Formulário Pedido', $2) RETURNING id`, tenant, lista)
	if _, err := conn.Exec(ctx, `INSERT INTO formularios_envios (tenant_id, formulario_id, tarefa_id, ip_hash)
		VALUES ($1, $2, $3, decode(repeat('ab', 32), 'hex'))`, tenant, formulario, tarefa); err != nil {
		t.Fatal(err)
	}

	if _, err := provedor.DownTo(ctx, 141); err != nil {
		t.Fatalf("desfazer 0142: %v", err)
	}
	var sobrou int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_tables WHERE schemaname = current_schema()
		AND tablename IN ('formularios', 'formularios_envios')`).Scan(&sobrou); err != nil || sobrou != 0 {
		t.Fatalf("tabelas da 0142 depois do Down: %d (%v)", sobrou, err)
	}
	var origem string
	if err := conn.QueryRow(ctx, `SELECT origem FROM tarefas WHERE id = $1`, tarefa).Scan(&origem); err != nil || origem != "pessoa" {
		t.Fatalf("origem da tarefa de formulário depois do Down: %q (%v)", origem, err)
	}
	if _, err := provedor.UpTo(ctx, 142); err != nil {
		t.Fatalf("reaplicar 0142: %v", err)
	}
}
