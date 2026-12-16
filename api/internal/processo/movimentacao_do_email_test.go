package processo

import (
	"strings"
	"testing"
)

func TestExtrairCNJs(t *testing.T) {
	got := ExtrairCNJs("Intimação 0001234-71.2024.8.26.0100 e 00012347120248260100; errado 0001234-72.2024.8.26.0100; outro 50012341720234047100")
	if strings.Join(got, ",") != "00012347120248260100,50012341720234047100" {
		t.Fatalf("cnjs: %v", got)
	}
}

func TestResumoDoEmail(t *testing.T) {
	r := ResumoDoEmail("Prazo de 15 dias.\nFavor conferir.\n\nAtenciosamente,\nFulano 11 9999")
	if r != "Prazo de 15 dias. Favor conferir." {
		t.Fatalf("resumo: %q", r)
	}
	if n := len([]rune(ResumoDoEmail(strings.Repeat("a ", 400)))); n != 500 {
		t.Fatalf("corte: %d", n)
	}
}
