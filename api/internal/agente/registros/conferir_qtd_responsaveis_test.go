package registros

import (
	"encoding/json"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

func colhidoComItens(itens string) *colhido {
	c := novoColhido()
	c.agora = agoraTeste
	c.guardar(ListarRegistros.Nome, json.RawMessage(`{"entidade":"clickup_tarefa"}`), ia.Resultado{Conteudo: `{"itens":[` + itens +
		`],"total":2,"base":"historico","assinatura":"aaaabbbbccccdddd","avisos":[]}`})
	return c
}

// A quantidade de responsáveis vale se for o tamanho da lista do item citado (ou do único devolvido); outra não.
func TestConferir_QuantidadeDeResponsaveis(t *testing.T) {
	c02 := `{"idExterno":"c02","titulo":"T","responsaveis":["Ana Souza","Bruno Lima"],"linha":2}`
	c03 := `{"idExterno":"c03","titulo":"U","responsaveis":[],"linha":3}`
	so02, ambos := colhidoComItens(c02), colhidoComItens(c02+","+c03)
	for _, tc := range []struct {
		texto string
		c     *colhido
		passa bool
	}{
		{"A tarefa c02 tem dois responsáveis: Ana Souza e Bruno Lima.", so02, true},
		{"A tarefa c02 tem 2 responsáveis: Ana Souza e Bruno Lima.", ambos, true},
		{"A tarefa c02 tem três responsáveis: Ana Souza e Bruno Lima.", so02, false},
		{"A tarefa tem dois responsáveis.", ambos, false},
		{"A c03 tem dois responsáveis.", ambos, false},
	} {
		if got := len(conferir(tc.texto, "quem é o responsável?", tc.c)) == 0; got != tc.passa {
			t.Errorf("%q: passou=%v, queria %v (%v)", tc.texto, got, tc.passa, conferir(tc.texto, "quem é o responsável?", tc.c))
		}
	}
}
