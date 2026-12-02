package ensino

import "testing"

func TestAplicar(t *testing.T) {
	e := entrada{Resumo: "x", Trocas: []struct{ De, Para string }{{"fala A", "fala B"}}, Acrescentar: "Consulta: R$ 300."}
	if got, f := aplicar("Oi.\nfala A.", e); f != "" || got != "Oi.\nfala B.\n\nConsulta: R$ 300." {
		t.Fatalf("aplicar = %q, %q", got, f)
	}
	if _, f := aplicar("fala A e fala A", e); f == "" {
		t.Fatal("trecho repetido deveria ser recusado")
	}
	if _, f := aplicar("Oi.", entrada{Resumo: "x"}); f == "" {
		t.Fatal("sem mudança deveria ser recusado")
	}
}
