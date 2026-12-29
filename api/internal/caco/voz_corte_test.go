package caco

import (
	"strings"
	"testing"
)

// O corte diz que há mais fora do <conteudo> e nunca deixa o delimitador aberto.
func TestCortar(t *testing.T) {
	const (
		maximo = 60
		abre   = "<conteudo origem=\"acervo\">\n"
	)
	cheio, cabe := strings.Repeat("é", 100), strings.Repeat("é", maximo-len(abre))
	fechado := abre + "é" + fechoConteudo + "\n"
	for nome, c := range map[string]struct{ texto, quero string }{
		"no limite":              {cheio[:2*maximo], cheio[:2*maximo]},
		"sem delimitador":        {cheio, cheio[:2*maximo] + "…" + avisoCorte},
		"no meio do conteúdo":    {abre + cheio + fechoConteudo, abre + cabe + "…" + fechoConteudo + avisoCorte},
		"com aviso após o fecho": {abre + cheio + fechoConteudo + "\naviso", abre + cabe + "…" + fechoConteudo + avisoCorte},
		"depois do fecho":        {fechado + cheio, fechado + strings.Repeat("é", maximo-len([]rune(fechado))) + "…" + avisoCorte},
	} {
		if got := Cortar(c.texto, maximo); got != c.quero {
			t.Errorf("%s: %q, quero %q", nome, got, c.quero)
		}
	}
}
