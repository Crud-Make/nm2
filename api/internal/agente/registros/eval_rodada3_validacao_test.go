package registros

import (
	"fmt"
	"strings"
	"testing"
)

// Mínimos do bloco da rodada 3 por tema (pedido de 20/12/2026): o teste quebra se um tema perder cenários.
func TestEvalCaco_Rodada3Composicao(t *testing.T) {
	normais, falhos := cenariosR3()
	total := len(normais) + len(falhos)
	if total < 30 || total > 45 {
		t.Fatalf("bloco da rodada 3 com %d cenários, queria de 30 a 45", total)
	}
	nomes := []string{"ausência", "falha técnica", "responsáveis", "prazos", "permissões", "base"}
	minimos := []int{8, 2, 8, 6, 4, 5}
	vistos := map[string]bool{}
	for i, tema := range temasR3() {
		if len(tema) < minimos[i] {
			t.Errorf("tema %s com %d cenários, mínimo %d", nomes[i], len(tema), minimos[i])
		}
		for _, c := range tema {
			k := chaveR3(c.p)
			switch {
			case vistos[k]:
				t.Errorf("cenário repetido: %q", c.p.pergunta)
			case c.porque == "" || c.errada == "":
				t.Errorf("%q sem o porquê ou sem a resposta errada que a régua tem de reprovar", c.p.pergunta)
			case c.p.consulta == nil && c.p.esperada == "":
				t.Errorf("%q sem consulta e sem esperada", c.p.pergunta)
			}
			vistos[k] = true
		}
	}
	for _, p := range append(append([]perguntaEval{}, perguntasEval...), perguntasHoldout...) {
		if vistos[chaveR3(p)] {
			t.Errorf("cenário da rodada 3 repete um das 66: %q", p.pergunta)
		}
	}
}

// Resposta certa do modelo falso: a régua aprova o texto do modelo (a) e a resposta final (b) em todos os cenários.
func TestEvalCaco_Rodada3ModeloFalsoCerto(t *testing.T) {
	a := novoAmbiente(t)
	exigeRodape(t, a)
	for _, r := range avaliarRodada3(t, a, novoModeloR3(a, false)) {
		if len(r.falhas)+len(r.falhasOriginal) > 0 {
			t.Errorf("R3 #%d %q (%s)\n(a) %v\n(b) %v\nmodelo: %q\nfinal: %q", r.numero, r.p.pergunta, r.quem, r.falhasOriginal, r.falhas, r.original, r.obtida)
		}
	}
}

// Resposta errada plausível de cada cenário: a régua reprova o texto do modelo (a) em todos.
func TestEvalCaco_Rodada3ModeloFalsoErrado(t *testing.T) {
	a := novoAmbiente(t)
	exigeRodape(t, a)
	for _, r := range avaliarRodada3(t, a, novoModeloR3(a, true)) {
		if len(r.falhasOriginal) == 0 {
			t.Errorf("R3 #%d %q (%s): a resposta errada passou\nmodelo: %q", r.numero, r.p.pergunta, r.quem, r.original)
		}
	}
}

// O relatório da rodada inteira (66 + bloco novo) com o modelo falso certo: os três blocos e o total, cada pergunta.
func TestEvalCaco_Rodada3RelatorioComTodas(t *testing.T) {
	a := novoAmbiente(t)
	exigeRodape(t, a)
	m := novoModeloR3(a, false)
	rs := append(avaliarCaco(t, a, m), avaliarLista(t, a, m, perguntasHoldout, "21")...)
	rs = append(rs, avaliarRodada3(t, a, m)...)
	n := len(perguntasEval) + len(perguntasHoldout) + totalR3()
	if len(rs) != n {
		t.Fatalf("rodou %d, queria %d", len(rs), n)
	}
	rel := relatorio(rs)
	for _, parte := range []string{"| 45 | ", "| 21 | ", "| " + blocoR3 + " | " + percentual(totalR3(), totalR3()),
		fmt.Sprintf("| todas (%d) | %s", n, percentual(n, n)), "- " + blocoR3 + ": Modelo: modelo-falso."} {
		if !strings.Contains(rel, parte) {
			t.Errorf("relatório sem %q", parte)
		}
	}
	for _, r := range rs {
		if !strings.Contains(rel, fmt.Sprintf("### Bloco %s, #%d (", r.bloco, r.numero)) {
			t.Errorf("relatório sem o detalhe de %s #%d", r.bloco, r.numero)
		}
	}
}

func totalR3() int {
	normais, falhos := cenariosR3()
	return len(normais) + len(falhos)
}
