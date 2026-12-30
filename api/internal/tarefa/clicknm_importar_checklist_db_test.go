package tarefa

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
)

// itensNoNM são os itens de checklist do escritório como "texto<texto do de cima", os de cima na ordem e os de dentro logo
// depois do deles.
func (it *importacaoTeste) itensNoNM(t *testing.T) []string {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT i.texto || '<' || coalesce(p.texto, '') FROM checklist_itens i
		LEFT JOIN checklist_itens p ON p.id = i.pai_id WHERE i.tenant_id = $1
		ORDER BY coalesce(p.ordem, i.ordem) COLLATE "C", p.id IS NOT NULL, i.ordem COLLATE "C"`, it.e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	is, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return is
}

// Spec 102, cenário 24: o item que o ClickUp devolve dentro de outro entra debaixo dele, em qualquer nível (o NM só tem dois),
// e a segunda rodada não o duplica.
func TestItemDeChecklistAninhado(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar(paginaT1, `"children":[]}`, `"children":[{"id":"s2","name":"Com firma","orderindex":1,"resolved":false,"parent":"ck1-i1"},
		{"id":"s1","name":"Assinada","orderindex":0,"resolved":true,"parent":"ck1-i1","children":[{"id":"s1a","name":"Pelo cliente","orderindex":0,"parent":"s1"}]}]},
		{"id":"s1","name":"Assinada","orderindex":0,"resolved":true,"parent":"ck1-i1","children":[]}`)
	quero := []string{"Procuração<", "Assinada<Procuração", "Pelo cliente<Procuração", "Com firma<Procuração", "Comprovante de residência<"}
	for rodada := range 2 {
		if rodada > 0 {
			it.completa(t)
		} else {
			it.rodarAteOFim(t)
		}
		if is := it.itensNoNM(t); !slices.Equal(is, quero) {
			t.Fatalf("rodada %d: itens = %q, quer %q", rodada, is, quero)
		}
	}
	if n := it.contar(t, `SELECT count(*) FROM checklist_itens WHERE tenant_id = $1 AND feito_em IS NOT NULL`); n != 2 {
		t.Errorf("itens feitos = %d, quer 2 (Procuração e Assinada)", n)
	}
}
