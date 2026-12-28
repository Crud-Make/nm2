package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// Rota do contrato que o Caddy não manda para a API cai no index.html do front e responde 200 sem gravar nada.
func TestCaddyMandaTodaRotaDoContratoParaAAPI(t *testing.T) {
	arquivo, err := os.ReadFile("../../../infra/vps/Caddyfile")
	if err != nil {
		t.Fatal(err)
	}
	_, depois, achou := strings.Cut(string(arquivo), "@api path ")
	if !achou {
		t.Fatal("o Caddyfile não tem o @api path")
	}
	linha, _, _ := strings.Cut(depois, "\n")
	padroes := strings.Fields(linha)
	for _, op := range operacoesDoContrato(t) {
		if !slices.ContainsFunc(padroes, func(p string) bool {
			prefixo, curinga := strings.CutSuffix(p, "*")
			return op.Caminho == p || curinga && strings.HasPrefix(op.Caminho, prefixo)
		}) {
			t.Errorf("%s não chega à API pelo Caddy", op.nome())
		}
	}
}
