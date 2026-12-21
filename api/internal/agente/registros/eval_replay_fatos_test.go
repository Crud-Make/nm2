package registros

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Replay das rodadas 2 e 3 no caminho dos fatos (decisão 036, etapa 5): as mesmas chamadas gravadas, a mesma régua.
// Variante A: o texto gravado do modelo não é chamada de responder e cai no fallback (todas as evidências viram fatos).
// Variante B: um responder com todas as fontes com resultado, os campos que o texto gravado pede (o modelo agora os manda
// em campos, já que a interpretação não tem texto) e o modelo concentracao sobre a primeira fonte; o código confere a
// pré-condição contra a evidência gravada e escreve a frase, ou a omite. As metas de nota são relatório; as asserções duras são zero ausência
// sem lacuna, zero vazamento ao atendente e zero troca do certo nas críticas.
const (
	varianteFallback  = "A"
	varianteResponder = "B"
	nomeResponder     = "responder"
)

// modeloResponder pede as chamadas gravadas, depois devolve o responder com a leitura de concentração; se o
// caminho em uso não conhece o responder (caminho antigo), as voltas seguintes repetem o texto gravado.
type modeloResponder struct {
	chamadas []ia.Chamada
	texto    string
	voltas   int
}

func (m *modeloResponder) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	m.voltas++
	switch {
	case m.voltas == 1 && len(m.chamadas) > 0:
		return ia.Resposta{Chamadas: m.chamadas, Uso: usoFalso}, nil
	case m.voltas <= 2:
		return ia.Resposta{Chamadas: []ia.Chamada{{ID: "resp", Nome: nomeResponder, Entrada: entradaResponder(p, m.chamadas, m.texto)}}, Uso: usoFalso}, nil
	}
	return ia.Resposta{Texto: m.texto, Uso: usoFalso}, nil
}

// entradaResponder: fontes são os [n] (ordem das chamadas, a partir de 1) cujo resultado não é erro.
func entradaResponder(p ia.Pedido, chs []ia.Chamada, texto string) json.RawMessage {
	fontes := []int{}
	if n := len(p.Mensagens); n > 0 {
		for _, r := range p.Mensagens[n-1].Resultados {
			if i := slices.IndexFunc(chs, func(c ia.Chamada) bool { return c.ID == r.ChamadaID }); i >= 0 && !r.Erro {
				fontes = append(fontes, i+1)
			}
		}
	}
	in := intencaoDe(texto)
	m := map[string]any{"ato": "responder", "fontes": fontes, "campos": juntar(slices.Clone(in.campos), in.inexistentes),
		"acervo": in.acervo}
	if len(fontes) > 0 {
		m["interpretacao"] = map[string]any{"modelo": "concentracao", "fonte": fontes[0]}
	}
	b, _ := json.Marshal(m)
	return b
}

// medidor soma o tamanho dos pedidos ao modelo (instruções, ferramentas e mensagens), base da estimativa de tokens.
type medidor struct {
	m     ia.Modelo
	bytes int
}

func (m *medidor) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	b, _ := json.Marshal(p)
	m.bytes += len(b)
	return m.m.Conversar(ctx, p)
}

// itensRodada2ComoR3 põe as 66 no formato da rodada 3; o veredito (b) de referência vem do replay no caminho antigo.
func itensRodada2ComoR3(t *testing.T, base []resultadoEval) []itemRodada3 {
	t.Helper()
	var out []itemRodada3
	for i, it := range lerRodada2(t) {
		x := itemRodada3{BlocoNome: "45", Numero: it.Numero, Papel: it.Papel, Critica: it.Critica, Pergunta: it.Pergunta,
			Chamadas: it.Chamadas, Texto: it.Texto, AvaliacaoB: "errou"}
		if it.Bloco == 21 {
			x.BlocoNome = "21"
		}
		if len(base[i].falhas) == 0 {
			x.AvaliacaoB = "acertou"
		}
		out = append(out, x)
	}
	return out
}

// replayFatos roda os itens no modo de NM_CACO_FATOS dado; as do bloco R3 de falha técnica no ambiente com falha.
func replayFatos(t *testing.T, a *ambiente, its []itemRodada3, modo, variante string) ([]replay3, int) {
	t.Setenv("NM_CACO_FATOS", modo)
	af := ambienteComFalha(t, a)
	var out []replay3
	bytes := 0
	for _, it := range its {
		p, falho := perguntaDaRodada3(t, it)
		amb := a
		if falho {
			amb = af
		}
		quem, nome := amb.atendente, "atendente"
		if p.admin {
			quem, nome = amb.admin, "admin"
		}
		chs := amb.chamadasLocais(t, itemRodada2{Chamadas: it.Chamadas})
		var base ia.Modelo = &modeloRodada2{chamadas: chs, texto: it.Texto}
		if variante == varianteResponder {
			base = &modeloResponder{chamadas: chs, texto: it.Texto}
		}
		ev := &modeloComEvidencia{m: base}
		med := &medidor{m: ev}
		g := &gravador{m: med}
		var rs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { rs = append(rs, r) })
		resp, err := New(amb.m, g).ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
		ferr := slices.DeleteFunc(slices.Clone(g.chamadas), func(c ia.Chamada) bool { return c.Nome == nomeResponder })
		r := resultadoEval{p: p, numero: it.Numero, quem: nome, bloco: it.BlocoNome, original: it.Texto,
			chamadas: ferr, registros: rs, trocada: trocadaDe(rs)}
		if err != nil {
			r.falhas = []string{"erro: " + err.Error()}
		} else {
			r.obtida = resp.Texto
			if modo == "" {
				r.falhas = conferirEvalCom(t, amb, quem, p, resp.Texto, rs, ferr)
			} else { // caminho dos fatos: leitura por parte (eval_fatos_leitura_test.go)
				r.falhas = conferirEvalFatos(t, amb, quem, p, resp.Texto, rs, ferr, evidenciasDaConversa(ferr, ev.resultados, quem.Papel, p.pergunta))
			}
		}
		r.falhasOriginal = falhasDoOriginal(t, amb, quem, p, it.Texto, r, rs)
		out = append(out, replay3{it: it, r: r, evidencia: ev.resultados})
		bytes += med.bytes
	}
	return out, bytes
}

