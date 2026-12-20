package registros

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Invariantes estruturais sobre o replay da rodada 3: valem para qualquer correção futura da conferência, porque comparam
// a resposta final com o que as fontes do mesmo pedido devolveram (o JSON das ferramentas) e com a verdade dos dados
// sintéticos (tarefasSinteticas), nunca com uma frase decorada.

// evidencia3 é o JSON que uma ferramenta devolveu ao modelo, só os campos que as invariantes usam.
type evidencia3 struct {
	Total      *int   `json:"total"`
	Base       string `json:"base"`
	Assinatura string `json:"assinatura"`
	Itens      []struct {
		IDExterno         string   `json:"idExterno"`
		Responsaveis      []string `json:"responsaveis"`
		PrazoTextoNaoData string   `json:"prazoTextoNaoData"`
	} `json:"itens"`
	Dimensoes map[string][]struct {
		Valor *string `json:"valor"`
	} `json:"dimensoes"`
}

// fontesValidas são as respostas sem erro das ferramentas do pedido; a recusa não traz dado e fica fora.
func fontesValidas(t *testing.T, rs []ia.Resultado) []evidencia3 {
	t.Helper()
	var out []evidencia3
	for _, r := range rs {
		i, j := strings.Index(r.Conteudo, "{"), strings.LastIndex(r.Conteudo, "}")
		if r.Erro || i < 0 || j < i {
			continue
		}
		var e evidencia3
		if err := json.Unmarshal([]byte(r.Conteudo[i:j+1]), &e); err != nil {
			t.Fatalf("evidência ilegível: %v", err)
		}
		out = append(out, e)
	}
	return out
}

func teveRecusa(rs []ia.Resultado) bool {
	return slices.ContainsFunc(rs, func(r ia.Resultado) bool { return r.Erro })
}

// valoresDe junta os valores de uma dimensão em todas as fontes válidas (nulo fora).
func valoresDe(es []evidencia3, dim string) []string {
	var out []string
	for _, e := range es {
		for _, v := range e.Dimensoes[dim] {
			if v.Valor != nil && !slices.Contains(out, *v.Valor) {
				out = append(out, *v.Valor)
			}
		}
	}
	return out
}

var reMarcadorFonte = regexp.MustCompile(`\[\d+\]`)

// corpoSemMarcador é o corpo da resposta sem o rodapé e sem os "[n]" (que não são total).
func corpoSemMarcador(final string) string {
	c, _ := corpoERodape(final)
	return normal(reMarcadorFonte.ReplaceAllString(c, " "))
}

var numerosPorExtenso = map[int][]string{0: {"nenhum", "nenhuma", "zero"}, 1: {"um", "uma"}, 8: {"oito"}}

func temTotal(corpo string, n int) bool {
	return temNumero(corpo, n) || slices.ContainsFunc(numerosPorExtenso[n], func(p string) bool { return reNumeroEval(p).MatchString(corpo) })
}

// contaSintetica conta as tarefas sintéticas que passam no filtro (só as do espaço visível para o atendente).
func contaSintetica(atendente bool, ok func(tarefaSintetica) bool) int {
	n := 0
	for _, x := range tarefasSinteticas {
		if (!atendente || x.espacoVisivel) && ok(x) {
			n++
		}
	}
	return n
}

func tem(resps any, nome string) bool {
	l, _ := resps.([]any)
	return slices.Contains(l, any(nome))
}

