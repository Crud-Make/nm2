package registros

import "testing"

// Quarta auditoria, M1: com campo não resolvido, a interpretação sai inteira; ela poderia negar ou ecoar o campo que a
// frase neutra deixa em aberto.
func TestFatosEsquema_NaoResolvidoTiraInterpretacao(t *testing.T) {
	a := novoAmbienteFatos(t)
	for _, texto := range []string{"o cpf inexiste na tarefa.", "a tarefa nunca teve cpf cadastrado.",
		"vale revisar o cpf da tarefa."} {
		got, _ := a.perguntar(t, a.atendente, "e a c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
			responder(respFalsa{Ato: "responder", Fontes: []int{1}, Campos: []string{"cpf"},
				Interpretacao: &interpFalsa{Tipo: "leitura", Texto: texto}}))
		semInterpretacao(t, got)
		semFalta(t, got, "cpf")
	}
}
