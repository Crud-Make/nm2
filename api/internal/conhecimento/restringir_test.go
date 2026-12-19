package conhecimento

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
)

// Fonte restrita à direção: só a busca com ComDirecao a recebe; o atendimento nunca, mesmo vinculada; a listagem a
// esconde de quem não é direção.
func TestFonteRestritaSoParaDirecao(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	texto := "Estratégia da tarefa 86adx58y4: só a direção decide os honorários."
	fonte := b.indexada(t, b.a, "Manual estratégico", tipoDocumento, texto)
	if _, err := b.s.MarcarRestrita(ctx, tenant, fonte, true); err != nil {
		t.Fatal(err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{fonte}); err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		nome, papel string
		direcao     bool
		quer        int
	}{
		{"equipe", "", false, 0},
		{"direcao", "", true, 1},
		{"atendimento", agente.PapelAtendimento, false, 0},
	}
	for _, c := range casos {
		bctx := ctx
		if c.direcao {
			bctx = ComDirecao(ctx)
		}
		r, err := b.s.Buscar(bctx, tenant, c.papel, "86adx58y4", 5, true)
		if err != nil || len(r.Itens) != c.quer {
			t.Errorf("%s: itens = %+v (%v), quer %d", c.nome, r.Itens, err, c.quer)
		}
	}
	if fs, err := b.s.Listar(ctx, tenant, false, false, nil); err != nil || len(fs) != 0 {
		t.Errorf("equipe vê a fonte restrita: %+v %v", fs, err)
	}
	if fs, err := b.s.Listar(ctx, tenant, false, true, nil); err != nil || len(fs) != 1 || !fs[0].RestritaDirecao {
		t.Errorf("direção não vê a fonte restrita: %+v %v", fs, err)
	}
	if _, err := b.s.MarcarRestrita(ctx, b.b.TenantID, fonte, false); err == nil {
		t.Error("outro escritório desmarcou a fonte")
	}
}

// Fonte com áreas: só volta a quem é dessas áreas (ComAreas) e à direção; sem área e o atendimento nunca a recebem.
func TestFontePorArea(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	jur := b.indexada(t, b.a, "Manual do jurídico", tipoDocumento, "Rotina da tarefa 86adx58j1 do jurídico.")
	com := b.indexada(t, b.a, "Manual do comercial", tipoDocumento, "Rotina da tarefa 86adx58j1 do comercial.")
	if _, err := b.s.MarcarAreas(ctx, tenant, jur, []string{"juridico"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.MarcarAreas(ctx, tenant, com, []string{"comercial"}); err != nil {
		t.Fatal(err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{jur, com}); err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		nome, papel string
		ctx         context.Context
		quer        []string
	}{
		{"juridico", "", ComAreas(ctx, []string{"juridico"}), []string{"Manual do jurídico"}},
		{"sem area", "", ctx, nil},
		{"direcao", "", ComDirecao(ctx), []string{"Manual do comercial", "Manual do jurídico"}},
		{"atendimento", agente.PapelAtendimento, ComAreas(ctx, []string{"juridico", "comercial"}), nil},
	}
	for _, c := range casos {
		r, err := b.s.Buscar(c.ctx, tenant, c.papel, "86adx58j1", 5, true)
		var fontes []string
		for _, it := range r.Itens {
			fontes = append(fontes, it.Fonte)
		}
		slices.Sort(fontes)
		if err != nil || !slices.Equal(fontes, c.quer) {
			t.Errorf("%s: fontes = %v (%v), quer %v", c.nome, fontes, err, c.quer)
		}
	}
	if fs, err := b.s.Listar(ctx, tenant, false, false, []string{"comercial"}); err != nil || len(fs) != 1 || fs[0].Nome != "Manual do comercial" {
		t.Errorf("comercial lista: %+v %v", fs, err)
	}
	if _, err := b.s.MarcarAreas(ctx, b.b.TenantID, jur, nil); err == nil {
		t.Error("outro escritório trocou as áreas")
	}
}
