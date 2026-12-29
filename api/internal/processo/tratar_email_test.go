package processo

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// O aviso vai ao advogado ativo do cliente do mesmo escritório, senão ao admin; CNJ de fora só abre pendência com cliente.
func TestTratarEmail_ResponsavelEPendencia(t *testing.T) {
	pool := testebanco.Pool(t)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	m := New(pool, nil, nil)
	m.LigarFila(fila)
	e, outro := novoEscritorioDeTeste(t, pool), novoEscritorioDeTeste(t, pool)
	admin := novoUsuario(t, pool, e.tenant)
	const noSistema, deFora = "00012347120248260100", "50012341720234047100"
	if _, err := pool.Exec(t.Context(), `UPDATE processos SET numero_cnj = $3 WHERE tenant_id = $1 AND id = $2`, e.tenant, e.processo, noSistema); err != nil {
		t.Fatal(err)
	}
	cliente := func(x escritorioDeTeste) (id pgtype.UUID) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), `INSERT INTO clientes (tenant_id, nome, advogado_id) VALUES ($1, 'Ana', $2) RETURNING id`,
			x.tenant, x.usuario).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	for nome, c := range map[string]struct {
		cliente, quer pgtype.UUID
		pendencias    int
	}{
		"advogado do cliente":         {cliente(e), e.usuario, 1},
		"sem cliente":                 {pgtype.UUID{}, admin, 0},
		"cliente de outro escritório": {cliente(outro), admin, 1},
	} {
		var avisado pgtype.UUID
		var pendencias []string
		m.TratarEmail(t.Context(), e.tenant, admin, c.cliente, microsoft.Email{ID: nome, Assunto: nome, Texto: noSistema + " e " + deFora, RecebidoEm: time.Now()},
			PortasDoEmail{
				RegistrarAcao: func(_ context.Context, _, responsavel, _ pgtype.UUID, _, _ string) error {
					avisado = responsavel
					return nil
				},
				AbrirPendencia: func(_ context.Context, _, _ pgtype.UUID, texto string) error {
					pendencias = append(pendencias, texto)
					return nil
				},
			})
		if avisado != c.quer || len(pendencias) != c.pendencias {
			t.Errorf("%s: avisado %v, quer %v; pendências %v", nome, avisado, c.quer, pendencias)
		}
	}
}
