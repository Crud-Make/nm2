package recrutamento

import (
	"bytes"
	"testing"
)

func TestNormalizarWhatsapp(t *testing.T) {
	casos := map[string]string{
		"11999990000":         "+5511999990000",
		"+55 (11) 99999-0000": "+5511999990000",
		"5511999990000":       "+5511999990000",
		"1133334444":          "+551133334444",
		"999990000":           "",
		"+1 202 555 0100":     "",
		"011999990000":        "",
	}
	for in, quer := range casos {
		got, err := normalizarWhatsapp(in)
		if quer == "" {
			if err == nil {
				t.Errorf("%q: queria erro, veio %q", in, got)
			}
			continue
		}
		if err != nil || got != quer {
			t.Errorf("%q: veio %q, %v; queria %q", in, got, err, quer)
		}
	}
}

func TestNovoToken(t *testing.T) {
	tok, h, err := novoToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) != 43 || !bytes.Equal(h, hashToken(tok)) {
		t.Fatalf("token %d chars, hash não bate", len(tok))
	}
}
