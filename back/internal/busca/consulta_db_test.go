package busca

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Item 12: o tenant A nunca lê o B; também roda o SQL escrito à mão contra o Postgres de verdade.
func TestBuscaNaoCruzaTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	novo := func(nome string) pgtype.UUID {
		var id pgtype.UUID
		if err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
			c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5571999', $1 FROM t RETURNING tenant_id)
			INSERT INTO tarefas (tenant_id, descricao, origem) SELECT tenant_id, 'ligar para ' || $1, 'pessoa' FROM c RETURNING tenant_id`, nome).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	a, _ := novo("Zuleica Prado"), novo("Zuleica Prado")
	rs, err := (&Busca{Pool: pool}).Texto(t.Context(), a, "zuleica")
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 2 {
		t.Errorf("tenant A achou %d linhas, quer 2 (contato e tarefa, nada do B): %+v", len(rs), rs)
	}
}
