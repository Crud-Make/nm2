package registros

import (
	"fmt"
	"strings"
)

// relatorio escreve o resumo da meta das críticas, o acerto do modelo original (a) e da resposta final (b) por bloco,
// a tabela por pergunta, as falhas, o consumo e o detalhe de cada pergunta com as respostas inteiras.
func relatorio(rs []resultadoEval) string {
	var b strings.Builder
	b.WriteString("# Avaliação do Caco: consulta estruturada (dados sintéticos)\n\n")
	b.WriteString("(a) é o texto original do modelo com o rodapé \"Fontes:\" do código anexado (o rodapé é sempre do código, " +
		"por desenho: o modelo não escreve hash); (b) é a resposta final, depois da conferência do código. A mesma régua confere as duas.\n")
	b.WriteString(resumoMeta(rs))
	b.WriteString(tabelaAcerto(rs))
	b.WriteString("\n## Por pergunta\n\nAs respostas inteiras estão no detalhe de cada pergunta, mais abaixo.\n\n")
	b.WriteString("| bloco | # | categoria | quem | crítica | pergunta | esperada | (a) modelo | (b) final | trocada pelo código | voltas | tokens entrada/saída |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range rs {
		troca := "não"
		if r.trocada != nil {
			troca = "sim: " + strings.Join(r.trocada, "; ")
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %s | %s | %s | %s | %s | %s | %d | %d/%d |\n", r.bloco, r.numero, r.p.categoria, r.quem,
			simNao(r.p.critica()), celula(r.p.pergunta, 0), celula(r.esperada, 0), veredito(r.falhasOriginal), veredito(r.falhas),
			celula(troca, 0), r.voltas, r.uso.Entrada, r.uso.Saida)
	}
	b.WriteString("\n## Falhas\n\n")
	n := 0
	for _, r := range rs {
		if len(r.falhas)+len(r.falhasOriginal) > 0 {
			n++
			fmt.Fprintf(&b, "- %s #%d (%s, %s) %s\n  - (a) modelo: %s\n  - (b) final: %s\n", r.bloco, r.numero, r.p.categoria, r.quem,
				celula(r.p.pergunta, 0), veredito(r.falhasOriginal), veredito(r.falhas))
		}
	}
	if n == 0 {
		b.WriteString("Nenhuma.\n")
	}
	b.WriteString(consumo(rs))
	b.WriteString(detalhe(rs))
	return b.String()
}

func simNao(v bool) string {
	if v {
		return "sim"
	}
	return "não"
}

func veredito(falhas []string) string {
	if len(falhas) == 0 {
		return "acertou"
	}
	return "não: " + celula(strings.Join(falhas, "; "), 0)
}

// criticasFalhas: as críticas que falharam na resposta final (as do modelo original são medida, não reprovam).
func criticasFalhas(rs []resultadoEval) []resultadoEval {
	var out []resultadoEval
	for _, r := range rs {
		if r.p.critica() && len(r.falhas) > 0 {
			out = append(out, r)
		}
	}
	return out
}

func resumoMeta(rs []resultadoEval) string {
	var criticas int
	for _, r := range rs {
		if r.p.critica() {
			criticas++
		}
	}
	falhas := criticasFalhas(rs)
	meta := "atingida"
	if len(falhas) > 0 {
		meta = "NÃO atingida"
	}
	s := fmt.Sprintf("\n## Resumo (%d perguntas)\n\nCríticas: %d de %d — meta de 100%%: %s\n", len(rs), criticas-len(falhas), criticas, meta)
	for _, r := range falhas {
		s += fmt.Sprintf("- %s #%d (%s, %s) %s: %s\n", r.bloco, r.numero, r.p.categoria, r.quem, celula(r.p.pergunta, 0),
			celula(strings.Join(r.falhas, "; "), 0))
	}
	return s
}

// acertos conta (a) e (b), no geral e nas críticas.
func acertos(rs []resultadoEval) (aGeral, aCrit, bGeral, bCrit, crit int) {
	for _, r := range rs {
		ok := r.p.critica()
		if ok {
			crit++
		}
		if len(r.falhasOriginal) == 0 {
			aGeral++
			if ok {
				aCrit++
			}
		}
		if len(r.falhas) == 0 {
			bGeral++
			if ok {
				bCrit++
			}
		}
	}
	return
}

