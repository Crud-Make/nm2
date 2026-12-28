package contato

import (
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 011, item 4a: o mesmo celular com e sem o 9 é um contato só.

func garantir(t *testing.T, pool *pgxpool.Pool, c Dados) (pgtype.UUID, error) {
	t.Helper()
	var id pgtype.UUID
	err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) (err error) {
		id, err = Garantir(t.Context(), tx, c)
		return err
	})
	return id, err
}

func numerosDoTenant(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) map[string]pgtype.UUID {
	t.Helper()
	linhas, err := pool.Query(t.Context(), `SELECT id_externo, id FROM contatos WHERE tenant_id = $1`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	achados := map[string]pgtype.UUID{}
	var numero string
	var id pgtype.UUID
	if _, err := pgx.ForEachRow(linhas, []any{&numero, &id}, func() error { achados[numero] = id; return nil }); err != nil {
		t.Fatal(err)
	}
	return achados
}

func TestGarantir_ComESemONove(t *testing.T) {
	const com, sem = "5571987654321", "557187654321"
	casos := []struct {
		nome, primeiro, depois string
		daMeta                 bool
		canal                  string
		quero                  []string // os números guardados no fim
	}{
		{"formulário depois da Meta acha e não troca o número", sem, com, false, "whatsapp", []string{sem}},
		{"a Meta depois do formulário acha e guarda o número dela", com, sem, true, "whatsapp", []string{sem}},
		{"a Meta com o 9 também vale", sem, com, true, "whatsapp", []string{com}},
		{"fixo não ganha 9", "557132345678", "5571932345678", true, "whatsapp", []string{"557132345678", "5571932345678"}},
		{"número de fora do Brasil fica como está", "541187654321", "5411987654321", true, "whatsapp", []string{"541187654321", "5411987654321"}},
		{"outro canal não é telefone", com, sem, true, "instagram", []string{com, sem}},
	}
	pool := testebanco.Pool(t)
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			tenant := tenantDeTeste(t, pool)
			um, err := garantir(t, pool, Dados{TenantID: tenant, Canal: c.canal, IDExterno: c.primeiro, Nome: "Ana"})
			if err != nil {
				t.Fatal(err)
			}
			dois, err := garantir(t, pool, Dados{TenantID: tenant, Canal: c.canal, IDExterno: c.depois, DaMeta: c.daMeta})
			if err != nil {
				t.Fatal(err)
			}
			if (um == dois) != (len(c.quero) == 1) {
				t.Errorf("mesmo contato = %v, quero %v", um == dois, len(c.quero) == 1)
			}
			guardados := numerosDoTenant(t, pool, tenant)
			for _, n := range c.quero {
				if !guardados[n].Valid || len(guardados) != len(c.quero) {
					t.Errorf("números guardados = %v, quero %v", guardados, c.quero)
				}
			}
		})
	}
}

// Os dois contatos que já existiam ficam: cada forma acha o seu, e o do outro escritório não entra na conta.
func TestGarantir_DoisContatosQueJaExistiam(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, outro := tenantDeTeste(t, pool), tenantDeTeste(t, pool)
	_, err := pool.Exec(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', '5571987654321', 'Com'), ($1, 'whatsapp', '557187654321', 'Sem')`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	antes := numerosDoTenant(t, pool, tenant)
	for numero, quero := range antes {
		id, err := garantir(t, pool, Dados{TenantID: tenant, Canal: "whatsapp", IDExterno: numero, DaMeta: true})
		if err != nil || id != quero {
			t.Errorf("Garantir(%s) = %v, %v; quero o contato da forma exata", numero, id, err)
		}
	}
	if depois := numerosDoTenant(t, pool, tenant); len(depois) != 2 {
		t.Errorf("contatos = %v, quero os dois", depois)
	}
	id, err := garantir(t, pool, Dados{TenantID: outro, Canal: "whatsapp", IDExterno: "557187654321", DaMeta: true})
	if err != nil || id == antes["557187654321"] || id == antes["5571987654321"] {
		t.Errorf("o outro escritório recebeu o contato deste: %v, %v", id, err)
	}
}

// Formulário e WhatsApp no mesmo instante: o UNIQUE não vê que as duas formas são a mesma pessoa.
func TestGarantir_AsDuasFormasAoMesmoTempo(t *testing.T) {
	pool := testebanco.Pool(t)
	formas := []string{"5571987654321", "557187654321"}
	for range 10 {
		tenant := tenantDeTeste(t, pool)
		erros := make([]error, 6)
		var largada, fim sync.WaitGroup
		largada.Add(1)
		for i := range erros {
			fim.Go(func() {
				largada.Wait()
				_, erros[i] = garantir(t, pool, Dados{TenantID: tenant, Canal: "whatsapp", IDExterno: formas[i%2], DaMeta: i%2 == 1})
			})
		}
		largada.Done()
		fim.Wait()
		if err := errors.Join(erros...); err != nil {
			t.Fatal(err)
		}
		if n := numerosDoTenant(t, pool, tenant); len(n) != 1 {
			t.Fatalf("contatos = %v, quero 1", n)
		}
	}
}
