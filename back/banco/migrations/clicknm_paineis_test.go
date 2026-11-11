package migrations

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

// A 0143 sobe com um painel e o resumo dele, desce apagando os dois, o índice do período do tempo (o CHECK antigo
// volta) e sobe de novo.
func TestClickNMPaineis_UpDownUp(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 143); err != nil {
		t.Fatalf("aplicar 0143: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	usuario := inserir(t, conn, sqlUsuario, tenant)
	painel := inserir(t, conn, `INSERT INTO visualizacoes (tenant_id, tipo, nome) VALUES ($1, 'painel', 'Painel') RETURNING id`, tenant)
	inserir(t, conn, `INSERT INTO visualizacoes (tenant_id, tipo, nome) VALUES ($1, 'lista', 'Lista') RETURNING id`, tenant)
	if _, err := conn.Exec(ctx, `INSERT INTO paineis_resumos (tenant_id, visualizacao_id, texto, gerado_por)
		VALUES ($1, $2, 'Resumo', $3)`, tenant, painel, usuario); err != nil {
		t.Fatal(err)
	}

	if n := indicesDoInicio(t, conn); n != 1 {
		t.Fatalf("depois do Up: %d índices (tenant_id, inicio) em tempo_lancamentos", n)
	}
	if _, err := provedor.DownTo(ctx, 141); err != nil {
		t.Fatalf("desfazer 0143: %v", err)
	}
	if n := indicesDoInicio(t, conn); n != 0 {
		t.Fatalf("depois do Down: %d índices (tenant_id, inicio) em tempo_lancamentos", n)
	}
	var tabela, paineis, listas int
	if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM pg_tables WHERE schemaname = current_schema()
			AND tablename = 'paineis_resumos'),
		(SELECT count(*) FROM visualizacoes WHERE tipo = 'painel'),
		(SELECT count(*) FROM visualizacoes WHERE tipo = 'lista')`).Scan(&tabela, &paineis, &listas); err != nil {
		t.Fatal(err)
	}
	if tabela != 0 || paineis != 0 || listas != 1 {
		t.Fatalf("depois do Down: tabela %d, painéis %d, listas %d", tabela, paineis, listas)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO visualizacoes (tenant_id, tipo, nome) VALUES ($1, 'painel', 'X')`, tenant); err == nil {
		t.Fatal("o CHECK antigo aceitou painel depois do Down")
	}
	if _, err := provedor.UpTo(ctx, 143); err != nil {
		t.Fatalf("reaplicar 0143: %v", err)
	}
}

// indicesDoInicio conta os índices de tempo_lancamentos exatamente em (tenant_id, inicio).
func indicesDoInicio(t *testing.T, conn *pgx.Conn) int {
	t.Helper()
	var n int
	if err := conn.QueryRow(t.Context(), `SELECT count(*) FROM pg_indexes WHERE schemaname = current_schema()
		AND tablename = 'tempo_lancamentos' AND indexdef LIKE '%(tenant_id, inicio)'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
