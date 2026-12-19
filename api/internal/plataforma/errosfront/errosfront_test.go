package errosfront

import "testing"

func TestErroFrontValidar(t *testing.T) {
	e := erroFront{Mensagem: "x", Origem: "voz", Rota: "/chat?tel=5511#a", Pilha: string(make([]byte, 5000))}
	if !e.validar() || e.Rota != "/chat" || len(e.Pilha) != 4096 {
		t.Fatalf("validar: %+v", e.Rota)
	}
	if (&erroFront{Mensagem: "x", Origem: "outra"}).validar() || (&erroFront{Origem: "tela"}).validar() {
		t.Fatal("aceitou corpo inválido")
	}
}
