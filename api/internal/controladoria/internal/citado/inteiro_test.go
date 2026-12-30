package citado

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestInteiros(t *testing.T) {
	nomes := []string{"Maria Aparecida de Souza", "Maria Souza Lima", "João da Silva", "Clara Luz", "Andrade e Costa Ltda", "Otávio Prado", "Otávio Prado"}
	var clientes []Cliente
	for i, n := range nomes {
		clientes = append(clientes, NovoCliente(pgtype.UUID{Bytes: [16]byte{byte(i)}, Valid: true}, n, false))
	}
	for _, c := range []struct{ texto, quero string }{
		{"o que a maria aparecida prefere?", "[[0]]"},
		{"Combinado com MARIA APARECIDA DE SOUZA", "[[0]]"},
		{"E a Maria Souza, o que decidimos?", "[[0 1]]"}, // serve às duas
		{"a Maria Souza Lima ligou", "[[1]]"},
		{"Joao Silva quer adiar", "[[2]]"},
		{"João da Silva e Clara Luz", "[[2] [3]]"},
		{"João Silva Pereira ligou", "[]"}, // outro sobrenome, outra pessoa
		{"o contrato da Andrade e Costa", "[[4]]"},
		{"Otávio Prado", "[[5 6]]"}, // homônimos
		{"A regra é clara e o João não vem", "[]"},
		{"Maria. Souza é outra", "[]"},
		{"", "[]"},
	} {
		got := [][]byte{}
		for _, ids := range Inteiros(c.texto, clientes) {
			var linha []byte
			for _, id := range ids {
				linha = append(linha, id.Bytes[0])
			}
			got = append(got, linha)
		}
		if s := fmt.Sprint(got); s != c.quero {
			t.Errorf("%q: %s, quero %s", c.texto, s, c.quero)
		}
	}
}