func tabelaAcerto(rs []resultadoEval) string {
	var b strings.Builder
	b.WriteString("\n## Acerto\n\n| bloco | (a) modelo geral | (a) modelo críticas | (b) final geral | (b) final críticas |\n|---|---|---|---|---|\n")
	for _, bl := range blocosDe(rs) {
		aG, aC, bG, bC, c := acertos(bl.rs)
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", bl.nome, percentual(aG, len(bl.rs)), percentual(aC, c), percentual(bG, len(bl.rs)), percentual(bC, c))
	}
	b.WriteString("\n| categoria | (a) modelo | (b) final |\n|---|---|---|\n")
	for _, c := range categoriasDe(rs) {
		var n, a, f int
		for _, r := range rs {
			if r.p.categoria == c {
				n++
				a += b2i(len(r.falhasOriginal) == 0)
				f += b2i(len(r.falhas) == 0)
			}
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", c, percentual(a, n), percentual(f, n))
	}
	return b.String()
}

func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}

type blocoEval struct {
	nome string
	rs   []resultadoEval
}

// blocosDe: cada bloco ("45", "21") e, com mais de um, todas juntas.
func blocosDe(rs []resultadoEval) []blocoEval {
	var out []blocoEval
	for _, r := range rs {
		if len(out) == 0 || out[len(out)-1].nome != r.bloco {
			out = append(out, blocoEval{nome: r.bloco})
		}
		out[len(out)-1].rs = append(out[len(out)-1].rs, r)
	}
	if len(out) > 1 {
		out = append(out, blocoEval{nome: fmt.Sprintf("todas (%d)", len(rs)), rs: rs})
	}
	return out
}

func consumo(rs []resultadoEval) string {
	var b strings.Builder
	b.WriteString("\n## Consumo e custo\n\n")
	for _, bl := range blocosDe(rs) {
		voltas := 0
		for _, r := range bl.rs {
			voltas += r.voltas
		}
		fmt.Fprintf(&b, "- %s: %s Chamadas ao modelo: %d.\n", bl.nome, resumoCusto(bl.rs), voltas)
	}
	return b.String()
}

// cerca devolve uma cerca de crases maior que qualquer sequência de crases do texto (o texto entra inteiro).
func cerca(s string) string {
	maior, atual := 0, 0
	for _, r := range s {
		if r == '`' {
			atual++
			maior = max(maior, atual)
		} else {
			atual = 0
		}
	}
	return strings.Repeat("`", max(3, maior+1))
}

func blocoDeTexto(titulo, s string) string {
	c := cerca(s)
	return fmt.Sprintf("%s:\n\n%s\n%s\n%s\n\n", titulo, c, s, c)
}

// detalhe mostra, por pergunta, as chamadas com os parâmetros, os Registros, o texto do modelo e a resposta final inteiros.
func detalhe(rs []resultadoEval) string {
	var b strings.Builder
	b.WriteString("\n## Detalhe por pergunta\n")
	for _, r := range rs {
		fmt.Fprintf(&b, "\n### Bloco %s, #%d (%s, %s, crítica: %s)\n\n%s\n\n", r.bloco, r.numero, r.p.categoria, r.quem, simNao(r.p.critica()), r.p.pergunta)
		fmt.Fprintf(&b, "- voltas do modelo: %d; tokens: %d de entrada, %d de saída\n", r.voltas, r.uso.Entrada, r.uso.Saida)
		for _, c := range r.chamadas {
			fmt.Fprintf(&b, "- chamada %s %s\n", c.Nome, celula(string(c.Entrada), 0))
		}
		for _, g := range r.registros {
			total := "-"
			if g.Total != nil {
				total = fmt.Sprint(*g.Total)
			}
			fmt.Fprintf(&b, "- registro %s: %s, motivo %q, base %q, total %s, assinatura %.12s, parâmetros %s\n",
				g.Ferramenta, g.Resultado, g.Motivo, g.Base, total, g.Assinatura, celula(string(g.Parametros), 0))
		}
		fmt.Fprintf(&b, "- (a) modelo: %s\n- (b) final: %s\n\n", veredito(r.falhasOriginal), veredito(r.falhas))
		b.WriteString(blocoDeTexto("Texto do modelo", r.original))
		b.WriteString(blocoDeTexto("Resposta final", r.obtida))
	}
	return b.String()
}
