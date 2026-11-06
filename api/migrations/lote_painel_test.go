package migrations

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	sqlUsuario = `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
                  VALUES ($1, uuidv7()::text || '@x.com', 'u', 'admin', 'h') RETURNING id`
	sqlMinuta = `INSERT INTO minutas (tenant_id, contato_id, titulo, chave_idempotencia, criada_por)
                 VALUES ($1, $2, 'M', uuidv7(), $3) RETURNING id`
	sqlExportada = `INSERT INTO eventos (tenant_id, nome, chave, criado_em) VALUES ($1, 'minuta.exportada.v1', $2, $3)
                    RETURNING id`
)

type exportadaEsperada map[string]*time.Time // minuta -> exportada_em (nil: nunca exportada)

// semearExportadas monta, na versão 133, minutas com e sem o evento minuta.exportada.v1, um evento de outro escritório
// com a chave de uma minuta de A e um evento com chave fora do formato.
func semearExportadas(t *testing.T, conn *pgx.Conn) exportadaEsperada {
	t.Helper()
	tA, tB := inserir(t, conn, sqlTenant), inserir(t, conn, sqlTenant)
	usuario := inserir(t, conn, sqlUsuario, tA)
	contato := inserir(t, conn, sqlContato, tA, "whatsapp", "5511")
	duas := inserir(t, conn, sqlMinuta, tA, contato, usuario)
	nunca := inserir(t, conn, sqlMinuta, tA, contato, usuario)
	primeira := time.Date(2026, 10, 2, 12, 0, 0, 0, time.UTC)
	inserir(t, conn, sqlExportada, tA, duas+":v2", primeira.Add(time.Hour))
	inserir(t, conn, sqlExportada, tA, duas+":v1", primeira)
	inserir(t, conn, sqlExportada, tB, nunca+":v1", primeira)
	inserir(t, conn, sqlExportada, tA, "lixo", primeira)
	return exportadaEsperada{duas: &primeira, nunca: nil}
}

func conferirExportadas(t *testing.T, conn *pgx.Conn, esperado exportadaEsperada) {
	t.Helper()
	for minuta, quer := range esperado {
		var tem *time.Time
		if err := conn.QueryRow(t.Context(), "SELECT exportada_em FROM minutas WHERE id = $1", minuta).Scan(&tem); err != nil {
			t.Fatal(err)
		}
		if (tem == nil) != (quer == nil) || (tem != nil && !tem.Equal(*quer)) {
			t.Errorf("minuta %s: exportada_em %v, queria %v", minuta, tem, quer)
		}
	}
}

// semearTiposNovos grava, já na 0134, uma planilha, um lote de mala direta e um de análise com a minuta dele: o Down
// precisa passar por cima deles.
func semearTiposNovos(t *testing.T, conn *pgx.Conn) {
	t.Helper()
	_, err := conn.Exec(t.Context(), `WITH u AS (SELECT tenant_id, id FROM usuarios LIMIT 1),
		c AS (SELECT id FROM contatos WHERE tenant_id = (SELECT tenant_id FROM u) LIMIT 1),
		p AS (INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por, estado, planilha)
			SELECT tenant_id, 'planilha', 'p.csv', 'text/csv', 1, 's', id, 'pronto', '{}' FROM u RETURNING tenant_id, id, criado_por),
		mala AS (INSERT INTO lotes_minuta (tenant_id, tipo, titulo, contato_ids, colunas, planilha_id, linhas, estado,
				chave_idempotencia, criado_por)
			SELECT tenant_id, 'mala_direta', 'M', '{}', '{nome}', id, '[]', 'concluido', uuidv7(), criado_por FROM p),
		analise AS (INSERT INTO lotes_minuta (tenant_id, tipo, titulo, contato_ids, colunas, estado, chave_idempotencia, criado_por)
			SELECT u.tenant_id, 'analise', 'A', ARRAY[c.id, c.id], '{risco}', 'gerando', uuidv7(), u.id FROM u, c
			RETURNING tenant_id, id, criado_por, contato_ids[1] AS contato)
		INSERT INTO minutas (tenant_id, contato_id, titulo, chave_idempotencia, criada_por, lote_id, modo)
		SELECT tenant_id, contato, 'A', uuidv7(), criado_por, id, 'analise' FROM analise`)
	if err != nil {
		t.Fatalf("semear tipos novos: %v", err)
	}
}

func TestLotePainel_BackfillExportadaEDown(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 133); err != nil {
		t.Fatalf("migrar até a 0133: %v", err)
	}
	esperado := semearExportadas(t, conn)
	if _, err := provedor.UpTo(ctx, 134); err != nil {
		t.Fatalf("aplicar 0134: %v", err)
	}
	conferirExportadas(t, conn, esperado)
	semearTiposNovos(t, conn)

	if _, err := provedor.DownTo(ctx, 133); err != nil {
		t.Fatalf("desfazer 0134: %v", err)
	}
	var colunas int
	err := conn.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
		WHERE table_schema = current_schema() AND column_name IN ('exportada_em', 'valores_colunas', 'planilha', 'planilha_id')`).Scan(&colunas)
	if err != nil || colunas != 0 {
		t.Fatalf("o Down tira as colunas: %d %v", colunas, err)
	}
	if _, err := provedor.UpTo(ctx, 134); err != nil {
		t.Fatalf("reaplicar 0134: %v", err)
	}
	conferirExportadas(t, conn, esperado)
}
