package tarefa

import (
	"fmt"
	"slices"
	"strings"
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

// Spec 102, cenário 23: o que passa de 50 checklists ou de 500 itens entra, na ordem e com o de dentro debaixo do de cima; o
// limite é de quem cria à mão. A segunda rodada não duplica.
func TestChecklistAlemDoLimiteEntraInteiro(t *testing.T) {
	it := novaImportacaoTeste(t)
	var cks, is strings.Builder
	checklists, itens := []string{"Documentos"}, []string{"Procuração<", "Comprovante de residência<"}
	for i := range maxChecklists + 1 {
		fmt.Fprintf(&cks, `,{"id":"x%d","name":"Extra %02d","orderindex":%d,"items":[]}`, i, i, i+1)
		checklists = append(checklists, fmt.Sprintf("Extra %02d", i))
	}
	for i := range maxItensPorLista {
		fmt.Fprintf(&is, `,{"id":"i%d","name":"Item %03d","orderindex":%d,"parent":null,"children":[]}`, i, i, i+2)
		itens = append(itens, fmt.Sprintf("Item %03d<", i))
	}
	is.WriteString(`,{"id":"dentro","name":"De dentro","orderindex":0,"parent":"i498","children":[]}`) // o i498 é o item 501
	itens = slices.Insert(itens, len(itens)-1, "De dentro<Item 498")
	it.s.Trocar(paginaT1, "}]}],\n  \"tags\":[{\"name\":\"urgente\"", "}"+is.String()+"]}"+cks.String()+"],\n  \"tags\":[{\"name\":\"urgente\"")
	for rodada := range 2 {
		if rodada > 0 {
			it.completa(t)
		} else {
			it.rodarAteOFim(t)
		}
		if tem := it.itensNoNM(t); !slices.Equal(tem, itens) {
			t.Errorf("rodada %d: %d itens, quer %d: %q", rodada, len(tem), len(itens), tem)
		}
		linhas, err := it.pool.Query(t.Context(), `SELECT nome FROM checklists WHERE tenant_id = $1 ORDER BY ordem COLLATE "C"`, it.e.tenant)
		if err != nil {
			t.Fatal(err)
		}
		if tem, err := pgx.CollectRows(linhas, pgx.RowTo[string]); err != nil || !slices.Equal(tem, checklists) {
			t.Errorf("rodada %d: %d checklists, quer %d: %q (%v)", rodada, len(tem), len(checklists), tem, err)
		}
		_, r := it.estado(t)
		for _, f := range r.Falhas {
			if f.Motivo == tituloMuitos {
				t.Errorf("rodada %d: ficou de fora: %+v", rodada, f)
			}
		}
	}
}
