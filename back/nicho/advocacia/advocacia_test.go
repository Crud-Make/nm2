package advocacia

import "testing"

func TestInstrucoesEmbutidas(t *testing.T) {
	if Atendimento == "" || Operador == "" || Leitor == "" || AvisoCliente == "" || AgenteCriado == "" {
		t.Fatal("instruções do nicho vazias")
	}
	ps := Palavras()
	if len(ps) == 0 {
		t.Fatal("sem palavras do nicho")
	}
	for _, p := range ps {
		if p == "" || len([]rune(p)) > 60 {
			t.Errorf("palavra fora da régua da spec (1 a 60): %q", p)
		}
	}
}
