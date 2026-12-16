package orquestrador

import (
	"strings"
	"testing"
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
	b := blocoDeMemorias([]memoriaLida{{Tipo: "fato", Texto: "A"}, {Tipo: "combinado", Texto: "B", DoEscritorio: true}})
	if !strings.Contains(b, "[fato, pessoa] A") || !strings.Contains(b, "[combinado, escritório] B") {
		t.Fatalf("bloco: %q", b)
	}
}
