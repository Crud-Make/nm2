package acao

import (
	"sync"
	"testing"
)

// Item 11 sob corrida: várias execuções mandam ao mesmo contato ao mesmo tempo e só uma mensagem sai.
func TestMandarMensagem_CorridaDoLimite24h(t *testing.T) {
	a := novoAmbiente(t)
	const n = 8
	contextos := make([]Contexto, n)
	for i := range contextos {
		contextos[i] = a.contexto(t)
	}
	resultados := make([]Resultado, n)
	erros := make([]error, n)
	var largada, fim sync.WaitGroup
	largada.Add(1)
	for i := range n {
		fim.Go(func() {
			largada.Wait()
			resultados[i], erros[i] = a.ex.Executar(t.Context(), contextos[i], Config{Tipo: MandarMensagem, Texto: "Oi"})
		})
	}
	largada.Done()
	fim.Wait()
	sucessos := 0
	for i, r := range resultados {
		if erros[i] != nil {
			t.Fatal(erros[i])
		}
		switch {
		case r.Status == Sucesso:
			sucessos++
		case r != Resultado{Status: Pulada, Motivo: MotivoLimite24h}:
			t.Errorf("resultado = %+v, quero sucesso ou pulada pelo limite", r)
		}
	}
	if sucessos != 1 || a.meta.quantos() != 1 {
		t.Errorf("sucessos = %d, envios à Meta = %d; quero 1 e 1", sucessos, a.meta.quantos())
	}
}
