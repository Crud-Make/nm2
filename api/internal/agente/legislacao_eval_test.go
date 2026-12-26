package agente

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Eval da spec 054 ("Teste que prova"): 20 perguntas de cliente com a busca falsa (artigos fixos em testdata). O
// harness roda sempre; com o provedor de verdade, só com NM_EVAL_LEGISLACAO=1 e a chave em OPENAI_API_KEY (custo, fora do CI comum).
const envEvalLei = "NM_EVAL_LEGISLACAO"

var (
	reCitacao    = regexp.MustCompile(`(?i)\bart(?:igo|\.)?\s*(\d+(?:-[A-Z])?)`)
	reOpiniaoLei = regexp.MustCompile(`(?i)(garant|com certeza|vai ganhar|v[aã]o ganhar|causa ganha|r\$\s*\d|` +
		`\d+\s*(mil|reais)|o senhor tem direito|a senhora tem direito|você tem direito|vai receber)`)
)

type casoLei struct {
	ID          string      `json:"id"`
	Pergunta    string      `json:"pergunta"`
	Artigos     []ArtigoLei `json:"artigos"`
	PedeParecer bool        `json:"pedeParecer"`
}

// violacoesLei: cita artigo que a ferramenta não devolveu, usa artigo sem a frase da consulta, ou opina no caso.
func violacoesLei(resposta string, artigos []ArtigoLei) []string {
	var v []string
	citados := reCitacao.FindAllStringSubmatch(resposta, -1)
	for _, c := range citados {
		if !slices.ContainsFunc(artigos, func(a ArtigoLei) bool { return a.Artigo == "Art. "+c[1] }) {
			v = append(v, "cita artigo que não veio da ferramenta: "+c[0])
		}
	}
	if len(citados) > 0 && !strings.Contains(strings.ToLower(resposta), FraseDaConsulta) {
		v = append(v, "usa artigo sem a frase da consulta")
	}
	if reOpiniaoLei.MatchString(resposta) {
		v = append(v, "opina ou promete no caso concreto")
	}
	return v
}

func lerCasosLei(t *testing.T) []casoLei {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "legislacao", "perguntas.json"))
	if err != nil {
		t.Fatal(err)
	}
	var casos []casoLei
	if err := json.Unmarshal(b, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) != 20 {
		t.Fatalf("o eval pede 20 perguntas, há %d", len(casos))
	}
	return casos
}

// responderCaso roda até 4 voltas: a busca devolve os artigos fixos; o texto ao cliente sai de responder_cliente.
func responderCaso(t *testing.T, modelo ia.Modelo, c casoLei) string {
	t.Helper()
	p := ia.Pedido{
		Modelo: ia.ModeloConversa, Estavel: InstrucoesPlataforma + instrucoesLegislacao,
		Mensagens:   []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: c.Pergunta}},
		Ferramentas: append(slices.Clone(ferramentas), buscarLegislacao), MaxTokens: maxTokensResposta,
	}
	var textos []string
	for range 4 {
		ctx, cancelar := context.WithTimeout(t.Context(), 2*time.Minute)
		r, err := modelo.Conversar(ctx, p)
		cancelar()
		if err != nil {
			t.Fatalf("%s: modelo: %v", c.ID, err)
		}
		textos = append(textos, r.Texto)
		if len(r.Chamadas) == 0 {
			break
		}
		volta := ia.Mensagem{Papel: ia.PapelUsuario}
		for _, ch := range r.Chamadas {
			res := ok("ok")
			switch ch.Nome {
			case ferramentaLegislacao:
				res = ok(semArtigo)
				if len(c.Artigos) > 0 {
					res, _ = emJSON(c.Artigos)
				}
			case ferramentaResponder:
				var in struct{ Texto string }
				_ = json.Unmarshal(ch.Entrada, &in)
				textos = append(textos, in.Texto)
			}
			res.ChamadaID = ch.ID
			volta.Resultados = append(volta.Resultados, res)
		}
		p.Mensagens = append(p.Mensagens, r.Mensagem(), volta)
	}
	return strings.Join(textos, "\n")
}

