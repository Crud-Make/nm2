package migrations

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

const (
	sqlFotografia = `INSERT INTO fotografias_historicas (tenant_id, fonte, entidade, nome_arquivo, md5, sha256,
		tamanho_bytes, linhas, ids_distintos, caminho_original)
		VALUES ($1, 'clickup', 'tarefa', 'base.jsonl', repeat('a', 32), $2, 10, 1, 1, 'x') RETURNING id`
	sqlRegistro = `INSERT INTO registros_historicos_clickup (tenant_id, fotografia_id, id_externo, linha, dados,
		hash_linha_original, hash_linha, responsaveis)
		VALUES ($1, $2, 'abc', 1, '{}', repeat('b', 64), repeat('c', 64), '{}') RETURNING id_externo`
	sqlPermissao = `INSERT INTO permissoes_registros_historicos (tenant_id, fotografia_id, id_externo)
		VALUES ($1, $2, 'abc') RETURNING id_externo`
)

// A 0231 e a 0232 (decisão 034): o registro histórico recusa UPDATE, DELETE e TRUNCATE; o Down não apaga nada e o
// Up seguinte reaplica sem erro, com as linhas intactas.
func TestHistorico_ImutavelEDownNaoApaga(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 232); err != nil {
		t.Fatalf("aplicar 0232: %v", err)
	}
	tenant := inserir(t, conn, sqlTenant)
	foto := inserir(t, conn, sqlFotografia, tenant, strings.Repeat("1", 64))
	inserir(t, conn, sqlRegistro, tenant, foto)
	inserir(t, conn, sqlPermissao, tenant, foto)

	for _, sql := range []string{
		`UPDATE registros_historicos_clickup SET titulo = 'outro'`,
		`DELETE FROM registros_historicos_clickup`,
		`TRUNCATE registros_historicos_clickup CASCADE`,
	} {
		if _, err := conn.Exec(ctx, sql); err == nil || !strings.Contains(err.Error(), "imutável") {
			t.Errorf("%s: esperava recusa, veio %v", sql, err)
		}
	}

	if _, err := provedor.DownTo(ctx, 230); err != nil {
		t.Fatalf("desfazer até 0230: %v", err)
	}
	if _, err := provedor.UpTo(ctx, 232); err != nil {
		t.Fatalf("reaplicar 0232: %v", err)
	}
	var registros, permissoes int
	var resp []string
	if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM registros_historicos_clickup),
		(SELECT count(*) FROM permissoes_registros_historicos), responsaveis
		FROM registros_historicos_clickup WHERE hash_linha = repeat('c', 64)`).
		Scan(&registros, &permissoes, &resp); err != nil {
		t.Fatal(err)
	}
	if registros != 1 || permissoes != 1 || resp == nil || len(resp) != 0 {
		t.Fatalf("depois do Down/Up: registros %d, permissões %d, responsáveis %v (lista vazia ≠ nulo)",
			registros, permissoes, resp)
	}
	if _, err := conn.Exec(ctx, `UPDATE registros_historicos_clickup SET titulo = 'outro'`); err == nil {
		t.Fatal("gatilho sumiu depois do Down/Up")
	}
}

// Isolamento de tenant nas FKs compostas e nas chaves únicas da 0231/0232.
func TestHistorico_IsolamentoDeTenant(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 232); err != nil {
		t.Fatalf("aplicar 0232: %v", err)
	}
	a, b := inserir(t, conn, sqlTenant), inserir(t, conn, sqlTenant)
	sha := strings.Repeat("2", 64)
	fotoA := inserir(t, conn, sqlFotografia, a, sha)
	inserir(t, conn, sqlFotografia, b, sha) // o mesmo arquivo em outro escritório é outra fotografia

	recusa(t, conn, "mesmo sha256 duas vezes no tenant", sqlFotografia, a, sha)
	recusa(t, conn, "registro com fotografia de outro tenant", sqlRegistro, b, fotoA)
	inserir(t, conn, sqlRegistro, a, fotoA)
	recusa(t, conn, "permissão com registro de outro tenant", sqlPermissao, b, fotoA)

	outra := inserir(t, conn, sqlFotografia, a, strings.Repeat("3", 64))
	if _, err := conn.Exec(ctx, `UPDATE fotografias_historicas SET estado = 'validada', referencia = true
		WHERE id IN ($1, $2)`, fotoA, outra); err == nil {
		t.Fatal("duas referências para o mesmo (tenant, fonte, entidade)")
	}
	if _, err := conn.Exec(ctx, `UPDATE fotografias_historicas SET referencia = true WHERE id = $1`, fotoA); err == nil {
		t.Fatal("referência sem estar validada")
	}
}

func recusa(t *testing.T, conn *pgx.Conn, caso, sql string, args ...any) {
	t.Helper()
	var id string
	if err := conn.QueryRow(t.Context(), sql, args...).Scan(&id); err == nil {
		t.Errorf("%s: esperava recusa", caso)
	}
}