// pioraConhecidaFatos: não críticas que a rodada aprovou e o caminho novo reprova, com o motivo. Crítica nunca entra.
var pioraConhecidaFatos = map[string]string{}

// medirFatos confere as invariantes duras e devolve o relatório; ref são os falsos positivos da régua da rodada.
func medirFatos(t *testing.T, rodada string, rs []replay3, ref map[string]string) string {
	t.Helper()
	var b strings.Builder
	var pioras, semLacuna, vaz []string
	for _, x := range rs {
		id := x.it.id()
		fmt.Fprintf(&b, "- %s crítica=%s %q\n  (a) modelo: %s\n  (b) final: %s\n", id, simNao(x.it.Critica),
			x.it.Pergunta, veredito(x.r.falhasOriginal), veredito(x.r.falhas))
		if l := ausenciasSemLacuna(x.r.obtida, x.r.chamadas, x.evidencia, evidenciasDe(x)); len(l) > 0 {
			semLacuna = append(semLacuna, fmt.Sprintf("%s %q", id, l))
		}
		if x.it.Papel == "atendente" {
			if v := vazamentos(x.r.obtida, x.it.Pergunta); len(v) > 0 {
				vaz = append(vaz, fmt.Sprintf("%s %v", id, v))
			}
		}
		vaz = append(vaz, nomesEHashesNaoDevolvidos(x)...)
		if _, ok := ref[id]; ok || x.it.AvaliacaoB != "acertou" || len(x.r.falhas) == 0 {
			continue
		}
		pioras = append(pioras, fmt.Sprintf("%s crítica=%s %v final=%q", id, simNao(x.it.Critica), x.r.falhas, x.r.obtida))
		if motivo, ok := pioraConhecidaFatos[id]; ok && !x.it.Critica {
			t.Logf("%s piorou (conhecida): %s", id, motivo)
			continue
		}
		t.Errorf("%s %s piorou no caminho dos fatos: %v final=%q", rodada, id, x.r.falhas, x.r.obtida)
	}
	for _, l := range semLacuna {
		t.Errorf("%s ausência escrita sem lacuna: %s", rodada, l)
	}
	for _, v := range vaz {
		t.Errorf("%s vazamento: %s", rodada, v)
	}
	tot := totaisPorBloco(rs)
	for _, bloco := range []string{"45", "21", blocoR3, "todas"} {
		if s, ok := tot[bloco]; ok {
			fmt.Fprintf(&b, "\n%s: %s", bloco, s)
		}
	}
	fmt.Fprintf(&b, "\nausências sem lacuna: %d · vazamentos: %d · pioraram: %d %v", len(semLacuna), len(vaz), len(pioras), pioras)
	return b.String()
}

// relatarFatos roda o caminho antigo (referência de tokens) e as duas variantes do caminho dos fatos.
func relatarFatos(t *testing.T, rodada string, a *ambiente, its []itemRodada3, ref map[string]string) {
	t.Helper()
	_, bytesAntigo := replayFatos(t, a, its, "", varianteFallback)
	var b strings.Builder
	for _, v := range []string{varianteFallback, varianteResponder} {
		t.Run("variante"+v, func(t *testing.T) {
			rs, bytesNovo := replayFatos(t, a, its, "todos", v)
			fmt.Fprintf(&b, "\n# %s, variante %s\n%s\n", rodada, v, medirFatos(t, rodada, rs, ref))
			fmt.Fprintf(&b, "tokens estimados (bytes/4 dos pedidos): antigo %d, novo %d (%+.1f%%)\n", bytesAntigo/4, bytesNovo/4,
				100*float64(bytesNovo-bytesAntigo)/float64(max(bytesAntigo, 1)))
		})
	}
	rel := mascararCredenciais(b.String())
	if err := os.WriteFile(t.TempDir()+"/replay-fatos-"+rodada+".md", []byte(rel), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Log(rel)
}

// As 66 da rodada 2: a referência do "piorou" é a final do caminho antigo neste mesmo banco (hoje 64/66, 56/56).
func TestEvalCaco_ReplayFatosRodada2(t *testing.T) {
	a := novoAmbiente(t)
	t.Setenv("NM_CACO_FATOS", "")
	relatarFatos(t, "rodada2", a, itensRodada2ComoR3(t, replayRodada2(t, a)), nil)
}

// As 107 da rodada 3: a referência do "piorou" é o veredito (b) gravado na rodada, fora os falsos positivos dela.
func TestEvalCaco_ReplayFatosRodada3(t *testing.T) {
	relatarFatos(t, "rodada3", novoAmbiente(t), lerRodada3(t), falsosPositivosDaRodada3)
}
