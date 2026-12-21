package migrations

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// A 0237: hash_linha_original vira hmac_linha_original com chave_hmac_versao = 1, sem tocar nas linhas (os gatilhos
// de imutabilidade da 0232 só barram UPDATE, DELETE e TRUNCATE); o Down não desfaz e o Up seguinte reaplica sem erro.
func TestHistorico_HMACLinhaOriginal(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 236); err != nil {
		t.Fatalf("aplicar 0236: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	foto := inserir(t, conn, sqlFotografia, tenant, strings.Repeat("4", 64))
	inserir(t, conn, sqlRegistro, tenant, foto) // ainda com hash_linha_original
	if _, err := provedor.UpTo(ctx, 237); err != nil {
		t.Fatalf("aplicar 0237: %v", err)
	}
	conferirHMAC(t, conn)

	if _, err := provedor.DownTo(ctx, 231); err != nil {
		t.Fatalf("desfazer até 0230: %v", err)
	}
	if _, err := provedor.UpTo(ctx, 237); err != nil {
		t.Fatalf("reaplicar até 0237: %v", err)
	}
	conferirHMAC(t, conn)

	if _, err := conn.Exec(ctx, `INSERT INTO registros_historicos_clickup (tenant_id, fotografia_id, id_externo, linha,
		dados, hmac_linha_original, hash_linha) VALUES ($1, $2, 'def', 2, '{}', 'nao-hex', repeat('c', 64))`, tenant, foto); err == nil {
		t.Error("hmac_linha_original fora do formato hex de 64 aceito")
	}
	if _, err := conn.Exec(ctx, `UPDATE registros_historicos_clickup SET chave_hmac_versao = 2`); err == nil ||
		!strings.Contains(err.Error(), "imutável") {
		t.Errorf("gatilho de imutabilidade depois da 0237: %v", err)
	}
}

// conferirHMAC: só a coluna nova existe, a linha de antes está intacta com a versão 1 e o CHECK veio junto.
func conferirHMAC(t *testing.T, conn *pgx.Conn) {
	t.Helper()
	var velha, nova, checks, registros, versao int
	var hmac string
	if err := conn.QueryRow(t.Context(), `SELECT
		(SELECT count(*) FROM information_schema.columns WHERE table_schema = current_schema()
			AND table_name = 'registros_historicos_clickup' AND column_name = 'hash_linha_original'),
		(SELECT count(*) FROM information_schema.columns WHERE table_schema = current_schema()
			AND table_name = 'registros_historicos_clickup' AND column_name = 'hmac_linha_original'),
		(SELECT count(*) FROM pg_constraint WHERE conrelid = 'registros_historicos_clickup'::regclass
			AND conname = 'registros_historicos_clickup_hmac_linha_original_check'),
		(SELECT count(*) FROM registros_historicos_clickup),
		r.chave_hmac_versao, r.hmac_linha_original
		FROM registros_historicos_clickup r WHERE r.id_externo = 'abc'`).
		Scan(&velha, &nova, &checks, &registros, &versao, &hmac); err != nil {
		t.Fatal(err)
	}
	if velha != 0 || nova != 1 || checks != 1 || registros != 1 || versao != 1 || hmac != strings.Repeat("b", 64) {
		t.Fatalf("velha %d nova %d check %d registros %d versão %d hmac %q", velha, nova, checks, registros, versao, hmac)
	}
}
