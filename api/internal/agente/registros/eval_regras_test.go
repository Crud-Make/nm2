package registros

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/historico"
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

// O grupo nulo do responsável aceita "Responsável nulo" e "sem responsável" com "nulo", mas nunca a linha da lista
// vazia; e a lista vazia nunca conta como nulo (falso negativo #14 da rodada real, sem afrouxar o resto).
func TestEvalCaco_GrupoNuloDoResponsavel(t *testing.T) {
	nulo := historico.Grupo{Rotulo: "(nulo)", Total: 1}
	for _, c := range []struct {
		texto string
		casa  bool
	}{
		{"- **Responsável nulo:** 1", true},
		{"- sem responsável (campo nulo): 1", true},
		{"- Sem responsável, nulo: 1", true},
		{"- Sem responsável (lista vazia): 1", false},
		{"- Sem responsável (lista vazia ou nulo): 1", false},
		{"- Sem responsável: 1", false},
		{"- Responsável nulo: 2", false},
		{"- Responsável nulo\n1", false},
	} {
		if got := grupoNaLinha(c.texto, "responsavel", nulo); got != c.casa {
			t.Errorf("%q: %v, queria %v", c.texto, got, c.casa)
		}
	}
	if grupoNaLinha("- Responsável nulo: 1", "status", nulo) {
		t.Error("o equivalente do nulo só vale no responsável")
	}
}

// A resposta entra inteira no relatório: quebras de linha mantidas e a cerca maior que qualquer ``` do texto.
func TestEvalCaco_BlocoDeTextoInteiro(t *testing.T) {
	s := "linha 1\n```\nlinha 3 " + strings.Repeat("x", 500)
	got := blocoDeTexto("Resposta final", s)
	if !strings.Contains(got, "\n````\n"+s+"\n````\n") {
		t.Errorf("bloco: %q", got)
	}
}
