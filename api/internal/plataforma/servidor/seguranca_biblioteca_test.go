package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Biblioteca do MinutoNM do B (spec 056, item 21): editar, apagar e compartilhar pasta e item do B dão 404 sem tocar neles.
func init() {
	fabricas["/v1/biblioteca/pastas/{id}"] = pastaBibliotecaDoB
	fabricas["/v1/biblioteca/pastas/{id}/compartilhamentos"] = pastaBibliotecaDoB
	fabricas["/v1/biblioteca/itens/{id}"] = itemBibliotecaDoB
	fabricas["/v1/biblioteca/itens/{id}/compartilhamentos"] = itemBibliotecaDoB
}

// pastaBibliotecaDoB grava num escritório novo uma pasta do advogado do B e devolve a pasta.
func pastaBibliotecaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.com', 'B', 'admin', 'h' FROM tn RETURNING tenant_id, id)
		INSERT INTO biblioteca_pastas (tenant_id, dono_id, nome, chave_idempotencia)
		SELECT tenant_id, id, 'Pasta do B', uuidv7() FROM us RETURNING id`)
}

// itemBibliotecaDoB grava num escritório novo uma pasta com um artigo de lei e devolve o item.
func itemBibliotecaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.com', 'B', 'admin', 'h' FROM tn RETURNING tenant_id, id),
		pa AS (INSERT INTO biblioteca_pastas (tenant_id, dono_id, nome, chave_idempotencia)
			SELECT tenant_id, id, 'Pasta do B', uuidv7() FROM us RETURNING tenant_id, id, dono_id)
		INSERT INTO biblioteca_itens (tenant_id, pasta_id, tipo, nome, norma, numero, dono_id, chave_idempotencia)
		SELECT tenant_id, id, 'legislacao', 'Art. 186 do B', 'CC', 'Art. 186', dono_id, uuidv7() FROM pa RETURNING id`)
}
