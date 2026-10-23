package conversa

import "testing"

func TestPrevia(t *testing.T) {
	casos := []struct{ tipo, texto, quer string }{
		{"text", "Bom dia", "Bom dia"},
		{"document", "", "Documento"},
		{"file", "", "Documento"},
		{"image", "foto da carteira", "Foto: foto da carteira"},
		{"audio", "", "Áudio"},
		{"story_mencao", "", "Mensagem"},
	}
	for _, c := range casos {
		if got := Previa(c.tipo, c.texto); got != c.quer {
			t.Errorf("Previa(%q, %q) = %q, quer %q", c.tipo, c.texto, got, c.quer)
		}
	}
}
