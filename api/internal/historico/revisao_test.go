package historico

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestLerCaminhoComoOSanitizarEscreve(t *testing.T) {
	dados := []byte(`{"titulo":"Petição [credencial removida]","metadados_parciais":{"lista":["a","senha=[credencial removida]"],
		"a.b":{"c":"ponto na chave"},"a":{"b":"sem ponto"},"n":3},"responsaveis_historicos":["Ana",null],"vazio":[]}`)
	casos := map[string]*string{
		"titulo":                       ptr("Petição [credencial removida]"),
		"metadados_parciais.lista[1]":  ptr("senha=[credencial removida]"),
		"metadados_parciais.a.b.c":     ptr("ponto na chave"),
		"metadados_parciais.a.b":       nil, // a chave "a.b" é a mais longa que encaixa e é um objeto
		"responsaveis_historicos[0]":   ptr("Ana"),
		"responsaveis_historicos[1]":   nil,
		"metadados_parciais.lista[2]":  nil,
		"metadados_parciais.lista[-1]": nil,
		"metadados_parciais.lista[x]":  nil,
		"metadados_parciais.n":         nil, // número não é texto
		"vazio[0]":                     nil,
		"nao_existe":                   nil,
		"titulo.x":                     nil,
		"metadados_parciais.lista":     nil,
	}
	campos := make([]string, 0, len(casos))
	for c := range casos {
		campos = append(campos, c)
	}
	for _, tr := range trechosDosCampos(dados, campos) {
		quero := casos[tr.Campo]
		if (quero == nil) != (tr.ValorSanitizado == nil) || quero != nil && *quero != *tr.ValorSanitizado {
			t.Errorf("%s = %v, quero %v", tr.Campo, tr.ValorSanitizado, quero)
		}
	}
	if got := trechosDosCampos([]byte(`não é json`), []string{"titulo"}); len(got) != 1 || got[0].ValorSanitizado != nil {
		t.Errorf("dados inválido = %+v", got)
	}
	b, _ := json.Marshal(trechosDosCampos(dados, []string{"nao_existe"}))
	if string(b) != `[{"campo":"nao_existe","valorSanitizado":null}]` {
		t.Errorf("JSON do trecho = %s", b)
	}
}

func TestValidarPedidoRevisao(t *testing.T) {
	ok := PedidoRevisao{IDsExternos: []string{"a", "b"}, Decisao: DecisaoLiberar, Motivo: "conferido"}
	if err := ok.validar(); err != nil {
		t.Fatalf("pedido bom recusado: %v", err)
	}
	muitos := make([]string, 201)
	for i := range muitos {
		muitos[i] = strings.Repeat("x", 1+i%40) + string(rune('a'+i/40))
	}
	ruins := map[string]PedidoRevisao{
		"sem ids":      {Decisao: DecisaoLiberar, Motivo: "conferido"},
		"201 ids":      {IDsExternos: muitos, Decisao: DecisaoLiberar, Motivo: "conferido"},
		"id vazio":     {IDsExternos: []string{""}, Decisao: DecisaoLiberar, Motivo: "conferido"},
		"id longo":     {IDsExternos: []string{strings.Repeat("x", 41)}, Decisao: DecisaoLiberar, Motivo: "conferido"},
		"repetido":     {IDsExternos: []string{"a", "a"}, Decisao: DecisaoLiberar, Motivo: "conferido"},
		"decisão":      {IDsExternos: []string{"a"}, Decisao: "apagar", Motivo: "conferido"},
		"motivo curto": {IDsExternos: []string{"a"}, Decisao: DecisaoManterRestrito, Motivo: "açaí"},
		"motivo longo": {IDsExternos: []string{"a"}, Decisao: DecisaoManterRestrito, Motivo: strings.Repeat("é", 501)},
		"utf-8 ruim":   {IDsExternos: []string{"a"}, Decisao: DecisaoManterRestrito, Motivo: "abc\xffde"},
	}
	for nome, p := range ruins {
		var inval ErrPedidoInvalido
		if err := p.validar(); !errors.As(err, &inval) {
			t.Errorf("%s: %v", nome, err)
		}
	}
	limite := PedidoRevisao{IDsExternos: []string{"a"}, Decisao: DecisaoManterRestrito, Motivo: strings.Repeat("é", 500)}
	if err := limite.validar(); err != nil {
		t.Errorf("500 caracteres recusado: %v", err)
	}
}
