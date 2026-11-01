package eventos

import "testing"

// parcelas é contagem (spec 038): só dígitos, de 0 a 999; nada de texto livre.
func TestValidarParcelas(t *testing.T) {
	casos := map[string]bool{"0": true, "1": true, "120": true, "999": true, "1000": false, "": false, "-1": false, "3a": false, "três": false}
	for valor, quero := range casos {
		e := Evento{Nome: "honorario.criado.v1", Chave: "k", Dados: Dados{"parcelas": valor}}
		if got := validar(e) == nil; got != quero {
			t.Errorf("parcelas=%q válido = %v, quero %v", valor, got, quero)
		}
	}
}
