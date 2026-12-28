package drive

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

func TestDentroDasPermitidasSobePelasPastasMae(t *testing.T) {
	maes := map[string][]string{"neta": {"filha"}, "filha": {"clickup"}, "clickup": {"raiz"}, "outra": {"raiz"}, "raiz": nil}
	pai := func(_ context.Context, id string) (string, []string, error) {
		ps, ok := maes[id]
		if !ok {
			return "", nil, errors.New("sem acesso")
		}
		return id, ps, nil
	}
	permitidas := []PastaPermitida{{ID: "clickup", Nome: "ClickUp"}}
	casos := []struct {
		pasta string
		quer  error
	}{
		{"clickup", nil},
		{"neta", nil},
		{"outra", ErrForaDasPermitidas},
		{"raiz", ErrForaDasPermitidas},
	}
	for _, c := range casos {
		if err := dentroDasPermitidas(context.Background(), permitidas, pai, c.pasta); !errors.Is(err, c.quer) {
			t.Errorf("%s: erro = %v, quer %v", c.pasta, err, c.quer)
		}
	}
	if err := dentroDasPermitidas(context.Background(), nil, pai, "outra"); err != nil {
		t.Errorf("sem permitidas, qualquer pasta: %v", err)
	}
	if err := dentroDasPermitidas(context.Background(), permitidas, pai, "sumida"); err == nil || errors.Is(err, ErrForaDasPermitidas) {
		t.Errorf("falha do Drive deve vir como erro, veio %v", err)
	}
}

// Sem pasta escolhida a rodada para antes do Google: o módulo sem cliente nem cifra quebraria se seguisse.
func TestImportarSemPastaEscolhidaNaoLeODrive(t *testing.T) {
	pool := testebanco.Pool(t)
	var tenant pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('drive sem pasta') RETURNING id)
		INSERT INTO drive_contas (tenant_id, endereco, token_cifrado) SELECT id, 'a@b.c', '\x00' FROM tn RETURNING tenant_id`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	if err := (&Modulo{pool: pool}).importar(t.Context(), tenant); err != nil {
		t.Fatalf("sem pasta escolhida: %v", err)
	}
}
