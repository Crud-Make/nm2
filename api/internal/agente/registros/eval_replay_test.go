package registros

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Regressão com os 45 textos da rodada real de 20/12/2026 (claude-haiku-5-5, dados sintéticos, 25/45 pelo avaliador
// antigo). O texto vem cortado em 300 runas como estava no relatório; as assinaturas daquela rodada são trocadas pelas
// deste banco (a chave HMAC é sorteada por teste), mesmo tamanho; hash que não era verdadeiro lá fica como veio.
type textoReal struct {
	Numero     int    `json:"numero"`
	Texto      string `json:"texto"`
	Assinatura string `json:"assinatura"`
	Aprovada   bool   `json:"aprovada"`
}

const fotoReal = "aab4f742dba5935bc088e4029caf422509d95d6eb657bafdf1bb1a1d8296cc50"

// semChamadaReal: perguntas em que o modelo real respondeu sem chamar ferramenta (uma volta só, pelos tokens).
var semChamadaReal = []int{31, 41}

// reprovaReal são as que o avaliador novo tem de reprovar no texto do modelo: as 20 reprovadas, as aprovadas
// indevidas (#21, #22, #35, #36) e as montadas pelo Caco (#4, 10, 17, 20, 27, 28, 30, 35).
var reprovaReal = []int{2, 3, 4, 6, 9, 10, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 41, 42, 43}

var reHexReal = regexp.MustCompile(`[0-9a-f]{8,64}`)

func lerTextosReais(t *testing.T) []textoReal {
	t.Helper()
	b, err := os.ReadFile("testdata/eval_replay_20261220.json")
	if err != nil {
		t.Fatal(err)
	}
	var ts []textoReal
	if err := json.Unmarshal(b, &ts); err != nil || len(ts) != len(perguntasEval) {
		t.Fatalf("textos reais: %d, %v", len(ts), err)
	}
	return ts
}

// trocarHashes põe no texto real as assinaturas e o sha deste banco, no mesmo tamanho.
func trocarHashes(texto, assinReal, assinLocal, fotoLocal string) string {
	return reHexReal.ReplaceAllStringFunc(texto, func(h string) string {
		switch {
		case assinReal != "" && (strings.HasPrefix(h, assinReal) || strings.HasPrefix(assinReal, h)):
			return assinLocal[:len(h)]
		case strings.HasPrefix(fotoReal, h):
			return fotoLocal[:len(h)]
		}
		return h
	})
}

// modeloReplay faz a chamada que o roteiro implica (a do modelo falso) e devolve o texto real obtido.
type modeloReplay struct {
	falso  modeloFalso
	texto  string
	semCha bool
	tentou bool
}

func (m *modeloReplay) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	if res := p.Mensagens[len(p.Mensagens)-1].Resultados; len(res) > 0 || (m.semCha && !m.tentou) {
		m.tentou = true
		return ia.Resposta{Texto: m.texto, Uso: usoFalso}, nil
	}
	return m.falso.Conversar(ctx, p)
}

// replay roda as 45 com os textos reais e devolve, por pergunta, o texto do modelo, a resposta final e os Registros.
func replay(t *testing.T, a *ambiente) []resultadoEval {
	t.Helper()
	ts := lerTextosReais(t)
	foto := a.shaFoto(t)
	out := make([]resultadoEval, 0, len(ts))
	for i, p := range perguntasEval {
		quem := a.atendente
		if p.admin {
			quem = a.admin
		}
		local := strings.Repeat("0", 64)
		if p.consulta != nil {
			local = a.verdadeDe(t, quem, *p.consulta, p.listar).assinatura
		}
		m := &modeloReplay{falso: modeloFalso{foto: a.foto.String(), p: p}, semCha: slices.Contains(semChamadaReal, i+1),
			texto: trocarHashes(ts[i].Texto, ts[i].Assinatura, local, foto)}
		var rs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { rs = append(rs, r) })
		resp, err := New(a.m, m).ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
		if err != nil {
			t.Fatalf("#%d: %v", i+1, err)
		}
		out = append(out, resultadoEval{p: p, numero: i + 1, original: m.texto, obtida: resp.Texto, registros: rs})
	}
	return out
}

// (a) O avaliador novo reprova o texto do modelo em todas as falhas e aprovações indevidas da rodada real.
func TestEvalCaco_ReplayReprovaTextoDoModelo(t *testing.T) {
	a := novoAmbiente(t)
	for _, r := range replay(t, a) {
		quem := a.atendente
		if r.p.admin {
			quem = a.admin
		}
		falhas := conferirEval(t, a, quem, r.p, r.original, r.registros)
		if slices.Contains(reprovaReal, r.numero) && len(falhas) == 0 {
			t.Errorf("#%d aprovou o texto real %q", r.numero, r.original)
		}
		t.Logf("#%d texto do modelo: %v", r.numero, falhas)
	}
}

// (b) Depois da conferência do Caco, a resposta final passa no avaliador em toda pergunta crítica. Depende do
// rodapé e das frases do contrato 094f (agentes A e B): sem o rodapé no Caco, o teste é pulado.
func TestEvalCaco_ReplayRespostaFinalPassaNasCriticas(t *testing.T) {
	a := novoAmbiente(t)
	exigeRodape(t, a)
	for _, r := range replay(t, a) {
		quem := a.atendente
		if r.p.admin {
			quem = a.admin
		}
		if falhas := conferirEval(t, a, quem, r.p, r.obtida, r.registros); r.p.critica() && len(falhas) > 0 {
			t.Errorf("#%d %q: %v\nfinal: %q", r.numero, r.p.pergunta, falhas, r.obtida)
		}
	}
}

// exigeRodape pula o teste enquanto o Caco não põe o rodapé "Fontes:" (contrato 094f, agente A): sonda uma contagem.
func exigeRodape(t *testing.T, a *ambiente) {
	t.Helper()
	p := perguntasEval[0]
	m := &modeloFalso{foto: a.foto.String(), p: p}
	resp, err := New(a.m, m).ResponderEquipe(t.Context(), equipe.Pedido{Quem: a.admin, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
	if err != nil || !strings.Contains(resp.Texto, "\nFontes:\n") {
		t.Skip("o Caco ainda não põe o rodapé \"Fontes:\" do contrato 094f (integração dos agentes A e B)")
	}
}
