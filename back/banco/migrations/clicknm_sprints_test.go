package migrations

import "testing"

// A 0145 sobe com uma sprint e a config, os CHECKs barram sprint pela metade, datas invertidas e duas atuais na pasta;
// desce deixando a sprint como lista comum e sobe de novo.
func TestClickNMSprints_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 145); err != nil {
		t.Fatalf("aplicar 0145: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	espaco := inserir(t, conn, `INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, 'Equipe', 'a') RETURNING id`, tenant)
	pasta := inserir(t, conn, `INSERT INTO pastas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Sprints', 'a')
		RETURNING id`, tenant, espaco)
	if _, err := conn.Exec(ctx, `INSERT INTO sprints_config (tenant_id, pasta_id, espaco_id) VALUES ($1, $2, $3)`,
		tenant, pasta, espaco); err != nil {
		t.Fatal(err)
	}
	const sprint = `INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, ordem, sprint_numero, sprint_inicio,
		sprint_fim, sprint_estado) VALUES ($1, $2, $3, 'S', 'a', $4, $5::date, $6::date, $7)`
	if _, err := conn.Exec(ctx, sprint, tenant, espaco, pasta, 1, "2026-11-02", "2026-11-15", "atual"); err != nil {
		t.Fatalf("sprint válida: %v", err)
	}
	barrados := []struct {
		nome string
		sql  string
		args []any
	}{
		{"fim antes do início", sprint, []any{tenant, espaco, pasta, 2, "2026-11-20", "2026-11-16", "futura"}},
		{"segunda atual", sprint, []any{tenant, espaco, pasta, 2, "2026-11-16", "2026-11-29", "atual"}},
		{"número repetido", sprint, []any{tenant, espaco, pasta, 1, "2026-11-16", "2026-11-29", "futura"}},
		{"pela metade", `INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, ordem, sprint_numero)
			VALUES ($1, $2, $3, 'S', 'a', 3)`, []any{tenant, espaco, pasta}},
		{"sem pasta", `INSERT INTO listas (tenant_id, espaco_id, nome, ordem, sprint_numero, sprint_inicio, sprint_fim,
			sprint_estado) VALUES ($1, $2, 'S', 'a', 1, '2026-11-02', '2026-11-15', 'futura')`, []any{tenant, espaco}},
		{"previsão em lista comum", `INSERT INTO listas (tenant_id, espaco_id, nome, ordem, previsao_travada,
			previsao_travada_em) VALUES ($1, $2, 'L', 'a', 10, now())`, []any{tenant, espaco}},
		{"previsão sem a hora", `INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, ordem, sprint_numero,
			sprint_inicio, sprint_fim, sprint_estado, previsao_travada) VALUES ($1, $2, $3, 'S', 'a', 4, '2026-11-02',
			'2026-11-15', 'futura', 10)`, []any{tenant, espaco, pasta}},
		{"segunda config no espaço", `INSERT INTO sprints_config (tenant_id, pasta_id, espaco_id)
			SELECT $1, id, $2 FROM pastas WHERE tenant_id = $1 AND id <> $3`, []any{tenant, espaco, pasta}},
	}
	inserir(t, conn, `INSERT INTO pastas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Outra', 'b') RETURNING id`,
		tenant, espaco)
	for _, b := range barrados {
		if _, err := conn.Exec(ctx, b.sql, b.args...); err == nil {
			t.Errorf("%s: o banco aceitou", b.nome)
		}
	}

	if _, err := provedor.DownTo(ctx, 144); err != nil {
		t.Fatalf("desfazer 0145: %v", err)
	}
	var config, colunas, listas int
	if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM pg_tables WHERE schemaname = current_schema()
			AND tablename = 'sprints_config'),
		(SELECT count(*) FROM information_schema.columns WHERE table_schema = current_schema()
			AND table_name = 'listas' AND (column_name LIKE 'sprint%' OR column_name LIKE 'previsao%')),
		(SELECT count(*) FROM listas WHERE pasta_id = $1)`, pasta).Scan(&config, &colunas, &listas); err != nil {
		t.Fatal(err)
	}
	if config != 0 || colunas != 0 || listas != 1 {
		t.Fatalf("depois do Down: config %d, colunas %d, listas %d", config, colunas, listas)
	}
	if _, err := provedor.UpTo(ctx, 145); err != nil {
		t.Fatalf("reaplicar 0145: %v", err)
	}
}
