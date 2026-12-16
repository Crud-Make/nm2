package acervo

import "testing"

func TestSemCredencial(t *testing.T) {
	casos := map[string]string{
		"Senha: Abc@123 do INSS":       "Senha: [CREDENCIAL_REMOVIDA] do INSS",
		"senha do gov - xyz987":        "senha do gov: [CREDENCIAL_REMOVIDA]",
		"token=ghp_aaa":                "token: [CREDENCIAL_REMOVIDA]",
		"processo 0001234-56 sem nada": "processo 0001234-56 sem nada",
	}
	for in, want := range casos {
		if got := semCredencial(in); got != want {
			t.Errorf("semCredencial(%q) = %q, quer %q", in, got, want)
		}
	}
}
