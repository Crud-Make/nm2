package minutas

import "testing"

func TestTextoDeHTML(t *testing.T) {
	for entrada, quero := range map[string]string{
		"linha 1\nlinha 2 < 3": "linha 1\nlinha 2 < 3",
		"<h2>Título</h2><p>A <b>b</b> &amp; c</p><ul><li>x</li></ul>": "\n## Título\nA **b** & c\n\n- x\n",
	} {
		if got := textoDeHTML(entrada); got != quero {
			t.Errorf("textoDeHTML(%q) = %q, quero %q", entrada, got, quero)
		}
	}
}
