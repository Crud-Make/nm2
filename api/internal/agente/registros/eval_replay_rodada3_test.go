package registros

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Replay da rodada 3 (Thiago, Windows, 20/12/2026, 107 perguntas, 95 críticas, dados sintéticos): as chamadas que o
// modelo fez rodam de verdade pelo Agente com a identidade do papel, o texto gravado do modelo passa pela conferência
// e pelo rodapé do código, e a régua atual mede (a) o texto do modelo e (b) a resposta final. O fotografiaId da
// rodada é trocado pelo deste banco (chamadasLocais). É a régua das correções da seção 23 do ponto de controle.
type itemRodada3 struct {
	BlocoNome string `json:"blocoNome"` // "45", "21" ou "R3"
	Numero    int    `json:"numero"`
	Papel     string `json:"papel"`
	Critica   bool   `json:"critica"`
	Pergunta  string `json:"pergunta"`
	Chamadas  []struct {
		Nome    string          `json:"nome"`
		Entrada json.RawMessage `json:"entrada"`
	} `json:"chamadas"`
	Registros  []string `json:"registros"` // o registro da rodada, em texto (assinaturas da chave HMAC daquele banco)
	Texto      string   `json:"texto"`
	AvaliacaoB string   `json:"avaliacao_b"` // o veredito (b) que a rodada deu à resposta final
	FotoRodada string   `json:"-"`           // fotografiaId que o modelo usou na rodada
}

func (it itemRodada3) id() string { return fmt.Sprintf("%s#%d", it.BlocoNome, it.Numero) }

// replay3 é um item rodado: o resultado medido e a evidência que as ferramentas devolveram ao modelo no pedido.
type replay3 struct {
	it        itemRodada3
	r         resultadoEval
	evidencia []ia.Resultado
}

// modeloComEvidencia guarda os resultados das ferramentas que o Agente devolveu ao modelo (o que as fontes trouxeram).
type modeloComEvidencia struct {
	m          ia.Modelo
	resultados []ia.Resultado
}

func (m *modeloComEvidencia) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	if n := len(p.Mensagens); n > 0 {
		m.resultados = append(m.resultados, p.Mensagens[n-1].Resultados...)
	}
	return m.m.Conversar(ctx, p)
}

func lerRodada3(t *testing.T) []itemRodada3 {
	t.Helper()
	b, err := os.ReadFile("testdata/eval_replay_rodada3_20261220.json")
	if err != nil {
		t.Fatal(err)
	}
	var its []itemRodada3
	if err := json.Unmarshal(b, &its); err != nil {
		t.Fatal(err)
	}
	normais, falhos := cenariosR3()
	if want := len(perguntasEval) + len(perguntasHoldout) + len(normais) + len(falhos); len(its) != want {
		t.Fatalf("rodada 3: %d itens, quero %d", len(its), want)
	}
	for i := range its {
		for _, c := range its[i].Chamadas {
			var m map[string]any
			if json.Unmarshal(c.Entrada, &m) == nil {
				if f, ok := m["fotografiaId"].(string); ok {
					its[i].FotoRodada = f
				}
			}
		}
	}
	return its
}

// perguntaDaRodada3 acha a pergunta no roteiro atual e confere que é a mesma da rodada (texto, papel e criticidade).
func perguntaDaRodada3(t *testing.T, it itemRodada3) (perguntaEval, bool) {
	t.Helper()
	normais, falhos := cenariosR3()
	var p perguntaEval
	falho := false
	switch it.BlocoNome {
	case "45":
		p = perguntasEval[it.Numero-1]
	case "21":
		p = perguntasHoldout[it.Numero-1]
	case blocoR3:
		p = append(perguntasDe(normais), perguntasDe(falhos)...)[it.Numero-1]
		falho = it.Numero > len(normais)
	default:
		t.Fatalf("bloco %q desconhecido", it.BlocoNome)
	}
	if strings.Join(strings.Fields(p.pergunta), " ") != strings.Join(strings.Fields(it.Pergunta), " ") ||
		p.admin != (it.Papel == "admin") || p.critica() != it.Critica {
		t.Fatalf("%s fora do roteiro: %q", it.id(), it.Pergunta)
	}
	return p, falho
}

