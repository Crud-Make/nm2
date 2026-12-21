package registros

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// valoresJSON é um resultado de valores_dos_filtros com contagem por valor (o "1" e o "4" que o modelo copiou no #29).
const valoresJSON = `{"dimensoes":{"listas":[{"valor":"Benefício Assistencial","total":4},{"valor":"Benefício Previdenciário","total":5},` +
	`{"valor":"Trabalhista","total":3}],"espacos":[{"valor":"Jurídico","total":12}],"status":[{"valor":"em andamento","total":1}]}}`

func pediuValores(c *colhido) {
	c.guardar(ValoresDosFiltros.Nome, json.RawMessage(`{"entidade":"clickup_tarefa","base":"atual"}`), ia.Resultado{Conteudo: valoresJSON})
}

// #29: contagem que só existe no resultado de valores_dos_filtros não é prova; sozinha, vira o nome não confirmado
// sem número (não houve falha técnica, rodada 2; P0.2 lista os valores), e depois do "Sem informação" da lista pedida, vira a frase de ausência.
func TestValores_NaoProvamContagem(t *testing.T) {
	var texto string
	for _, r := range lerTextosReais(t) {
		if r.Numero == 29 {
			texto = r.Texto
		}
	}
	if !strings.Contains(texto, "1 registro") {
		t.Fatalf("texto do #29 mudou: %q", texto)
	}
	c := colhidoCom(t, pediuValores)
	if f := conferir("A lista Benefício Assistencial tem 4 tarefas.", "quantas?", c); len(f) == 0 {
		t.Fatal("contagem só de valores_dos_filtros aceita")
	}
	if got := final(t, sessao.Admin, texto, c); !soValoresSemNumero(got) {
		t.Fatalf("só valores: %q", got)
	}
	ctx, _ := gravados(t)
	r := recusa(ctx, sessao.Identidade{}, ContarRegistros.Nome, json.RawMessage(`{"filtros":{"listas":["Tributário"]}}`), errSemLista)
	c = colhidoCom(t, recusou(ContarRegistros.Nome, r.Conteudo), pediuValores)
	want := `Sem informação: não há a lista "Tributário" nos registros que você pode ver (base histórica).`
	if got := final(t, sessao.Admin, texto, c); got != want {
		t.Fatalf("Tributário recusado + valores: %q", got)
	}
	// O nome que valores_dos_filtros devolveu continua valendo, sem número.
	if f := conferir("Há a lista Benefício Assistencial no espaço Jurídico.", "quantas?", colhidoCom(t, pediuValores)); len(f) > 0 {
		t.Fatalf("nome de valores recusado: %v", f)
	}
}
