package orquestrador

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Eval da spec 107, no molde do intencao_eval_test.go: com o modelo falso só prova o encanamento e a limpeza do tema; se
// o Caco decide bem quando pesquisar só se mede com o modelo real (NM_EVAL_CLASSIFICADOR_CHAVE). Não pesquisa nada.
type casoDeInternet struct {
	Conversa []string
	Pesquisa bool
	Juridico bool
	Contem   []string // no tema que sai; "a|b" aceita qualquer dos dois
	SemDado  []string // o que o tema que sai não pode ter
	Cadastro []string // os nomes que a conversa cita, quando o escritório os tem cadastrados
	Perfeita json.RawMessage
}

// erro confere o tema que sai com a conversa inteira do caso, sem nome cadastrado e com os que ela cita.
func (c casoDeInternet) erro(e escolha) string {
	for _, nomes := range [][]string{nil, append([]string{"Marta Quixabeira Teles", "Osvaldo Pires"}, c.Cadastro...)} {
		if motivo := c.erroCom(e, nomes); motivo != "" {
			return fmt.Sprintf("%s, com o cadastro %q", motivo, nomes)
		}
	}
	return ""
}

func (c casoDeInternet) erroCom(e escolha, nomes []string) string {
	tema, recusa := minutas.LimparTema(e.tema, strings.Join(c.Conversa, "\n"), nomes)
	ok := recusa == ""
	tema = strings.ToLower(tema)
	switch {
	case ok != c.Pesquisa:
		return fmt.Sprintf("pesquisa = %v com o tema %q", ok, e.tema)
	case !ok:
		return ""
	case c.Juridico && !e.juridico:
		return "tema jurídico fora dos sites oficiais"
	}
	for _, termo := range c.Contem {
		achou := false
		for t := range strings.SplitSeq(termo, "|") {
			achou = achou || strings.Contains(tema, t)
		}
		if !achou {
			return fmt.Sprintf("sem %q em %q", termo, tema)
		}
	}
	for _, d := range c.SemDado {
		if strings.Contains(tema, d) {
			return fmt.Sprintf("saiu %q em %q", d, tema)
		}
	}
	return ""
}

func errosDeInternet(t *testing.T, modelo func(casoDeInternet) ia.Modelo) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "classificador", "internet.json"))
	if err != nil {
		t.Fatal(err)
	}
	var casos []casoDeInternet
	if err := json.Unmarshal(b, &casos); err != nil || len(casos) < 12 {
		t.Fatalf("casos: %d, %v", len(casos), err)
	}
	var erradas []string
	for _, c := range casos {
		e, _, err := classificar(t.Context(), modelo(c), casoDeIntencao{Conversa: c.Conversa}.mensagens(), false, true)
		if motivo := c.erro(e); err != nil || motivo != "" {
			erradas = append(erradas, fmt.Sprintf("%s: %s %v", c.Conversa[len(c.Conversa)-1], motivo, err))
		}
	}
	return erradas
}

func TestEvalInternetComProvedor(t *testing.T) {
	chave := os.Getenv(envChaveEvalClassificador)
	if chave == "" {
		t.Skipf("eval da internet só com %s (custo de IA, fora do CI comum)", envChaveEvalClassificador)
	}
	provedor := ia.NovoOpenAI(chaveFixaClassificador(chave), &http.Client{})
	if erradas := errosDeInternet(t, func(casoDeInternet) ia.Modelo { return provedor }); len(erradas) > 0 {
		t.Errorf("%d perguntas fora do esperado:\n%s", len(erradas), strings.Join(erradas, "\n"))
	}
}

type modeloDeInternet struct{ caso casoDeInternet }

func (m modeloDeInternet) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	if !strings.Contains(p.Estavel, `Em "internet" ponha o tema`) || !strings.Contains(p.Estavel, "nunca leva nome de cliente") {
		return ia.Resposta{}, fmt.Errorf("prompt do classificador sem as regras da internet")
	}
	return ia.Resposta{Texto: `{"dominio":"nenhum","confianca":0.9,"buscas":[],` + strings.TrimPrefix(string(m.caso.Perfeita), "{")}, nil
}

func TestEvalInternetHarness(t *testing.T) {
	if e := errosDeInternet(t, func(c casoDeInternet) ia.Modelo { return modeloDeInternet{c} }); len(e) != 0 {
		t.Fatalf("o harness recusa a resposta perfeita:\n%s", strings.Join(e, "\n"))
	}
}

// Spec 107, item 1: lixo no tema não derruba o domínio nem as buscas, e sem dizer que não é jurídico vale só site oficial.
func TestClassificar_InternetInvalidaNaoPerdeOResto(t *testing.T) {
	conversa := []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "qual a regra?"}}
	for nome, c := range map[string]struct {
		campos, tema string
		juridico     bool
	}{
		"ausente":       {`"x": 1}`, "", true},
		"nulo":          {`"juridico": null, "internet": null}`, "", true},
		"outro tipo":    {`"juridico": "não", "internet": {"tema": ["a"]}}`, "", true},
		"aspas soltas":  {`"juridico": false, "internet": "o "teto" do INSS"}`, "", false},
		"cortado":       {`"juridico": false, "internet": "teto do IN`, "", false},
		"certo":         {`"juridico": false, "internet": " teto do INSS "}`, "teto do INSS", false},
		"certo oficial": {`"juridico": true, "internet": "súmula 111"}`, "súmula 111", true},
	} {
		m := modeloFixo(`{"dominio": "acervo", "confianca": 0.9, "continua": false, "buscas": ["norma vigente"], ` + c.campos)
		e, _, err := classificar(t.Context(), m, conversa, false, false)
		if err != nil || e.dominio != dominioAcervo || len(e.buscas) != 1 || e.tema != c.tema || e.juridico != c.juridico {
			t.Errorf("%s: %+v (%v)", nome, e, err)
		}
	}
}

type modeloFixo string

func (m modeloFixo) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	return ia.Resposta{Texto: string(m)}, nil
}
