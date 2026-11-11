package migrations

import "testing"

// A 0146 sobe aceitando calendário, Gantt e tabela (e barrando um tipo inválido), desce apagando só essas (painel e
// lista ficam; o CHECK antigo volta) e sobe de novo.
func TestClickNMVisualizacoesD2_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 146); err != nil {
		t.Fatalf("aplicar 0146: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	for _, tipo := range []string{"lista", "painel", "calendario", "gantt", "tabela"} {
		if _, err := conn.Exec(ctx, `INSERT INTO visualizacoes (tenant_id, tipo, nome) VALUES ($1, $2, $2)`,
			tenant, tipo); err != nil {
			t.Fatalf("inserir %s: %v", tipo, err)
		}
	}
	if _, err := conn.Exec(ctx, `INSERT INTO visualizacoes (tenant_id, tipo, nome) VALUES ($1, 'mapa', 'X')`,
		tenant); err == nil {
		t.Fatal("o CHECK aceitou um tipo inválido")
	}

	if _, err := provedor.Down(ctx); err != nil {
		t.Fatalf("desfazer 0146: %v", err)
	}
	var novas, antigas int
	if err := conn.QueryRow(ctx, `SELECT count(*) FILTER (WHERE tipo IN ('calendario', 'gantt', 'tabela')),
		count(*) FILTER (WHERE tipo IN ('lista', 'painel')) FROM visualizacoes`).Scan(&novas, &antigas); err != nil {
		t.Fatal(err)
	}
	if novas != 0 || antigas != 2 {
		t.Fatalf("depois do Down: %d novas, %d antigas", novas, antigas)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO visualizacoes (tenant_id, tipo, nome) VALUES ($1, 'gantt', 'X')`,
		tenant); err == nil {
		t.Fatal("o CHECK antigo aceitou gantt depois do Down")
	}
	if _, err := provedor.UpTo(ctx, 146); err != nil {
		t.Fatalf("reaplicar 0146: %v", err)
	}
}
