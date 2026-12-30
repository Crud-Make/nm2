package orquestrador

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestLerOperacoes(t *testing.T) {
	saida := "ok:\n" + `{"operacoes":[
	{"acao":"lembrar","tipo":"preferencia","texto":"Prefere resumo em tópicos"},
	{"acao":"lembrar","tipo":"inventado","texto":"x"},
	{"acao":"atualizar","id":"a","tipo":"fato","texto":"Cliente X mudou de advogado"},
	{"acao":"esquecer","id":"b"},
	{"acao":"esquecer"},
	{"acao":"lembrar","tipo":"fato","texto":"` + strings.Repeat("a", 501) + `"},
	{"acao":"lembrar","tipo":"fato","texto":"3"},
	{"acao":"lembrar","tipo":"fato","texto":"4"},
	{"acao":"lembrar","tipo":"fato","texto":"5"}]}`
	ops, err := lerOperacoes(saida)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != memoriasPorTroca {
		t.Fatalf("operações = %d, quer %d (%+v)", len(ops), memoriasPorTroca, ops)
	}
	if ops[0].Acao != "lembrar" || ops[1].Acao != "atualizar" || ops[2].Acao != "esquecer" || ops[4].Texto != "4" {
		t.Fatalf("operações erradas: %+v", ops)
	}
	if _, err := lerOperacoes("sem json"); err == nil {
		t.Fatal("quer erro sem JSON")
	}
}

func TestBlocoDeMemorias(t *testing.T) {
	if blocoDeMemorias(nil) != "" {
		t.Fatal("sem memória o bloco é vazio")
	}
	dia := time.Date(2026, 3, 12, 15, 0, 0, 0, time.UTC)
	b := blocoDeMemorias([]memoriaLida{{Tipo: "fato", Texto: "A", CriadaEm: dia, AtualizadaEm: dia.AddDate(0, 0, 8)},
		{Tipo: "combinado", Texto: "B", DoEscritorio: true, CriadaEm: dia, AtualizadaEm: dia},
		{Tipo: "fato", Texto: "C", ClienteID: pgtype.UUID{Valid: true}, Cliente: "Maria Souza", CriadaEm: dia, AtualizadaEm: dia}})
	if !strings.Contains(b, "[fato, pessoa, 12/03/2026, atualizada em 20/03/2026] A") || !strings.Contains(b, "[combinado, escritório, 12/03/2026] B") ||
		!strings.Contains(b, "[fato, cliente Maria Souza, 12/03/2026] C") || !strings.Contains(b, "use o documento e avise") {
		t.Fatalf("bloco: %q", b)
	}
}

// O sigilo que a pessoa pede (spec 116, item 16), e o que só se parece com ele.
func TestSoPraMim(t *testing.T) {
	for fala, sigilo := range map[string]bool{
		"Só pra mim: a cliente atrasa": true, "guarda so para mim": true, "isso fica entre nós": true, "fique só entre a gente": true,
		"SÓ ENTRE NÓS, ele some": true, "não conta isso pra ninguém": true, "nao fala para ninguem": true, "não diga nada a ninguém": true, "não comenta com ninguém": true,
		"guarda isso pra mim": false, "abre o processo para mim": false, "só para minha equipe": false, "o acordo entre nós e o banco": false,
		"ela não contou pra ninguém da mudança": false, "ele não fala com ninguém antes das 10h": false, "não conta o prazo em dobro": false,
	} {
		if reSoPraMim.MatchString(fala) != sigilo {
			t.Errorf("%q: sigilo = %v", fala, !sigilo)
		}
	}
}
