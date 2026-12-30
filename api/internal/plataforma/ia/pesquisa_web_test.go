package ia

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// marca é a url_citation do trecho, com os índices em code points, como a referência define.
func marca(t *testing.T, texto, trecho, url, titulo string) string {
	t.Helper()
	antes, _, achou := strings.Cut(texto, trecho)
	if !achou {
		t.Fatalf("trecho %q fora do texto", trecho)
	}
	inicio := utf8.RuneCountInString(antes)
	return fmt.Sprintf(`{"type":"url_citation","start_index":%d,"end_index":%d,"url":%q,"title":%q}`,
		inicio, inicio+utf8.RuneCountInString(trecho), url, titulo)
}

func TestConversar_PesquisaWeb(t *testing.T) {
	const (
		stj      = "https://stj.jus.br/a?utm_source=openai"
		planalto = "https://planalto.gov.br/lei?art=206&utm_source=openai"
		texto    = "⚖️ A prescrição é de cinco anos ([stj.jus.br](" + stj + ")), conforme a legislação ([planalto.gov.br](" + planalto + "))."
	)
	corpo := `{"status":"completed","output":[
{"type":"web_search_call","id":"ws_1","status":"completed","action":{"type":"search","queries":["prazo prescricional"]}},
{"type":"web_search_call","id":"ws_2","status":"completed","action":{"type":"open_page","url":"https://stj.jus.br/a"}},
{"type":"web_search_call","id":"ws_3","status":"failed","action":{"type":"search","queries":["outra"]}},
{"type":"message","phase":"final_answer","content":[{"type":"output_text","text":` + fmt.Sprintf("%q", texto) + `,"annotations":[` +
		marca(t, texto, "([planalto.gov.br]("+planalto+"))", planalto, "Código Civil") + "," +
		marca(t, texto, "([stj.jus.br]("+stj+"))", stj, "STJ") + `]}]}],
"usage":{"input_tokens":100000,"output_tokens":0}}`
	r, err := servidor(t, http.StatusOK, corpo, nil).Conversar(t.Context(), pedidoSimples())
	if err != nil {
		t.Fatal(err)
	}
	if r.Texto != "⚖️ A prescrição é de cinco anos, conforme a legislação." {
		t.Errorf("texto = %q, quero sem a marca dos links", r.Texto)
	}
	fontes := []Citacao{{URL: "https://stj.jus.br/a", Titulo: "STJ"}, {URL: "https://planalto.gov.br/lei?art=206", Titulo: "Código Civil"}}
	if !reflect.DeepEqual(r.Citacoes, fontes) {
		t.Errorf("citações = %+v, quero %+v, na ordem do texto", r.Citacoes, fontes)
	}
	// 100 mil de entrada = 1 centavo, mais as 2 buscas; a página aberta não é cobrada.
	if !r.BuscaFalhou || r.Uso.BuscasWeb != 2 || math.Abs(r.Uso.CustoCentavos-3) > 1e-9 {
		t.Errorf("busca falhou = %v, buscas = %d, custo = %v; quero true, 2 e 3", r.BuscaFalhou, r.Uso.BuscasWeb, r.Uso.CustoCentavos)
	}
	if quero := []string{"prazo prescricional", "outra"}; !reflect.DeepEqual(r.TermosWeb, quero) {
		t.Errorf("termos = %q, quero %q: a página aberta não é termo", r.TermosWeb, quero)
	}
}

// Spec 115, item 12b: o provedor pode mandar vários termos na mesma busca, só o campo antigo (query) ou nenhum; na recusa eles vêm
// junto com o erro.
func TestConversar_TermosDaBusca(t *testing.T) {
	const recusa = `{"type":"message","content":[{"type":"refusal","refusal":"não posso"}]}`
	casos := map[string]struct {
		itens string
		quero []string
		erro  error
	}{
		"vários":            {`{"type":"web_search_call","action":{"type":"search","query":"a","queries":["a","b"]}}`, []string{"a", "b"}, nil},
		"só o campo antigo": {`{"type":"web_search_call","action":{"type":"search","query":"a"}}`, []string{"a"}, nil},
		"não disse":         {`{"type":"web_search_call","action":{"type":"search"}}`, nil, nil},
		"dentro da página":  {`{"type":"web_search_call","action":{"type":"find_in_page","pattern":"prazo"}}`, nil, nil},
		"recusou":           {`{"type":"web_search_call","action":{"type":"search","queries":["a"]}},` + recusa, []string{"a"}, ErrRecusado},
	}
	for nome, c := range casos {
		r, err := servidor(t, http.StatusOK, `{"status":"completed","output":[`+c.itens+`]}`, nil).Conversar(t.Context(), pedidoSimples())
		if !errors.Is(err, c.erro) || !reflect.DeepEqual(r.TermosWeb, c.quero) {
			t.Errorf("%s: termos = %q, erro = %v; quero %q, %v", nome, r.TermosWeb, err, c.quero, c.erro)
		}
	}
}