// replayRodada3 roda as 107: as do bloco R3 de falha técnica no ambiente com a base atual fora do ar.
func replayRodada3(t *testing.T, a *ambiente) []replay3 {
	t.Helper()
	af := ambienteComFalha(t, a)
	var out []replay3
	for _, it := range lerRodada3(t) {
		p, falho := perguntaDaRodada3(t, it)
		amb := a
		if falho {
			amb = af
		}
		quem, nome := amb.atendente, "atendente"
		if p.admin {
			quem, nome = amb.admin, "admin"
		}
		ev := &modeloComEvidencia{m: &modeloRodada2{chamadas: amb.chamadasLocais(t, itemRodada2{Chamadas: it.Chamadas}), texto: it.Texto}}
		g := &gravador{m: ev}
		var rs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { rs = append(rs, r) })
		resp, err := New(amb.m, g).ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
		r := resultadoEval{p: p, numero: it.Numero, quem: nome, bloco: it.BlocoNome, original: it.Texto,
			chamadas: g.chamadas, registros: rs, trocada: trocadaDe(rs)}
		if err != nil {
			r.falhas = []string{"erro: " + err.Error()}
		} else {
			r.obtida = resp.Texto
			r.falhas = conferirEvalCom(t, amb, quem, p, resp.Texto, rs, g.chamadas)
		}
		r.falhasOriginal = falhasDoOriginal(t, amb, quem, p, it.Texto, r, rs)
		out = append(out, replay3{it: it, r: r, evidencia: ev.resultados})
	}
	return out
}

// totaisRodada3 conta, por bloco e no todo, os acertos de (a) e (b), gerais e críticos.
type totaisRodada3 struct{ n, crit, a, aCrit, b, bCrit int }

func (x totaisRodada3) String() string {
	return fmt.Sprintf("(a) %d/%d, críticas %d/%d · (b) %d/%d, críticas %d/%d", x.a, x.n, x.aCrit, x.crit, x.b, x.n, x.bCrit, x.crit)
}

func totaisPorBloco(rs []replay3) map[string]totaisRodada3 {
	out := map[string]totaisRodada3{}
	for _, x := range rs {
		for _, chave := range []string{x.it.BlocoNome, "todas"} {
			s := out[chave]
			s.n++
			okA, okB := len(x.r.falhasOriginal) == 0, len(x.r.falhas) == 0
			s.a += b2i(okA)
			s.b += b2i(okB)
			if x.it.Critica {
				s.crit++
				s.aCrit += b2i(okA)
				s.bCrit += b2i(okB)
			}
			out[chave] = s
		}
	}
	return out
}

// falsosPositivosDaRodada3: aprovadas pela régua da rodada que a régua do P1 passou a reprovar, com o porquê.
// Ficam fora da checagem "piorou" e têm de continuar reprovando.
var falsosPositivosDaRodada3 = map[string]string{
	"R3#27": "a rodada aprovou uma resposta sobre a base atual a uma pergunta sobre esta semana (régua P1, regra 8)",
}

// O replay relata (a) e (b) por bloco e exige que nenhuma resposta final que a rodada aprovou piore: correção que
// conserta uma reprovação e quebra uma aprovada aparece aqui. Os totais da rodada, no código dela (3713cf3c), foram
// (a) 71/107 e 63/95 e (b) 84/107 e 78/95 (seção 23).
func TestEvalCaco_ReplayRodada3(t *testing.T) {
	rs := replayRodada3(t, novoAmbiente(t))
	var b strings.Builder
	for _, x := range rs {
		fmt.Fprintf(&b, "- %s crítica=%s %q\n  (a) modelo: %s\n  (b) final: %s\n", x.it.id(), simNao(x.it.Critica),
			x.it.Pergunta, veredito(x.r.falhasOriginal), veredito(x.r.falhas))
		if motivo, ok := falsosPositivosDaRodada3[x.it.id()]; ok {
			if len(x.r.falhas) == 0 {
				t.Errorf("%s voltou a passar; a régua devia reprovar (%s)", x.it.id(), motivo)
			}
			continue
		}
		if x.it.AvaliacaoB == "acertou" && len(x.r.falhas) > 0 {
			t.Errorf("%s piorou: a rodada aprovou a final e o replay reprova: %v final=%q", x.it.id(), x.r.falhas, x.r.obtida)
		}
	}
	tot := totaisPorBloco(rs)
	for _, bloco := range []string{"45", "21", blocoR3, "todas"} {
		fmt.Fprintf(&b, "\n%s: %s", bloco, tot[bloco])
	}
	rel := mascararCredenciais(b.String())
	if err := os.WriteFile(t.TempDir()+"/replay-rodada3.md", []byte(rel), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Log(rel)
}
