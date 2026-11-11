package conhecimento

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDividirDocumento_ParagrafoCurtoNumTrechoSo(t *testing.T) {
	got := dividirDocumento("Primeiro parágrafo.\n\nSegundo parágrafo.", trechoMaximo)
	if len(got) != 1 || got[0] != "Primeiro parágrafo.\nSegundo parágrafo." {
		t.Fatalf("trechos = %q", got)
	}
}

func TestDividirDocumento_LimiteESobreposicao(t *testing.T) {
	frase := "O escritório atende causas trabalhistas e previdenciárias em todo o estado. "
	texto := strings.Repeat(frase, 60) + "\n\n" + strings.Repeat("Parágrafo dois sem fim ", 100)
	got := dividirDocumento(texto, trechoMaximo)
	if len(got) < 3 {
		t.Fatalf("esperava vários trechos, veio %d", len(got))
	}
	for i, tr := range got {
		if n := utf8.RuneCountInString(tr); n > trechoMaximo {
			t.Errorf("trecho %d com %d caracteres", i, n)
		}
		if i > 0 {
			c := cauda(got[i-1])
			if !strings.HasPrefix(tr, c) || utf8.RuneCountInString(c) > sobreposicao || c == "" {
				t.Errorf("trecho %d não começa com a cauda do anterior", i)
			}
		}
	}
}

func TestDividirDocumento_Vazio(t *testing.T) {
	if got := dividirDocumento(" \n\n \n", trechoMaximo); len(got) != 0 {
		t.Fatalf("trechos = %q", got)
	}
}

func TestDividirFAQ_CadaRespostaUmTrecho(t *testing.T) {
	texto := "Intro ignorada\n## Pergunta: Quais documentos?\n## Resposta: RG e CPF.\n\nE comprovante.\n" +
		"## P: Atendem sábado?\n## R: Não.\n## Pergunta: Sem resposta\n"
	got := dividirFAQ(texto)
	quero := []string{
		"Pergunta: Quais documentos?\nResposta: RG e CPF.\n\nE comprovante.",
		"Pergunta: Atendem sábado?\nResposta: Não.",
	}
	if len(got) != len(quero) || got[0] != quero[0] || got[1] != quero[1] {
		t.Fatalf("trechos = %q", got)
	}
}

func TestDividirFAQ_SoARespostaLongaDivide(t *testing.T) {
	longa := strings.Repeat("Os honorários seguem a tabela da OAB. ", 80)
	got := dividirFAQ("## Pergunta: Quanto custa?\n## Resposta: " + longa + "\n## P: Curta?\n## R: Sim.")
	if len(got) < 3 || got[len(got)-1] != "Pergunta: Curta?\nResposta: Sim." {
		t.Fatalf("trechos = %d, último %q", len(got), got[len(got)-1])
	}
	for _, tr := range got {
		if !strings.HasPrefix(tr, "Pergunta: ") || utf8.RuneCountInString(tr) > trechoMaximo {
			t.Errorf("parte sem a pergunta ou acima do limite: %d", utf8.RuneCountInString(tr))
		}
	}
}

func TestDividirFAQ_SemParVazio(t *testing.T) {
	if got := dividirFAQ("só texto solto"); len(got) != 0 {
		t.Fatalf("trechos = %q", got)
	}
}
