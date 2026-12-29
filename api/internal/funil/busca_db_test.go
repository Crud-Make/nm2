package funil

import "testing"

// A busca do quadro e a dos perdidos acham o nome sem o acento, e %, _ e \ são texto, não padrão.
func TestBusca_SemAcentoELiteral(t *testing.T) {
	m := novaMesa(t)
	tenant := m.tenant["a"]
	m.lead(t, "a", "João Araújo", "5511988887777", "lead_novo")
	perdido := m.lead(t, "a", "José Conceição", "5511977776666", "lead_novo")
	if _, err := m.pool.Exec(t.Context(), `UPDATE contatos_funil SET perdido_em = now(), motivo_perda = 'preco'
		WHERE tenant_id = $1 AND contato_id = $2`, tenant, perdido); err != nil {
		t.Fatal(err)
	}
	for busca, quer := range map[string][2]int{"": {1, 1}, "joao araujo": {1, 0}, "JOSÉ conceicao": {0, 1}, "98888": {1, 0},
		"%": {0, 0}, "_": {0, 0}, `\`: {0, 0}} {
		cs, err := Quadro(t.Context(), m.pool, tenant, busca)
		if err != nil {
			t.Fatal(err)
		}
		ps, err := Perdidos(t.Context(), m.pool, tenant, busca)
		if err != nil {
			t.Fatal(err)
		}
		abertos := 0
		for _, c := range cs {
			abertos += len(c.Cartoes)
		}
		if abertos != quer[0] || len(ps) != quer[1] {
			t.Errorf("busca %q = %d abertos e %d perdidos; quer %v", busca, abertos, len(ps), quer)
		}
	}
}
