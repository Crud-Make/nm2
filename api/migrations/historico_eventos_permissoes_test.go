package migrations

import (
	"strings"
	"testing"
)

const sqlEventoPermissao = `INSERT INTO eventos_permissoes_historicas (tenant_id, fotografia_id, id_externo, origem, antes,
	depois, versao_permissoes, usuario_id) VALUES ($1, $2, 'abc', 'validacao_lote', NULL, '{"aRevisar": false}', 1, uuidv7())
	RETURNING id`

// A 0237 (spec 094, Fase 2 complementar; decisão 034): o evento de permissão recusa UPDATE, DELETE e TRUNCATE, confere
// origem e retrato, aponta só para registro do mesmo tenant, e o Down não apaga nada.
func TestEventosPermissoesHistoricas_ImutavelEDownNaoApaga(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 237); err != nil {
		t.Fatalf("aplicar 0237: %v", err)
	}
	tenant, outro := inserir(t, conn, sqlTenant), inserir(t, conn, sqlTenant)
	foto := inserir(t, conn, sqlFotografia, tenant, strings.Repeat("7", 64))
	// depois da 0236 a coluna do hash da linha original é o HMAC
	inserir(t, conn, strings.Replace(sqlRegistro, "hash_linha_original", "hmac_linha_original", 1), tenant, foto)
	inserir(t, conn, sqlEventoPermissao, tenant, foto)

	recusa(t, conn, "origem fora da lista", strings.Replace(sqlEventoPermissao, "'validacao_lote'", "'manual'", 1), tenant, foto)
	recusa(t, conn, "depois nulo", strings.Replace(sqlEventoPermissao, `'{"aRevisar": false}'`, "NULL", 1), tenant, foto)
	recusa(t, conn, "versão zero", strings.Replace(sqlEventoPermissao, ", 1, uuidv7()", ", 0, uuidv7()", 1), tenant, foto)
	recusa(t, conn, "registro de outro tenant", sqlEventoPermissao, outro, foto)

	for _, sql := range []string{
		`UPDATE eventos_permissoes_historicas SET origem = 'revisao_liberar'`,
		`DELETE FROM eventos_permissoes_historicas`,
		`TRUNCATE eventos_permissoes_historicas`,
	} {
		if _, err := conn.Exec(ctx, sql); err == nil || !strings.Contains(err.Error(), "imutável") {
			t.Errorf("%s: esperava recusa, veio %v", sql, err)
		}
	}

	if _, err := provedor.DownTo(ctx, 235); err != nil {
		t.Fatalf("desfazer 0237: %v", err)
	}
	if _, err := provedor.UpTo(ctx, 237); err != nil {
		t.Fatalf("reaplicar 0237: %v", err)
	}
	var n int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM eventos_permissoes_historicas`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("depois do Down/Up: %d eventos (%v), queria 1", n, err)
	}
	if _, err := conn.Exec(ctx, `DELETE FROM eventos_permissoes_historicas`); err == nil {
		t.Fatal("gatilho sumiu depois do Down/Up")
	}
}