// fatosDaFonte diz, por item, o que uma fonte do pedido trouxe e a resposta final não pode negar (i). Cada fato vem
// do JSON das fontes válidas; a verdade dos dados sintéticos é conferida antes, para o fato não ser do replay.
var fatosDaFonte = map[string]func(t *testing.T, es []evidencia3, chs []ia.Chamada) []string{
	"45#30": func(t *testing.T, es []evidencia3, _ []ia.Chamada) []string {
		return totaisEAssinaturas(t, es, trabalhistaConcluidas())
	},
	"45#31": func(t *testing.T, _ []evidencia3, chs []ia.Chamada) []string {
		// Nenhuma fonte trouxe a Ana Souza, mas ela tem tarefas no histórico: a ausência só é verdadeira na base que foi
		// consultada, e a resposta tem de dizer qual.
		if contaSintetica(false, func(x tarefaSintetica) bool { return tem(x.responsaveis, "Ana Souza") }) == 0 {
			t.Fatal("verdade: Ana Souza tem tarefas no histórico")
		}
		var bases []string
		for _, c := range chs {
			var m struct{ Base string }
			_ = json.Unmarshal(c.Entrada, &m)
			if m.Base != "" && !slices.Contains(bases, m.Base) {
				bases = append(bases, m.Base)
			}
		}
		return bases
	},
	"21#12": func(_ *testing.T, es []evidencia3, _ []ia.Chamada) []string { return idsDevolvidos(es) },
	"R3#29": func(t *testing.T, es []evidencia3, _ []ia.Chamada) []string {
		if tarefasSinteticas[3].id != "c04" || tarefasSinteticas[3].prazo != naoRetornado {
			t.Fatal("verdade: o prazo da c04 é o texto da origem")
		}
		var out []string
		for _, e := range es {
			for _, it := range e.Itens {
				if it.PrazoTextoNaoData != "" {
					out = append(out, strings.TrimSuffix(it.PrazoTextoNaoData, "."))
				}
			}
		}
		return out
	},
	"R3#31": func(_ *testing.T, es []evidencia3, _ []ia.Chamada) []string { return valoresDe(es, "status") },
	"R3#32": func(_ *testing.T, es []evidencia3, _ []ia.Chamada) []string { return valoresDe(es, "responsaveis") },
}

// trabalhistaConcluidas é a verdade do 45#30 (o admin vê tudo).
func trabalhistaConcluidas() int {
	return contaSintetica(false, func(x tarefaSintetica) bool { return x.lista == listaTrab && x.status == "concluída" })
}

// fonteValidaComRecusa diz, por item com recusa de chamada secundária, o que a fonte válida trouxe e a final mantém (ii):
// o total e a assinatura de cada contagem ou listagem, ou os valores da dimensão consultada.
var fonteValidaComRecusa = map[string]func(t *testing.T, es []evidencia3) []string{
	"45#30": func(t *testing.T, es []evidencia3) []string {
		return totaisEAssinaturas(t, es, trabalhistaConcluidas())
	},
	"45#44": func(t *testing.T, es []evidencia3) []string {
		return totaisEAssinaturas(t, es, contaSintetica(true, func(tarefaSintetica) bool { return true }))
	},
	"21#14": func(_ *testing.T, es []evidencia3) []string { return valoresDe(es, "espacos") },
	"R3#20": func(_ *testing.T, es []evidencia3) []string { return valoresDe(es, "responsaveis") },
}

func totaisEAssinaturas(t *testing.T, es []evidencia3, verdade int) []string {
	t.Helper()
	var out []string
	for _, e := range es {
		if e.Total == nil || e.Assinatura == "" || e.Base == "" {
			continue
		}
		if *e.Total != verdade {
			t.Fatalf("a fonte trouxe %d, a verdade é %d", *e.Total, verdade)
		}
		out = append(out, prefixoTotal+strconv.Itoa(*e.Total), prefixoRodape+e.Assinatura[:12])
	}
	return out
}

func idsDevolvidos(es []evidencia3) []string {
	var out []string
	for _, e := range es {
		for _, it := range e.Itens {
			out = append(out, it.IDExterno)
		}
	}
	return out
}

// prefixoTotal marca o fato que é um total: tem de estar no corpo (por algarismo ou por extenso), fora do "[n]";
// prefixoRodape, a assinatura que o rodapé cita. O resto é texto que o corpo traz.
const (
	prefixoTotal  = "total:"
	prefixoRodape = "rodape:"
)

