package migrations

import "testing"

// A 0235 marca o resumo já guardado como não conferido (sem_privado false), desce sem perder o resumo e sobe de novo.
func TestResumoPainelSemPrivado_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()
	if _, err := provedor.UpTo(ctx, 233); err != nil {
		t.Fatalf("aplicar até a 0233: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	painel := inserir(t, conn, `INSERT INTO visualizacoes (tenant_id, tipo, nome) VALUES ($1, 'painel', 'Painel') RETURNING id`, tenant)
	if _, err := conn.Exec(ctx, `INSERT INTO paineis_resumos (tenant_id, visualizacao_id, texto) VALUES ($1, $2, 'Antigo')`, tenant, painel); err != nil {
		t.Fatal(err)
	}
	conferir := func(passo string, colunas int) {
		t.Helper()
		var n, resumos int
		if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM information_schema.columns WHERE table_schema = current_schema()
			AND table_name = 'paineis_resumos' AND column_name = 'sem_privado'), (SELECT count(*) FROM paineis_resumos)`).Scan(&n, &resumos); err != nil {
			t.Fatal(err)
		}
		if n != colunas || resumos != 1 {
			t.Fatalf("%s: %d colunas e %d resumos, quero %d e 1", passo, n, resumos, colunas)
		}
	}
	for range 2 {
		if _, err := provedor.UpTo(ctx, 235); err != nil {
			t.Fatalf("aplicar 0235: %v", err)
		}
		conferir("Up", 1)
		var sem bool
		if err := conn.QueryRow(ctx, `SELECT sem_privado FROM paineis_resumos`).Scan(&sem); err != nil || sem {
			t.Fatalf("o resumo antigo ficou como sem privado: %v %v", sem, err)
		}
		if _, err := provedor.DownTo(ctx, 233); err != nil {
			t.Fatalf("desfazer 0235: %v", err)
		}
		conferir("Down", 0)
	}
}
