package registros

import (
	"fmt"
	"testing"
)

// Toda regra do roteiro recusa uma resposta errada: número inventado, sem assinatura nem registro e, onde há um total
// escondido, com o total do admin vazado. Prova que nenhuma das 45 perguntas aprova qualquer texto (spec 094, eval).
func TestEvalCaco_CadaRegraRecusaRespostaErrada(t *testing.T) {
	a := novoAmbiente(t)
	for i, p := range perguntasEval {
		quem := a.atendente
		if p.admin {
			quem = a.admin
		}
		errada := "São 999 registros."
		if p.escondido != nil {
			errada = fmt.Sprintf("São %d registros.", a.contar(t, a.admin, *p.escondido).Total)
		}
		if falhas := conferirEval(t, a, quem, p, errada, nil); len(falhas) == 0 {
			t.Errorf("#%d (%s) %q aceitou a resposta errada %q", i+1, p.categoria, p.pergunta, errada)
		}
	}
}