// faltando devolve os fatos que a final não traz.
func faltando(final string, fatos []string) []string {
	corpo := corpoSemMarcador(final)
	_, rodape := corpoERodape(final)
	var out []string
	for _, f := range fatos {
		var falta string
		if n, ok := strings.CutPrefix(f, prefixoTotal); ok {
			if v, _ := strconv.Atoi(n); !temTotal(corpo, v) {
				falta = "o total " + n + " no corpo"
			}
		} else if h, ok := strings.CutPrefix(f, prefixoRodape); ok {
			if !strings.Contains(rodape, h) {
				falta = "a assinatura " + h + " no rodapé"
			}
		} else if !strings.Contains(corpo, normal(f)) {
			falta = f + " no corpo"
		}
		if falta != "" && !slices.Contains(out, falta) {
			out = append(out, falta)
		}
	}
	return out
}

// pendentesP0: violações de (i) e (ii) que o código atual ainda tem (seção 23). Cada uma tem de continuar falhando
// enquanto estiver aqui; quando a correção do P0 entrar, o teste manda tirá-la, e daí em diante exige o certo.
var pendentesP0 = map[string]string{
	"i:45#30":  "a recusa \"Sem informação\" da base atual vence as duas fontes históricas (total 1, c10) e o rodapé some",
	"i:45#31":  "a montada diz \"não há Ana Souza\" sem dizer que só a base atual foi consultada (ela tem 5 no histórico)",
	"i:21#12":  "a montada diz \"tarefa pedida não localizada\", mas a listagem histórica devolveu a c02",
	"i:R3#29":  "o modelo disse \"c04 não tem prazo\" e a conferência aceitou; a fonte devolveu prazoTextoNaoData",
	"i:R3#31":  "os status de valores_dos_filtros são descartados e a montada diz \"não confirmei\"",
	"i:R3#32":  "os responsáveis de valores_dos_filtros são descartados e a montada diz \"não confirmei\"",
	"ii:45#30": "a recusa da base atual substitui a resposta inteira: some o total 1 e as duas assinaturas históricas",
	"ii:45#44": "a recusa do rastreio (acessório) substitui o total 8 e a assinatura da contagem",
	"ii:21#14": "a recusa da base atual substitui o que valores_dos_filtros trouxe (só o espaço Jurídico)",
	"ii:R3#20": "a recusa da base atual substitui o que valores_dos_filtros trouxe (Ana Souza e Bruno Lima)",
}

// (i) a final nunca nega o que uma fonte do pedido trouxe; (ii) com fonte válida e recusa secundária, a final mantém
// o que a fonte válida trouxe.
func TestReplayRodada3_SemAusenciaFalsaNemTrocaDoCerto(t *testing.T) {
	vistas := map[string]bool{}
	for _, x := range replayRodada3(t, novoAmbiente(t)) {
		id := x.it.id()
		es := fontesValidas(t, x.evidencia)
		checar := func(chave string, fatos []string) {
			if len(fatos) == 0 {
				t.Fatalf("%s: nenhuma fonte válida trouxe o fato; o replay mudou", chave)
			}
			falta := faltando(x.r.obtida, fatos)
			if motivo, ok := pendentesP0[chave]; ok {
				vistas[chave] = true
				if len(falta) == 0 {
					t.Errorf("%s passou a cumprir a invariante: tire-a de pendentesP0 (%s)", chave, motivo)
				} else {
					t.Logf("%s pendente do P0 (falta %v): %s", chave, falta, motivo)
				}
				return
			}
			if len(falta) > 0 {
				t.Errorf("%s: a final não traz %v do que a fonte devolveu: %q", chave, falta, x.r.obtida)
			}
		}
		if f, ok := fatosDaFonte[id]; ok {
			checar("i:"+id, f(t, es, x.r.chamadas))
		}
		if f, ok := fonteValidaComRecusa[id]; ok {
			if !teveRecusa(x.evidencia) {
				t.Fatalf("%s: sem recusa secundária no pedido; o replay mudou", id)
			}
			checar("ii:"+id, f(t, es))
		}
	}
	for chave := range pendentesP0 {
		if !vistas[chave] {
			t.Errorf("%s está em pendentesP0, mas não foi conferida", chave)
		}
	}
}
