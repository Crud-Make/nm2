package orquestrador

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Eval da spec 109, no molde do intencao_eval_test.go: com o modelo falso só prova o encanamento; se a pergunta certa vai ao
// coordenador só se mede com o modelo real (NM_EVAL_CLASSIFICADOR_CHAVE). As baterias antigas rodam com ele ligado.
type casoDeCoordenacao struct {
	Conversa  []string
	Dominios  []string
	Principal []string // as áreas principais aceitas, só no coordenador
}

func errosDeCoordenacao(t *testing.T, modelo func(casoDeCoordenacao) ia.Modelo) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "classificador", "coordenador.json"))
	if err != nil {
		t.Fatal(err)
	}
	var casos []casoDeCoordenacao
	if err := json.Unmarshal(b, &casos); err != nil || len(casos) < 20 {
		t.Fatalf("casos: %d, %v", len(casos), err)
	}
	var erradas []string
	for _, c := range casos {
		e, _, err := classificar(t.Context(), modelo(c), casoDeIntencao{Conversa: c.Conversa}.mensagens(), true, true)
		if err != nil || !slices.Contains(c.Dominios, e.dominio) || e.dominio == dominioCoordenador && !slices.Contains(c.Principal, e.principal) {
			erradas = append(erradas, fmt.Sprintf("%s: %s (%s) %v", c.Conversa[len(c.Conversa)-1], e.dominio, e.principal, err))
		}
	}
	return erradas
}

func TestEvalCoordenadorComProvedor(t *testing.T) {
	chave := os.Getenv(envChaveEvalClassificador)
	if chave == "" {
		t.Skipf("eval do coordenador só com %s (custo de IA, fora do CI comum)", envChaveEvalClassificador)
	}
	provedor := ia.NovoOpenAI(chaveFixaClassificador(chave), &http.Client{})
	if erradas := errosDeCoordenacao(t, func(casoDeCoordenacao) ia.Modelo { return provedor }); len(erradas) > 0 {
		t.Errorf("%d perguntas fora do esperado:\n%s", len(erradas), strings.Join(erradas, "\n"))
	}
}

type modeloDeCoordenacao struct{ caso casoDeCoordenacao }

func (m modeloDeCoordenacao) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	for _, regra := range []string{"- coordenador: pergunta que só se responde juntando", "|coordenador|nenhum>", `"principal": "<área ou vazio>"`} {
		if !strings.Contains(p.Estavel, regra) {
			return ia.Resposta{}, fmt.Errorf("prompt do classificador sem %q", regra)
		}
	}
	principal := append(m.caso.Principal, "")[0]
	return ia.Resposta{Texto: fmt.Sprintf(`{"dominio":%q,"confianca":0.9,"principal":%q}`, m.caso.Dominios[0], principal)}, nil
}

func TestEvalCoordenadorHarness(t *testing.T) {
	if e := errosDeCoordenacao(t, func(c casoDeCoordenacao) ia.Modelo { return modeloDeCoordenacao{c} }); len(e) != 0 {
		t.Fatalf("o harness recusa a resposta perfeita:\n%s", strings.Join(e, "\n"))
	}
}

// Desligado, o classificador não conhece o coordenador, nem se o modelo o devolver; lixo na área principal não derruba nada.
func TestClassificar_Coordenador(t *testing.T) {
	conversa := []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "oi"}}
	m := modeloFixo(`{"dominio": "coordenador", "confianca": 0.9, "principal": ["leis"]}`)
	for _, ligado := range []bool{false, true} {
		e, _, err := classificar(t.Context(), m, conversa, false, ligado)
		if err != nil || (e.dominio == dominioCoordenador) != ligado || e.principal != "" {
			t.Errorf("ligado=%v: %+v, %v", ligado, e, err)
		}
	}
	for _, base := range []string{instrucoesDoClassificador, instrucoesComRegistros} {
		com := comCoordenador.Replace(base)
		if strings.Contains(base, dominioCoordenador) || len(com) <= len(base) {
			t.Error("o prompt muda com o coordenador desligado")
		}
		for l := range strings.SplitSeq(base, "\n") { // as linhas das outras áreas não mudam
			if strings.HasPrefix(l, "- ") && !strings.Contains(com, l) {
				t.Errorf("sumiu do prompt: %q", l)
			}
		}
	}
}
