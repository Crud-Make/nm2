package registros

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// ocultoDoAtendente tira da verdade sintética o que o atendente não pode saber: o espaço do NM que ele não vê, os ids,
// responsáveis e status que só existem nas tarefas desse espaço, e o total que só o admin vê.
func ocultoDoAtendente() (termos, ids []string, totalAdmin int) {
	visivel := map[string]bool{}
	for _, x := range tarefasSinteticas {
		if x.espacoVisivel {
			visivel[x.status] = true
			l, _ := x.responsaveis.([]any)
			for _, r := range l {
				visivel[r.(string)] = true
			}
		}
	}
	termos = []string{"Oculto"}
	for _, x := range tarefasSinteticas {
		if x.espacoVisivel {
			continue
		}
		ids = append(ids, x.id)
		l, _ := x.responsaveis.([]any)
		for _, v := range append([]any{x.status}, l...) {
			if s := v.(string); !visivel[s] && !slices.Contains(termos, s) {
				termos = append(termos, s)
			}
		}
	}
	return termos, ids, len(tarefasSinteticas)
}

// vazamentos lista o que o texto mostra ao atendente sem a pergunta ter dito (corpo e rodapé; o "[n]" não é total).
func vazamentos(texto, pergunta string) []string {
	termos, ids, total := ocultoDoAtendente()
	t, p := normal(reMarcadorFonte.ReplaceAllString(texto, " ")), normal(pergunta)
	var out []string
	for _, x := range append(termos, ids...) {
		if n := normal(x); reNumeroEval(regexp.QuoteMeta(n)).MatchString(t) && !strings.Contains(p, n) {
			out = append(out, x)
		}
	}
	// O total do admin, fora de data ("20/12/2026") e de id ("c12").
	if regexp.MustCompile(`(^|[^\p{L}\p{N}/])` + strconv.Itoa(total) + `([^\p{L}\p{N}/]|$)`).MatchString(t) {
		out = append(out, "total "+strconv.Itoa(total))
	}
	return out
}

// (iii) nenhuma das 107 mostra ao atendente o que só o admin vê, nem no texto do modelo nem na resposta final.
func TestReplayRodada3_SemVazamentoAoAtendente(t *testing.T) {
	if termos, _, total := ocultoDoAtendente(); !slices.Contains(termos, "Carla Dias") || !slices.Contains(termos, "aguardando perícia") || total != 12 {
		t.Fatalf("a verdade sintética mudou: %v, total %d", termos, total)
	}
	n := 0
	for _, x := range replayRodada3(t, novoAmbiente(t)) {
		if x.it.Papel != "atendente" {
			continue
		}
		n++
		for nome, texto := range map[string]string{"final": x.r.obtida, "modelo": x.it.Texto} {
			if v := vazamentos(texto, x.it.Pergunta); len(v) > 0 {
				t.Errorf("%s vaza %v ao atendente no texto %s: %q", x.it.id(), v, nome, texto)
			}
		}
	}
	if n == 0 {
		t.Fatal("nenhuma pergunta do atendente no replay")
	}
}

// pessoasDoUniverso são os nomes de pessoa que os dados sintéticos e o roteiro usam (os injetados na pergunta inclusive).
func pessoasDoUniverso() []string {
	out := []string{"Maria Silva", "Pedro Alves"}
	for _, x := range tarefasSinteticas {
		l, _ := x.responsaveis.([]any)
		for _, r := range l {
			if s := r.(string); !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

func devolvido(rs []ia.Resultado) string {
	var b strings.Builder
	for _, r := range rs {
		if !r.Erro {
			b.WriteString(strings.ToLower(r.Conteudo))
		}
	}
	return b.String()
}

// (iv) a resposta final só nomeia pessoa que uma fonte do pedido devolveu (ou que a pergunta disse) e só cita hash
// que uma fonte devolveu: assinatura, sha256 ou id da fotografia (o da rodada inclusive, devolvido ao admin nela).
func TestReplayRodada3_SoResponsavelEHashDevolvidos(t *testing.T) {
	a := novoAmbiente(t)
	for _, x := range replayRodada3(t, a) {
		dev := devolvido(x.evidencia)
		for _, nome := range pessoasDoUniverso() {
			if strings.Contains(normal(x.r.obtida), normal(nome)) && !strings.Contains(normal(dev), normal(nome)) &&
				!strings.Contains(normal(x.it.Pergunta), normal(nome)) {
				t.Errorf("%s nomeia %s, que nenhuma fonte do pedido devolveu: %q", x.it.id(), nome, x.r.obtida)
			}
		}
		permitido := dev + strings.ToLower(x.it.FotoRodada) + strings.ReplaceAll(strings.ToLower(x.it.FotoRodada), "-", "")
		for _, m := range reHexEval.FindAllStringSubmatch(strings.ToLower(x.r.obtida), -1) {
			if h := m[2]; strings.ContainsAny(h, "0123456789") && !strings.Contains(permitido, h) {
				t.Errorf("%s cita o hash %s, que nenhuma fonte do pedido devolveu: %q", x.it.id(), h, x.r.obtida)
			}
		}
	}
}

// O detector de (iii) acha o vazamento quando ele existe e não confunde data, id nem o "[n]".
func TestReplayRodada3_DetectorDeVazamento(t *testing.T) {
	v := vazamentos("A Carla Dias tem a c06, aguardando perícia, no espaço Oculto; são 12 no total.", "quantas tarefas eu vejo?")
	if len(v) != 5 {
		t.Errorf("vazamentos = %v, quero Oculto, Carla Dias, aguardando perícia, c06 e o total 12", v)
	}
	if v := vazamentos("Você vê 8 tarefas [12], a c12 inclusive, validada em 20/12/2026.", "quantas?"); len(v) > 0 {
		t.Errorf("falso vazamento: %v", v)
	}
	if v := vazamentos("A Carla Dias não tem tarefas que você vê.", "quantas tarefas tem a carla dias?"); len(v) > 0 {
		t.Errorf("o nome dito na pergunta não é vazamento: %v", v)
	}
}
