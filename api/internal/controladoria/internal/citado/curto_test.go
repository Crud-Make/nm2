package citado

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 116, item 6: o primeiro nome sozinho só vale quando nada mostra que é outra pessoa, lugar ou palavra comum.
func TestCurtos(t *testing.T) {
	var clientes []Cliente
	for i, n := range []string{"Osvaldo Jurema Falcão", "Evaristo Jurema", "Evaristo Mulungu", "Clara Umburana", "Vitória Aroeira", "Associação dos Feirantes", "Conceição Baraúna", "Cliente Exemplo"} {
		clientes = append(clientes, NovoCliente(pgtype.UUID{Bytes: [16]byte{byte(i)}, Valid: true}, n, false))
	}
	for _, c := range []struct{ texto, quero string }{
		{"que horas posso ligar pro seu osvaldo?", "osvaldo [0] tratado"},
		{"o Osvaldo ligou?", "osvaldo [0]"},
		{"Osvaldo ligou?", "osvaldo [0]"},
		{"O Sr. Osvaldo vem hoje", "osvaldo [0] tratado"},
		{"cliente: Osvaldo", "osvaldo [0] tratado"},
		{"LIGAR PRO OSVALDO", "osvaldo [0]"},
		{"o evaristo prefere à tarde", "evaristo [1 2]"}, // serve a dois
		{"o Osvaldo Silva ligou", ""},
		{"o osvaldo silva ligou", ""},
		{"o osvaldo da silva ligou", ""},
		{"o seu Osvaldo Brandt ligou", ""},
		{"o Osvaldo Silva ligou. Retorno pro Osvaldo?", ""},
		{"o José Osvaldo ligou", ""},
		{"o Dr. Osvaldo despachou", ""},
		{"a resposta ficou clara?", ""},
		{"Clara ficou a resposta?", ""}, // a maiúscula do começo da frase não prova nada
		{"Vou resumir:\nClara e curta", ""},
		{"o que a Clara prefere?", "clara [3]"},
		{"o que a dona clara prefere?", "clara [3] tratado"},
		{"o exame no Santa Clara", ""},
		{"a audiência em Vitória", ""},
		{"a Vitória ligou?", "vitoria [4]"},
		{"a paróquia Nossa Senhora da Conceição", ""},
		{"a associação ligou?", ""},
		{"o cliente ligou?", ""},
		{"", ""},
	} {
		got := ""
		for _, m := range Curtos(c.texto, clientes) {
			ids := []byte{}
			for _, id := range m.IDs {
				ids = append(ids, id.Bytes[0])
			}
			got += fmt.Sprint(m.Palavra, " ", ids)
			if m.Tratado {
				got += " tratado"
			}
		}
		if got != c.quero {
			t.Errorf("%q: %q, quero %q", c.texto, got, c.quero)
		}
	}
}
