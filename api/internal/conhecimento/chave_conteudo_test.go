package conhecimento

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// casosDeChave cobrem o cabeçalho, os espaços que o \s do Postgres não tira (NBSP, U+0085, U+202F) e os acentos.
var casosDeChave = []struct{ tarefa, conteudo, chave string }{
	{"86adx58y4", "[Tarefa 86adx58y4] Aposentadoria\nPedir  CNIS\tAtualizado.", "86adx58y4:pedircnisatualizado."},
	{"86adx58y4", "[Tarefa 86adx58y4] Outro título\r\nPedir CNIS atualizado.", "86adx58y4:pedircnisatualizado."},
	{"", "AÇÃO\u00a0de\u0085Revisão\u202fÚtil", ":açãoderevisãoútil"},
	{"x1y2z3w45", "[Tarefa x1y2z3w45] só o cabeçalho", "x1y2z3w45:"},
	{"", "Texto com [Tarefa 86adx58y4] no meio", ":textocom[tarefa86adx58y4]nomeio"},
	{"86adx58y4", "[Tarefa 86adx58y4] Pedir documentos\nLista: Cliente Exemplo\nPedir CNIS atualizado.", "86adx58y4:pedircnisatualizado."},
	{"NM-123", "[Tarefa NM-123] Tarefa customizada\nLista: X\nCerto", "NM-123:certo"},
}

func TestChaveDeConteudo(t *testing.T) {
	for _, c := range casosDeChave {
		if got := chaveDeConteudo(c.tarefa, c.conteudo); got != c.chave {
			t.Errorf("chaveDeConteudo(%q, %q) = %q, quer %q", c.tarefa, c.conteudo, got, c.chave)
		}
	}
	// Mesmo corpo em tarefas diferentes nunca vira a mesma chave; o ":" impede o ID prefixo de outro.
	if chaveDeConteudo("abc1234567", "[Tarefa abc1234567] t\n8xyz") == chaveDeConteudo("abc12345678", "[Tarefa abc12345678] t\nxyz") {
		t.Fatal("IDs prefixo um do outro deram a mesma chave")
	}
	if chaveDeConteudo("86adx58y4", "[Tarefa 86adx58y4] a\nmesmo corpo") == chaveDeConteudo("17tkhj545cb", "[Tarefa 17tkhj545cb] a\nmesmo corpo") {
		t.Fatal("tarefas diferentes com o mesmo corpo se fundiram")
	}
}

// A regra em SQL que a prova no backend usa (sem o md5) dá a mesma chave que o Go, no Postgres de verdade. O ID largo
// e a linha "Lista:" opcional vêm do fragmentador 4 (feat/corte-marcador); o caso com "Lista:" entra com ele.
func TestChaveDeConteudo_IgualAoSQL(t *testing.T) {
	pool := testebanco.Pool(t)
	for _, c := range casosDeChave {
		var sql string
		err := pool.QueryRow(t.Context(), `SELECT coalesce(NULLIF($1, ''), '') || ':' || regexp_replace(lower(regexp_replace($2,
			'^\[Tarefa [A-Za-z0-9_-]+\][^\n]*(\n|$)(Lista: [^\n]*(\n|$))?', '')),
			'[\u0009-\u000d\u0020\u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]', '', 'g')`,
			c.tarefa, c.conteudo).Scan(&sql)
		if err != nil {
			t.Fatal(err)
		}
		if got := chaveDeConteudo(c.tarefa, c.conteudo); got != sql {
			t.Errorf("%q: Go %q, SQL %q", c.conteudo, got, sql)
		}
	}
}
