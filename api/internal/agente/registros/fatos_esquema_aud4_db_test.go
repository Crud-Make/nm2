package registros

import (
	"strings"
	"testing"
)

// (c) preencher_campo com um campo fora do vocabulário ("cpf"): a interpretação é omitida e a frase neutra do campo
// não resolvido fica, sem ecoar o nome nem negar que o dado exista.
func TestFatosEsquema_PreencherCampoForaDoVocabularioSai(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "e o cpf da c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		responder(respFalsa{Ato: "responder", Fontes: []int{1}, Campos: []string{"cpf"},
			Interpretacao: &interpFalsa{Modelo: "preencher_campo", Fonte: 1, Registro: "c01", Campo: "cpf"}}))
	semInterpretacao(t, got)
	semFalta(t, got, "cpf")
	if !strings.Contains(got, fraseNeutra()+" [1]") {
		t.Fatalf("a frase neutra do campo não resolvido sumiu:\n%s", got)
	}
}
