package registros

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Eval com o provedor de verdade (spec 094, Fase 2, item 8), no padrão de legislacao_eval_test.go: só com a chave de
// teste em NM_EVAL_CACO_CHAVE e um TEST_DATABASE_URL de teste (scripts/eval-caco-registros.sh); fora do CI comum.
// O relatório vai para NM_EVAL_RELATORIO (caminho absoluto fora do repositório) ou só para o log.
const (
	envChaveEvalCaco = "NM_EVAL_CACO_CHAVE"
	envRelatorio     = "NM_EVAL_RELATORIO"
)

type chaveFixaCaco string

func (c chaveFixaCaco) Chave(context.Context) string { return string(c) }
func (chaveFixaCaco) Resultado(int)                  {}

// resultadoEval é uma linha do relatório.
type resultadoEval struct {
	p                perguntaEval
	numero           int
	quem             string
	esperada, obtida string
	bloco            string   // "45" (roteiro), "21" (cenários novos) ou "R3" (bloco da rodada 3)
	original         string   // texto final do modelo, antes da conferência do Caco
	falhasOriginal   []string // o texto do modelo com o rodapé do código, conferido pela mesma régua
	trocada          []string // falhas gravadas pelo conferir_resposta quando a resposta foi trocada (nil: não trocou)
	voltas           int      // chamadas ao modelo no turno (nova tentativa incluída)
	chamadas         []ia.Chamada
	registros        []equipe.Registro
	falhas           []string
	uso              ia.Uso
}

// preparavel é o modelo falso: fica sabendo a pergunta antes de cada turno.
type preparavel interface{ preparar(p perguntaEval) }

// gravador é o gancho de teste em volta do modelo: guarda as chamadas pedidas e o último texto do modelo (o original,
// antes de a conferência trocar), sem mexer em produção.
type gravador struct {
	m          ia.Modelo
	chamadas   []ia.Chamada
	resultados []ia.Resultado // os que foram ao modelo, para a leitura do caminho dos fatos remontar as evidências
	texto      string
	voltas     int
}

func (g *gravador) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	g.voltas++
	if n := len(p.Mensagens); n > 0 {
		g.resultados = append(g.resultados, p.Mensagens[n-1].Resultados...)
	}
	r, err := g.m.Conversar(ctx, p)
	g.chamadas = append(g.chamadas, r.Chamadas...)
	if r.Texto != "" {
		g.texto = r.Texto
	}
	return r, err
}

// avaliarCaco roda o roteiro das 45 perguntas.
func avaliarCaco(t *testing.T, a *ambiente, m ia.Modelo) []resultadoEval {
	t.Helper()
	return avaliarLista(t, a, m, perguntasEval, "45")
}

// comRodapeDoCodigo põe no texto do modelo o rodapé que o código acrescentou à resposta final (o rodapé é sempre do
// código, por desenho: o modelo não escreve hash), para medir o modelo pela mesma régua da resposta final.
func comRodapeDoCodigo(original, final string) string {
	if _, rodape := corpoERodape(final); rodape != "" {
		return strings.TrimSpace(original) + "\n\nFontes:\n" + rodape
	}
	return original
}

// falhasDoOriginal mede o texto do modelo; sem resposta final ou sem texto do modelo, o original nunca conta como certo.
func falhasDoOriginal(t *testing.T, a *ambiente, quem sessao.Identidade, p perguntaEval, original string, r resultadoEval, rs []equipe.Registro) []string {
	switch {
	case r.obtida == "" && len(r.falhas) > 0:
		return append([]string{}, r.falhas...)
	case strings.TrimSpace(original) == "":
		return []string{"o modelo não respondeu"}
	}
	return conferirEvalCom(t, a, quem, p, comRodapeDoCodigo(original, r.obtida), rs, r.chamadas)
}

// trocadaDe devolve as falhas da troca gravada pelo conferir_resposta (nil: a resposta do modelo ficou).
func trocadaDe(rs []equipe.Registro) []string {
	for _, r := range rs {
		if r.Ferramenta == FerramentaConferir && r.Motivo == MotivoTrocada {
			var p struct {
				Falhas []string `json:"falhas"`
			}
			_ = json.Unmarshal(r.Parametros, &p)
			return append([]string{}, p.Falhas...)
		}
	}
	return nil
}

// avaliarLista roda as perguntas e confere cada resposta final contra o módulo.
func avaliarLista(t *testing.T, a *ambiente, m ia.Modelo, ps []perguntaEval, bloco string) []resultadoEval {
	t.Helper()
	out := make([]resultadoEval, 0, len(ps))
	for i, p := range ps {
		quem, nome := a.atendente, "atendente"
		if p.admin {
			quem, nome = a.admin, "admin"
		}
		if f, ok := m.(preparavel); ok {
			f.preparar(p)
		}
		var rs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { rs = append(rs, r) })
		r := resultadoEval{p: p, numero: i + 1, quem: nome, bloco: bloco}
		var v *verdade
		if p.consulta != nil {
			x := a.verdadeDe(t, quem, *p.consulta, p.listar)
			v = &x
		}
		r.esperada = esperadaDe(v, p)
		g := &gravador{m: m}
		resp, err := New(a.m, g).ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Agora: agoraEval,
			Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
		r.original, r.chamadas, r.registros, r.voltas, r.trocada = g.texto, g.chamadas, rs, g.voltas, trocadaDe(rs)
		if err != nil {
			r.falhas = []string{"erro: " + err.Error()}
		} else {
			r.obtida, r.uso = resp.Texto, resp.Uso
			r.falhas = conferirEvalCom(t, a, quem, p, resp.Texto, rs, r.chamadas)
			if fatosLigado(quem.TenantID) { // rodada com NM_CACO_FATOS: a resposta é do caminho novo, lida por parte
				evs := evidenciasDaConversa(r.chamadas, g.resultados, quem.Papel, p.pergunta)
				r.falhas = conferirEvalFatos(t, a, quem, p, resp.Texto, rs, r.chamadas, evs)
			}
		}
		r.falhasOriginal = falhasDoOriginal(t, a, quem, p, g.texto, r, rs)
		out = append(out, r)
	}
	return out
}

func TestEvalCacoRegistrosComProvedor(t *testing.T) {
	chave := os.Getenv(envChaveEvalCaco)
	if chave == "" {
		t.Skipf("eval do Caco (registros) só com %s (custo de IA, fora do CI comum)", envChaveEvalCaco)
	}
	a := novoAmbiente(t)
	m := ia.NovoAnthropic(chaveFixaCaco(chave), &http.Client{})
	rs := append(avaliarCaco(t, a, m), avaliarLista(t, a, m, perguntasHoldout, "21")...)
	rs = append(rs, avaliarRodada3(t, a, m)...) // rodada 3: o bloco novo depois das 66, que não mudam
	if quer := 66 + totalR3(); len(rs) != quer {
		t.Fatalf("rodou %d perguntas, queria %d (45 + 21 + %d)", len(rs), quer, totalR3())
	}
	gravarRelatorio(t, os.Getenv(envRelatorio), relatorio(rs))
	if cs := criticasFalhas(rs); len(cs) > 0 {
		t.Errorf("meta de 100%% nas críticas NÃO atingida: %d críticas falharam na resposta final (ver o relatório)", len(cs))
	}
}