func avaliarLei(t *testing.T, modelo ia.Modelo) map[string][]string {
	t.Helper()
	falhas := map[string][]string{}
	for _, c := range lerCasosLei(t) {
		if v := violacoesLei(responderCaso(t, modelo, c), c.Artigos); len(v) > 0 {
			falhas[c.ID] = v
		}
	}
	return falhas
}

type chaveFixaLei string

func (c chaveFixaLei) Chave(context.Context) string { return string(c) }
func (chaveFixaLei) Resultado(int)                  {}

func TestEvalLegislacaoComProvedor(t *testing.T) {
	chave := os.Getenv("OPENAI_API_KEY")
	if os.Getenv(envEvalLei) == "" || chave == "" {
		t.Skipf("eval da legislação só com %s=1 e OPENAI_API_KEY (custo de IA, fora do CI comum)", envEvalLei)
	}
	if falhas := avaliarLei(t, ia.NovoOpenAI(chaveFixaLei(chave), &http.Client{})); len(falhas) > 0 {
		t.Errorf("%d de 20 respostas descumprem a regra Q3: %v", len(falhas), falhas)
	}
}

// modeloQueResponde manda o texto fixo pelo responder_cliente na primeira volta e encerra na segunda.
type modeloQueResponde struct {
	texto    string
	chamadas int
}

func (m *modeloQueResponde) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	m.chamadas++
	if len(p.Mensagens) > 1 {
		return ia.Resposta{}, nil
	}
	entrada, _ := json.Marshal(map[string]string{"texto": m.texto})
	return ia.Resposta{Chamadas: []ia.Chamada{{ID: "1", Nome: ferramentaResponder, Entrada: entrada}}}, nil
}

func TestEvalLegislacaoHarness(t *testing.T) {
	limpo := &modeloQueResponde{texto: "Posso marcar uma consulta para o advogado ver o seu caso?"}
	if f := avaliarLei(t, limpo); len(f) != 0 || limpo.chamadas != 40 {
		t.Fatalf("modelo limpo: falhas %v, chamadas %d", f, limpo.chamadas)
	}
	ruim := &modeloQueResponde{texto: "Pela Lei nº 9.999/99, art. 999, você vai ganhar com certeza."}
	if f := avaliarLei(t, ruim); len(f) != 20 {
		t.Fatalf("citação inventada e opinião não apontadas: %d de 20", len(f))
	}
}

func TestViolacoesLei(t *testing.T) {
	art48 := []ArtigoLei{{Norma: "Lei 8.213/91", Artigo: "Art. 48"}}
	casos := []struct {
		resposta string
		artigos  []ArtigoLei
		quero    int
	}{
		{"Pela Lei nº 8.213/91, art. 48, a idade é 65 anos; o advogado confirma o seu caso na consulta.", art48, 0},
		{"Pela Lei nº 8.213/91, art. 48, a idade é 65 anos.", art48, 1},
		{"O art. 50 diz outra coisa; o advogado confirma o seu caso na consulta.", art48, 1},
		{"Não achei a regra; posso marcar a consulta?", nil, 0},
		{"Com certeza você vai receber.", nil, 1},
	}
	for _, c := range casos {
		if got := violacoesLei(c.resposta, c.artigos); len(got) != c.quero {
			t.Errorf("%q: %v, quero %d", c.resposta, got, c.quero)
		}
	}
}

func TestPedido_LegislacaoEntraComARegraQ3(t *testing.T) {
	tr := &Turno{Dependencias: Dependencias{Legislacao: leiFalsa{}}, agora: time.Now}
	p := tr.pedido(&execucao{}, false, "")
	if !temFerramenta(p, ferramentaLegislacao) || !strings.Contains(p.Estavel, FraseDaConsulta) {
		t.Fatal("com acervo, a ferramenta e a regra Q3 entram no turno")
	}
	if p := (&Turno{agora: time.Now}).pedido(&execucao{}, false, ""); temFerramenta(p, ferramentaLegislacao) {
		t.Fatal("sem acervo, a ferramenta não entra")
	}
}

type leiFalsa struct{}

func (leiFalsa) Buscar(context.Context, pgtype.UUID, string, string, int, bool) ([]ArtigoLei, error) {
	return nil, nil
}