// A marca interna sai depois da url_citation: antes, os índices da anotação cairiam em outro trecho.
func TestConversar_MarcaInternaNaoTiraAAnotacaoDoLugar(t *testing.T) {
	const (
		link  = "([stj.jus.br](https://stj.jus.br/a))"
		texto = "Está no contrato.\ue200cite\ue202Contrato.pdf\ue201 O prazo é de cinco anos \ue200cite\ue202turn0search0\ue201 " + link + ", salvo exceção."
	)
	corpo := `{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":` + fmt.Sprintf("%q", texto) +
		`,"annotations":[` + marca(t, texto, link, "https://stj.jus.br/a", "STJ") + `]}]}]}`
	r, err := servidor(t, http.StatusOK, corpo, nil).Conversar(t.Context(), pedidoSimples())
	if err != nil {
		t.Fatal(err)
	}
	if quero := "Está no contrato. (Contrato.pdf) O prazo é de cinco anos, salvo exceção."; r.Texto != quero || len(r.Citacoes) != 1 {
		t.Errorf("texto = %q com %d citações, quero %q com 1", r.Texto, len(r.Citacoes), quero)
	}
}

func TestSemMarcaInterna(t *testing.T) {
	casos := map[string][2]string{
		"sem marca":              {"Dois  espaços (e parênteses) ficam.\n- item", "Dois  espaços (e parênteses) ficam.\n- item"},
		"nome de arquivo":        {"Vence em maio \ue200cite\ue202Contrato (1).pdf\ue201.", "Vence em maio (Contrato (1).pdf)."},
		"referência interna":     {"Vence em maio \ue200cite\ue202turn0search0\ue201 mesmo.", "Vence em maio mesmo."},
		"interna em parênteses":  {"Vence em maio (\ue200cite\ue202turn0file1\ue202L8-L13\ue201).", "Vence em maio."},
		"legível com interna":    {"Vence\ue200cite\ue202turn0file1\ue202Ata da reunião\ue202RG.pdf\ue201", "Vence (Ata da reunião, RG.pdf)"},
		"id da fonte":            {"Vence\ue200cite\ue202019b2c7e-1111-7222-8333-444455556666\ue201.", "Vence."},
		"duas seguidas":          {"Vence\ue200cite\ue202a.pdf\ue201\ue200cite\ue202turn1search2\ue201.", "Vence (a.pdf)."},
		"aberta no fim":          {"Vence em maio \ue200cite\ue202Contra", "Vence em maio"},
		"aberta no meio":         {"Vence \ue200cite\ue202a.pdf\nOutra linha", "Vencecitea.pdf\nOutra linha"},
		"caractere solto no fim": {"Vence.\ue201", "Vence."},
	}
	for nome, c := range casos {
		if got := semMarcaInterna(c[0]); got != c[1] {
			t.Errorf("%s: %q, quero %q", nome, got, c[1])
		}
	}
}

func TestConversar_PedidoComPesquisaWeb(t *testing.T) {
	p := pedidoSimples()
	p.PesquisaWeb, p.DominiosWeb = true, []string{"stj.jus.br", "planalto.gov.br"}
	corpo := enviado(t, p)
	igualJSON(t, "tools com sites", corpo["tools"], `[{"type":"web_search","filters":{"allowed_domains":["stj.jus.br","planalto.gov.br"]},
		"user_location":{"type":"approximate","country":"BR"}}]`)
	if corpo["max_tool_calls"] != float64(MaxBuscasWeb) {
		t.Errorf("max_tool_calls = %v, quero %d", corpo["max_tool_calls"], MaxBuscasWeb)
	}
	p.DominiosWeb = nil
	igualJSON(t, "tools sem sites", enviado(t, p)["tools"], `[{"type":"web_search","user_location":{"type":"approximate","country":"BR"}}]`)
	p.PesquisaWeb = false
	corpo = enviado(t, p)
	for _, campo := range []string{"tools", "max_tool_calls"} {
		if v, tem := corpo[campo]; tem {
			t.Errorf("sem pesquisa, %s = %v; quero ausente", campo, v)
		}
	}
}

