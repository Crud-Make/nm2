package drive

import "testing"

func TestSemSobreposicao(t *testing.T) {
	if got := semSobreposicao("primeiro parágrafo. fim do anterior", "fim do anterior\nnovo texto"); got != "novo texto" {
		t.Errorf("com cauda: %q", got)
	}
	if got := semSobreposicao("abc", "xyz"); got != "xyz" {
		t.Errorf("sem cauda: %q", got)
	}
}

func TestIdDeArquivo(t *testing.T) {
	for in, want := range map[string]string{
		"https://drive.google.com/file/d/1AbCdEfGhIjK/view":    "1AbCdEfGhIjK",
		"https://docs.google.com/document/d/1AbCdEfGhIjK/edit": "1AbCdEfGhIjK",
		"https://drive.google.com/open?id=1AbCdEfGhIjK":        "1AbCdEfGhIjK",
		"1AbCdEfGhIjK": "1AbCdEfGhIjK",
	} {
		if got, ok := idDeArquivo(in); !ok || got != want {
			t.Errorf("idDeArquivo(%q) = %q %v", in, got, ok)
		}
	}
	if _, ok := idDeArquivo("contrato social.pdf"); ok {
		t.Error("nome virou id")
	}
}
