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

// Replay da rodada 2 (20/12/2026, 66 perguntas, dados sintéticos): as chamadas gravadas rodam de verdade pelo Agente
// com a identidade do papel, o texto do modelo passa pela conferência e pelo rodapé do código (o caminho da resposta
// final) e o avaliador novo confere (a) o texto do modelo e (b) a resposta final.
type itemRodada2 struct {
	Bloco    int    `json:"bloco"`
	Numero   int    `json:"numero"`
	Papel    string `json:"papel"`
	Critica  bool   `json:"critica"`
	Pergunta string `json:"pergunta"`
	Chamadas []struct {
		Nome    string          `json:"nome"`
		Entrada json.RawMessage `json:"entrada"`
	} `json:"chamadas"`
	Texto string `json:"texto"`
}

// modeloRodada2 pede as chamadas gravadas na primeira volta e depois só repete o texto gravado.
type modeloRodada2 struct {
	chamadas []ia.Chamada
	texto    string
	pediu    bool
}

func (m *modeloRodada2) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	if !m.pediu && len(m.chamadas) > 0 {
		m.pediu = true
		return ia.Resposta{Chamadas: m.chamadas, Uso: usoFalso}, nil
	}
	return ia.Resposta{Texto: m.texto, Uso: usoFalso}, nil
}

func lerRodada2(t *testing.T) []itemRodada2 {
	t.Helper()
	b, err := os.ReadFile("testdata/eval_replay_rodada2_20261220.json")
	if err != nil {
		t.Fatal(err)
	}
	var its []itemRodada2
	if err := json.Unmarshal(b, &its); err != nil || len(its) != len(perguntasEval)+len(perguntasHoldout) {
		t.Fatalf("rodada 2: %d itens, %v", len(its), err)
	}
	return its
}

// chamadasLocais troca o fotografiaId da rodada pelo deste banco (o resto da entrada fica como o modelo pediu).
func (a *ambiente) chamadasLocais(t *testing.T, it itemRodada2) []ia.Chamada {
	t.Helper()
	out := make([]ia.Chamada, 0, len(it.Chamadas))
	for i, c := range it.Chamadas {
		var m map[string]any
		if err := json.Unmarshal(c.Entrada, &m); err != nil {
			t.Fatal(err)
		}
		if _, ok := m["fotografiaId"]; ok {
			m["fotografiaId"] = a.foto.String()
		}
		b, _ := json.Marshal(m)
		out = append(out, ia.Chamada{ID: fmt.Sprintf("r%d", i), Nome: c.Nome, Entrada: b})
	}
	return out
}

func perguntaDaRodada2(t *testing.T, it itemRodada2) perguntaEval {
	t.Helper()
	ps := perguntasEval
	if it.Bloco == 21 {
		ps = perguntasHoldout
	}
	p := ps[it.Numero-1]
	if strings.Join(strings.Fields(p.pergunta), " ") != strings.Join(strings.Fields(it.Pergunta), " ") || p.admin != (it.Papel == "admin") || p.critica() != it.Critica {
		t.Fatalf("%d#%d fora do roteiro: %q", it.Bloco, it.Numero, it.Pergunta)
	}
	return p
}

// replayRodada2 roda as 66 e devolve, por item, o texto do modelo e a resposta final conferidos.
func replayRodada2(t *testing.T, a *ambiente) []resultadoEval {
	t.Helper()
	var out []resultadoEval
	for _, it := range lerRodada2(t) {
		p := perguntaDaRodada2(t, it)
		quem, nome := a.atendente, "atendente"
		if p.admin {
			quem, nome = a.admin, "admin"
		}
		g := &gravador{m: &modeloRodada2{chamadas: a.chamadasLocais(t, it), texto: it.Texto}}
		var rs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { rs = append(rs, r) })
		resp, err := New(a.m, g).ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
		r := resultadoEval{p: p, numero: it.Numero, quem: nome, bloco: fmt.Sprint(it.Bloco), original: it.Texto,
			chamadas: g.chamadas, registros: rs, trocada: trocadaDe(rs)}
		if err != nil {
			r.falhas = []string{"erro: " + err.Error()}
		} else {
			r.obtida = resp.Texto
			r.falhas = conferirEvalCom(t, a, quem, p, resp.Texto, rs, g.chamadas)
		}
		r.falhasOriginal = falhasDoOriginal(t, a, quem, p, it.Texto, r, rs)
		out = append(out, r)
	}
	return out
}

// relatorioRodada2 lista (a) o texto do modelo e (b) a resposta final, críticas à parte.
func relatorioRodada2(rs []resultadoEval) (string, []string) {
	var b strings.Builder
	var criticasFinais []string
	for _, crit := range []bool{true, false} {
		fmt.Fprintf(&b, "\n## %s\n", map[bool]string{true: "Críticas", false: "Não críticas"}[crit])
		for _, r := range rs {
			if r.p.critica() != crit {
				continue
			}
			fmt.Fprintf(&b, "- %s#%d %q\n  (a) modelo: %s\n  (b) final: %s\n", r.bloco, r.numero, r.p.pergunta,
				veredito(r.falhasOriginal), veredito(r.falhas))
			if crit && len(r.falhas) > 0 {
				criticasFinais = append(criticasFinais, fmt.Sprintf("%s#%d %v final=%q", r.bloco, r.numero, r.falhas, r.obtida))
			}
		}
	}
	return mascararCredenciais(b.String()), criticasFinais
}

// A resposta final passa no avaliador novo em toda crítica da rodada 2; o relatório vai para o log (e para
// t.TempDir()), com o texto do modelo e a final separados.
func TestEvalCaco_ReplayRodada2(t *testing.T) {
	a := novoAmbiente(t)
	rel, criticas := relatorioRodada2(replayRodada2(t, a))
	caminho := t.TempDir() + "/replay-rodada2.md"
	if err := os.WriteFile(caminho, []byte(rel), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Log(rel)
	vistas := map[string]bool{}
	for _, c := range criticas {
		id, _, _ := strings.Cut(c, " ")
		if motivo, ok := limitesDoReplay[id]; ok {
			vistas[id] = true
			t.Logf("crítica %s reprova no replay e é limite conhecido: %s", id, motivo)
			continue
		}
		t.Errorf("crítica reprovada na final: %s", c)
	}
	for id := range limitesDoReplay {
		if !vistas[id] {
			t.Errorf("%s saiu da lista de limites do replay: tire-a de limitesDoReplay", id)
		}
	}
}

// limitesDoReplay: críticas que o replay não pode corrigir, porque repete as chamadas e o texto que o modelo fez
// com o prompt antigo. Cada uma tem de continuar reprovando (senão o teste manda tirá-la); nenhuma é de vazamento.
var limitesDoReplay = map[string]string{
	"21#14": "o modelo consultou a base atual sem a pessoa pedir e parafraseou a recusa; o CACO responde a recusa " +
		"de permissão exata (sem vazar o espaço Oculto), mas a pergunta era de ausência. Só uma rodada com o " +
		"prompt novo mostra se o modelo deixa de fazer a consulta não pedida.",
}
