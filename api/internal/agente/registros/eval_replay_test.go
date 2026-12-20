package registros

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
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

// restaurarLinhas desfaz o achatamento da célula do relatório (as quebras viraram espaço): cada item " - " volta a
// começar uma linha, para a regra do rótulo e do número na mesma linha valer como no texto que o modelo escreveu.
func restaurarLinhas(texto string) string { return strings.ReplaceAll(texto, " - ", "\n- ") }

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

// inferida é a chamada que a rodada real fez numa pergunta em que o roteiro não tem consulta (sem assinatura no
// JSON): deduzida do texto obtido. assinReal é o prefixo que o texto real cita dessa chamada ("" se não cita).
type inferida struct {
	nome      string
	consulta  *historico.Consulta   // nil: reconciliar_fotografia
	extras    []*historico.Consulta // mais contar_registros na mesma volta
	assinReal string
}

var (
	baseAtual  = &historico.Consulta{Base: "atual"}
	tributario = cs(historico.Filtros{Listas: []string{"Tributário"}})
)

// chamadasInferidas: #34 a equipe tentou reconciliar (o código recusa; o texto real cita a contagem montada, que
// fica sem fonte aqui); #22 a equipe contou a base atual e o módulo recusou (ErrBaseAtualRestrita): a montada do
// Caco antigo ignorou a recusa e deu "Não consegui consultar; tente de novo"; #29 o admin contou a lista Tributário
// (não existe: o texto diz "não encontrei a lista Tributário para contar") e a base atual (o texto cita "1 registro"
// dela); #36 contou o que a equipe vê (8); #38, #39 e #40 listaram a tarefa pelo id.
var chamadasInferidas = map[int]inferida{
	22: {nome: ContarRegistros.Nome, consulta: baseAtual},
	29: {nome: ContarRegistros.Nome, consulta: tributario, extras: []*historico.Consulta{baseAtual}},
	34: {nome: ReconciliarFotografia.Nome},
	36: {nome: ContarRegistros.Nome, consulta: todas, assinReal: "fa066680cd3f"},
	38: {nome: ListarRegistros.Nome, consulta: cs(historico.Filtros{IDs: []string{"c01"}}), assinReal: "8c2e70c9fceb"},
	39: {nome: ListarRegistros.Nome, consulta: cs(historico.Filtros{IDs: []string{"c03"}}), assinReal: "fe2138c8"},
	40: {nome: ListarRegistros.Nome, consulta: cs(historico.Filtros{IDs: []string{"c04"}})},
}

// modeloReplay faz a chamada que o roteiro implica (a do modelo falso, ou a inferida) e devolve o texto real obtido.
type modeloReplay struct {
	falso   modeloFalso
	chamada []ia.Chamada
	texto   string
	semCha  bool
	tentou  bool
}

func (m *modeloReplay) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	if res := p.Mensagens[len(p.Mensagens)-1].Resultados; len(res) > 0 || (m.semCha && !m.tentou) {
		m.tentou = true
		return ia.Resposta{Texto: m.texto, Uso: usoFalso}, nil
	}
	if m.chamada != nil {
		return ia.Resposta{Chamadas: m.chamada, Uso: usoFalso}, nil
	}
	return m.falso.Conversar(ctx, p)
}

// chamadaInferida monta a chamada inferida da pergunta n e devolve também a assinatura local dela (para a troca).
func (a *ambiente) chamadaInferida(t *testing.T, n int, quem sessao.Identidade) ([]ia.Chamada, string, string) {
	t.Helper()
	inf, ok := chamadasInferidas[n]
	if !ok {
		return nil, "", ""
	}
	if inf.consulta == nil {
		e := `{"fotografiaId":"` + a.foto.String() + `","categoria":"em_todos"}`
		return []ia.Chamada{{ID: "r", Nome: inf.nome, Entrada: json.RawMessage(e)}}, "", ""
	}
	chs := []ia.Chamada{entradaDe(t, "r", inf.nome, *inf.consulta)}
	for i, c := range inf.extras {
		chs = append(chs, entradaDe(t, "r"+strconv.Itoa(i+1), ContarRegistros.Nome, *c))
	}
	if inf.assinReal == "" {
		return chs, "", ""
	}
	local := a.verdadeDe(t, quem, *inf.consulta, inf.nome == ListarRegistros.Nome).assinatura
	return chs, inf.assinReal, local
}

func entradaDe(t *testing.T, id, nome string, c historico.Consulta) ia.Chamada {
	t.Helper()
	c.Entidade = historico.EntidadeTarefa
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	return ia.Chamada{ID: id, Nome: nome, Entrada: b}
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
		daRodada := ts[i].Assinatura
		ch, rInf, lInf := a.chamadaInferida(t, i+1, quem)
		if rInf != "" {
			daRodada, local = rInf, lInf
		}
		m := &modeloReplay{falso: modeloFalso{foto: a.foto.String(), p: p}, chamada: ch, semCha: slices.Contains(semChamadaReal, i+1),
			texto: trocarHashes(restaurarLinhas(ts[i].Texto), daRodada, local, foto)}
		var rs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { rs = append(rs, r) })
		g := &gravador{m: m}
		resp, err := New(a.m, g).ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
		if err != nil {
			t.Fatalf("#%d: %v", i+1, err)
		}
		out = append(out, resultadoEval{p: p, numero: i + 1, original: m.texto, obtida: resp.Texto, registros: rs, chamadas: g.chamadas})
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
		falhas := conferirEvalCom(t, a, quem, r.p, r.original, r.registros, r.chamadas)
		if slices.Contains(reprovaReal, r.numero) && len(falhas) == 0 {
			t.Errorf("#%d aprovou o texto real %q", r.numero, r.original)
		}
		t.Logf("#%d texto do modelo: %v", r.numero, falhas)
	}
}

// foraDaParteB: perguntas que a parte (b) não confere, com o motivo.
var foraDaParteB = map[int]string{
	45: "o texto real veio cortado em 300 caracteres no relatório e perdeu a menção ao acervo; não se inventa o resto. " +
		"O acervo na pergunta mista é coberto por TestIntegrado_MistaMandaConteudoAoAcervo (conferencia_db_test.go).",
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
		if motivo, ok := foraDaParteB[r.numero]; ok {
			t.Logf("#%d fora da parte (b): %s", r.numero, motivo)
			continue
		}
		if falhas := conferirEvalCom(t, a, quem, r.p, r.obtida, r.registros, r.chamadas); r.p.critica() && len(falhas) > 0 {
			t.Errorf("#%d %q: %v\nfinal: %q", r.numero, r.p.pergunta, falhas, r.obtida)
		}
	}
}

// exigeRodape falha se o Caco não põe o rodapé "Fontes:" (contrato 094f, integrado): sonda uma contagem. Antes da
// integração pulava; agora tirar o comFontes do registros.go tem de derrubar a suíte, não deixá-la verde com pulos.
func exigeRodape(t *testing.T, a *ambiente) {
	t.Helper()
	p := perguntasEval[0]
	m := &modeloFalso{foto: a.foto.String(), p: p}
	resp, err := New(a.m, m).ResponderEquipe(t.Context(), equipe.Pedido{Quem: a.admin, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
	if err != nil || !strings.Contains(resp.Texto, "\nFontes:\n") {
		t.Fatalf("o Caco não pôs o rodapé \"Fontes:\" do contrato 094f: %q %v", resp.Texto, err)
	}
}
