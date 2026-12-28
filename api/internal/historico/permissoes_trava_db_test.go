package historico

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// retratoDaEquipe junta tudo o que a equipe vê: total, assinatura, grupos de cada dimensão, valores dos filtros e IDs.
func retratoDaEquipe(t *testing.T, a *ambienteConsulta) string {
	t.Helper()
	ctx := t.Context()
	partes := map[string]any{}
	c, err := a.m.Contar(ctx, a.equipe(), Consulta{Entidade: EntidadeTarefa})
	if err != nil {
		t.Fatal(err)
	}
	partes["total"], partes["assinatura"] = c.Total, c.Assinatura
	for _, g := range agrupamentos {
		cg, err := a.m.Contar(ctx, a.equipe(), Consulta{Entidade: EntidadeTarefa, AgruparPor: g})
		if err != nil {
			t.Fatalf("agrupar %s: %v", g, err)
		}
		partes["grupo "+g] = cg.Grupos
	}
	v, err := a.m.ValoresDosFiltros(ctx, a.equipe(), EntidadeTarefa, "", pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	partes["valores"], partes["ids"] = v, a.idsDaEquipe(t)
	b, err := json.Marshal(partes)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Trava do cliente vale sempre (decisão do dono, Fase 1): t005 tem cliente c1 travado; o admin passar a dimensão
// cliente para liberada_admin não pode mostrar o registro à equipe em contar, agrupar, valores nem listar.
func TestLiberadaAdminNaoFuraTravaDoCliente(t *testing.T) {
	a := novoAmbiente(t, 10)
	antes := retratoDaEquipe(t, a)
	if slices.Contains(a.idsDaEquipe(t), "t005") {
		t.Fatal("t005 (cliente travado) já visível antes")
	}
	lote := LotePermissoes{IDsExternos: []string{"t005"}, Cliente: &DimensaoPermissao{Estado: LiberadaAdmin}}
	if r, err := a.m.ValidarPermissoes(t.Context(), adminComUsuario(t, a), a.foto, lote); err != nil || r.Atualizados != 1 {
		t.Fatalf("liberar cliente = %+v (%v)", r, err)
	}
	if depois := retratoDaEquipe(t, a); depois != antes {
		t.Fatalf("liberada_admin furou a trava:\nantes  %s\ndepois %s", antes, depois)
	}
	conferirAdminVeTudo(t, a, 10)
	conferirTelaDoAdmin(t, a, "t005", false)
	// destravado o c1, a liberação do admin vale: a trava continua sendo a única coisa que esconde o t005.
	a.travado = []pgtype.UUID{}
	a.m.fontes = a.fontes()
	if !slices.Contains(a.idsDaEquipe(t), "t005") {
		t.Fatal("cliente destravado e liberado continua escondido")
	}
}

// conferirTelaDoAdmin: o "visível à equipe" da tela de permissões tem de bater com o que a equipe vê de fato.
func conferirTelaDoAdmin(t *testing.T, a *ambienteConsulta, id string, quer bool) {
	t.Helper()
	p, err := a.m.ListarPermissoes(t.Context(), a.admin(), a.foto, "", "", 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range p.Itens {
		if it.IDExterno == id && it.VisivelAEquipe != quer {
			t.Fatalf("%s: tela do admin diz visivelAEquipe=%v, a equipe vê=%v", id, it.VisivelAEquipe, quer)
		}
	}
}
