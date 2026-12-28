package migrations

import "testing"

// A 0234 sobe com uma importação que falhou no meio (que passa a segurar o marco), limita os espaços a 100, desce sem o
// tipo espaco_membro no mapa e sobe de novo.
func TestImportacoesPorEspaco_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 233); err != nil {
		t.Fatalf("aplicar até a 0233: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	importacao := inserir(t, conn, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, estado, cursor)
		VALUES ($1, 'clickup', '9001', 'Escritório', 'falhou', '{"fase":"tarefas"}') RETURNING id`, tenant)
	if _, err := provedor.UpTo(ctx, 234); err != nil {
		t.Fatalf("aplicar 0234: %v", err)
	}
	var certo bool
	if err := conn.QueryRow(ctx, `SELECT espaco_ids = '{}' AND sincronizada_ate IS NULL AND cursor = '{"fase":"tarefas","impede":true}'
		FROM importacoes WHERE id = $1`, importacao).Scan(&certo); err != nil || !certo {
		t.Fatalf("importação antiga depois da 0234: %v (%v)", certo, err)
	}
	if _, err := conn.Exec(ctx, `UPDATE importacoes SET espaco_ids = array_fill('1'::text, ARRAY[101]) WHERE id = $1`, importacao); err == nil {
		t.Fatal("101 espaços passaram no CHECK")
	}
	if _, err := conn.Exec(ctx, `INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
		VALUES ($1, 'clickup', 'espaco_membro', '7001:u', $2, $2)`, tenant, importacao); err != nil {
		t.Fatal(err)
	}
	if _, err := provedor.DownTo(ctx, 233); err != nil {
		t.Fatalf("desfazer 0234: %v", err)
	}
	if _, err := provedor.UpTo(ctx, 234); err != nil {
		t.Fatalf("reaplicar 0234: %v", err)
	}
}