func TestSemMarcas_IndiceForaDoTextoNaoTiraNada(t *testing.T) {
	const texto = "ação [a] fim" // a marca vai de 5 a 8
	casos := map[string]struct {
		marcas []anotacao
		quero  string
	}{
		"certa":             {[]anotacao{{Start: 5, End: 8}}, "ação fim"},
		"repetida":          {[]anotacao{{Start: 5, End: 8}, {Start: 5, End: 8}}, "ação fim"},
		"no fim do texto":   {[]anotacao{{Start: 8, End: 12}}, "ação [a]"},
		"fim depois do fim": {[]anotacao{{Start: 5, End: 13}}, texto},
		"começo negativo":   {[]anotacao{{Start: -1, End: 3}}, texto},
		"invertida":         {[]anotacao{{Start: 8, End: 5}}, texto},
		"muito longe":       {[]anotacao{{Start: 900, End: 990}}, texto},
	}
	for nome, c := range casos {
		for i := range c.marcas {
			c.marcas[i].Type = "url_citation"
		}
		got, fontes := semMarcas(texto, c.marcas)
		if got != c.quero || len(fontes) != len(c.marcas) {
			t.Errorf("%s: texto = %q com %d fontes, quero %q com %d", nome, got, len(fontes), c.quero, len(c.marcas))
		}
	}
}

func TestSemUTM(t *testing.T) {
	casos := map[string]string{
		"https://a.br/x?utm_source=openai":          "https://a.br/x",
		"https://a.br/x?b=2&utm_source=openai&a=1":  "https://a.br/x?b=2&a=1",
		"https://a.br/x?utm_source=chatgpt.com#sec": "https://a.br/x#sec",
		"https://a.br/x?b=a%E7%E3o":                 "https://a.br/x?b=a%E7%E3o",
		"://quebrado?utm_source=openai":             "://quebrado?utm_source=openai",
	}
	for endereco, quero := range casos {
		if got := semUTM(endereco); got != quero {
			t.Errorf("semUTM(%q) = %q, quero %q", endereco, got, quero)
		}
	}
}

func TestConversar_PesquisaWebDesligadaNaConta(t *testing.T) {
	p := pedidoSimples()
	p.PesquisaWeb = true
	casos := map[string]error{
		"Web search is not enabled for this organization.":        ErrPesquisaWebDesligada,
		"Hosted tool 'web_search' is not supported on this model": ErrPesquisaWebDesligada,
		"Invalid 'max_output_tokens': integer above maximum":      ErrPedidoInvalido,
	}
	for mensagem, quero := range casos {
		o := servidor(t, http.StatusBadRequest, fmt.Sprintf(`{"error":{"type":"invalid_request_error","code":null,"message":%q}}`, mensagem), nil)
		if _, err := o.Conversar(t.Context(), p); !errors.Is(err, quero) {
			t.Errorf("%s: erro = %v, quero %v", mensagem, err, quero)
		}
	}
}

// Spec 107, item 6: só vira link a página http(s), sem credencial no endereço e sem repetir.
func TestFontes(t *testing.T) {
	cs := []Citacao{{URL: "https://a.gov.br/1", Titulo: " Um "}, {URL: "https://a.gov.br/1", Titulo: "repetida"}, {URL: "javascript:alert(1)"},
		{URL: "ftp://a.gov.br/x"}, {URL: "https://fulano@a.gov.br/"}, {URL: "https:///sem-site"}, {URL: "/tarefas"},
		{URL: "http://b.org"}, {URL: "https://c.org", Titulo: "a mais"}}
	got := Fontes(cs, 2)
	if len(got) != 2 || got[0].Titulo != "Um" || got[1] != (Citacao{URL: "http://b.org", Titulo: "http://b.org"}) {
		t.Errorf("Fontes = %+v", got)
	}
	if got = Fontes([]Citacao{{URL: "https://a.gov.br/1", Titulo: ` <table id="e1">`}}, 1); got[0].Titulo != "https://a.gov.br/1" {
		t.Errorf("título com marcação HTML = %q, quero o endereço", got[0].Titulo)
	}
}
