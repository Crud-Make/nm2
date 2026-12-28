package conhecimento

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// A fonte da direção só aparece para o admin; a de área, para quem tem a área; o escritório B não vê nada do A.
func TestFontesDasTarefasRespeitaDirecaoAreaETenant(t *testing.T) {
	b := novaBase(t)
	ctx := t.Context()
	b.gravada(t, b.a, "Livre", "x", trechoDeTeste{"t", "86aaa"})
	dir := b.gravada(t, b.a, "Direção", "x", trechoDeTeste{"t", "86aaa"})
	fin := b.gravada(t, b.a, "Financeiro", "x", trechoDeTeste{"t", "86aaa"})
	if _, err := b.pool.Exec(ctx, `UPDATE fontes_conhecimento SET restrita_direcao = id = $2,
		areas = CASE WHEN id = $3 THEN '{financeiro}'::text[] ELSE '{}' END WHERE tenant_id = $1`, b.a.TenantID, dir, fin); err != nil {
		t.Fatal(err)
	}
	contar := func(quem sessao.Identidade) int {
		t.Helper()
		m, err := b.s.FontesDasTarefas(ctx, quem, []string{"86aaa"})
		if err != nil {
			t.Fatal(err)
		}
		return len(m["86aaa"])
	}
	adm := b.a
	adm.Papel = sessao.Admin
	at := b.a
	at.Papel, at.Areas = sessao.Atendente, nil
	fi := at
	fi.Areas = []string{"financeiro"}
	outro := b.b
	outro.Papel = sessao.Admin
	if g := [4]int{contar(adm), contar(at), contar(fi), contar(outro)}; g != [4]int{3, 1, 2, 0} {
		t.Errorf("fontes vistas (admin, atendente, financeiro, outro tenant) = %v", g)
	}
	ac, err := b.s.TarefasNoAcervo(ctx, b.a.TenantID)
	if err != nil || !ac["86aaa"].Ativo || len(ac["86aaa"].Fontes) != 3 {
		t.Errorf("acervo do A = %+v (%v)", ac, err)
	}
	if ac, err := b.s.TarefasNoAcervo(ctx, b.b.TenantID); err != nil || len(ac) != 0 {
		t.Errorf("acervo do B = %+v (%v)", ac, err)
	}
}
