package agente

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 036, item 24: o parecer lê o cadastro publicado do Atendimento; sem agente, vazio; o do outro escritório não vaza.
func TestCadastroDoAtendimento(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := func() pgtype.UUID {
		var id pgtype.UUID
		if err := pool.QueryRow(t.Context(), "INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id").Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	comAgente, semAgente := tenant(), tenant()
	n := Nicho{Atendimento: "Advocacia previdenciária no interior da Bahia"}
	if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error { return GarantirPapeis(t.Context(), tx, comAgente, n) }); err != nil {
		t.Fatal(err)
	}
	if c, err := CadastroDoAtendimento(t.Context(), pool, comAgente); err != nil || c != n.Atendimento {
		t.Errorf("com agente = %q %v, quero %q", c, err, n.Atendimento)
	}
	if c, err := CadastroDoAtendimento(t.Context(), pool, semAgente); err != nil || c != "" {
		t.Errorf("sem agente (e o do outro escritório não vaza) = %q %v, quero vazio", c, err)
	}
}
