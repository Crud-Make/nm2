package main

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// respostaIsolada é o que a pessoa recebe; saiu é o que a rota mandou para fora (IA) por causa do pedido dela.
type respostaIsolada struct {
	status        int
	texto, paniqu string
}

// redeFechada troca o transporte padrão: nada sai da máquina, e o corpo que sairia (o prompt da IA) é conferido junto.
type redeFechada struct {
	mu    sync.Mutex
	corpo strings.Builder
}

func (r *redeFechada) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		b, _ := io.ReadAll(req.Body) // corpo em memória
		_ = req.Body.Close()
		r.mu.Lock()
		r.corpo.Write(b)
		r.mu.Unlock()
	}
	return nil, fmt.Errorf("rede fechada no teste: %s", req.URL.Host)
}

func (r *redeFechada) esvaziar() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.corpo.String()
	r.corpo.Reset()
	return s
}

// navegador faz os pedidos de uma pessoa pelo router de produção.
type navegador struct {
	c      *cenarioIsolado
	h      http.Handler
	rede   *redeFechada
	quem   quemIsolado
	cookie *http.Cookie
}

func (n *navegador) pedir(t *testing.T, metodo, alvo, corpo string) respostaIsolada {
	t.Helper()
	for range 2 {
		if r := n.pedirUmaVez(t, metodo, alvo, corpo); r.status != http.StatusTooManyRequests {
			return r
		}
		n.cookie = n.c.entrar(t, n.quem)
	}
	t.Fatalf("%s %s: 429 com sessão nova", metodo, alvo)
	return respostaIsolada{}
}

func (n *navegador) pedirUmaVez(t *testing.T, metodo, alvo, corpo string) (r respostaIsolada) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, alvo, strings.NewReader(corpo))
	req.AddCookie(n.cookie)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	n.rede.esvaziar()
	defer func() {
		if p := recover(); p != nil {
			r.paniqu = fmt.Sprint(p)
		}
		var b strings.Builder
		_ = w.Header().Write(&b) // strings.Builder não falha
		r.status, r.texto = w.Code, strings.ToLower(b.String()+w.Body.String()+n.rede.esvaziar())
	}()
	n.h.ServeHTTP(w, req)
	return r
}

// vistos são os canários que a resposta traz.
func (c *cenarioIsolado) vistos(r respostaIsolada) []string {
	var v []string
	for campo, marca := range c.canarios {
		if strings.Contains(r.texto, strings.ToLower(marca)) {
			v = append(v, campo)
		}
	}
	return v
}

// foraDaVarredura são as rotas que o teste não consegue chamar, com o motivo.
var foraDaVarredura = map[string]string{
	"GET /v1/eventos": "SSE: a resposta não termina; o evento de espaço privado sem ids é provado em tarefa.TestAvisoDoEspacoPrivadoSaiSemIds",
}

// achadosDaPessoa junta o que uma pessoa viu: canários por rota, rotas com 2xx e as que quebraram.
type achadosDaPessoa struct {
	pedidos int
	rotas   map[string]bool // rota → respondeu 2xx alguma vez
	canario map[string]map[string]string
	falhas  map[string]string
}

func (a *achadosDaPessoa) anotar(rota, alvo string, r respostaIsolada, vistos []string) {
	a.pedidos++
	a.rotas[rota] = a.rotas[rota] || r.status/100 == 2
	if r.paniqu != "" {
		a.falhas[rota] = "panic em " + alvo + ": " + r.paniqu
	} else if r.status == http.StatusInternalServerError {
		a.falhas[rota] = "500 em " + alvo
	}
	for _, v := range vistos {
		if a.canario[rota] == nil {
			a.canario[rota] = map[string]string{}
		}
		if a.canario[rota][v] == "" {
			a.canario[rota][v] = alvo
		}
	}
}

func (a *achadosDaPessoa) com2xx() (n int) {
	for ok := range maps.Values(a.rotas) {
		if ok {
			n++
		}
	}
	return n
}

// varrer chama todo GET do contrato, com cada id e cada filtro, e as leituras que são POST.
func (n *navegador) varrer(t *testing.T, ops []operacaoDoContrato) *achadosDaPessoa {
	t.Helper()
	a := &achadosDaPessoa{rotas: map[string]bool{}, canario: map[string]map[string]string{}, falhas: map[string]string{}}
	for _, op := range ops {
		if op.Metodo != http.MethodGet || foraDaVarredura[op.nome()] != "" {
			continue
		}
		consultas := n.c.consultas(op)
		for _, caminho := range n.c.caminhos(op, n.c.ids) {
			for _, q := range consultas {
				alvo := strings.TrimSuffix(caminho+"?"+q, "?")
				r := n.pedir(t, op.Metodo, alvo, "")
				a.anotar(op.nome(), alvo, r, n.c.vistos(r))
			}
		}
	}
	for _, l := range n.c.leiturasPorPost() {
		r := n.pedir(t, http.MethodPost, l.caminho, l.corpo)
		a.anotar("POST "+l.rota, l.caminho+" "+l.corpo, r, n.c.vistos(r))
	}
	return a
}

type leituraPorPost struct{ rota, caminho, corpo string }

// leiturasPorPost são os POST que só leem: a consulta do ClickNM, a pesquisa com IA, a voz do Caco e os resumos.
func (c *cenarioIsolado) leiturasPorPost() []leituraPorPost {
	igual := func(rota, corpo string) leituraPorPost { return leituraPorPost{rota, rota, corpo} }
	var ls []leituraPorPost
	donos := []string{`{"tipo":"escritorio"}`}
	for _, tipo := range []string{"espaco", "pasta", "lista"} {
		for _, id := range c.ids[tipo+"s"] {
			donos = append(donos, fmt.Sprintf(`{"tipo":%q,"id":%q}`, tipo, id))
		}
	}
	id := c.ids["mae"][0]
	for _, d := range donos {
		ls = append(ls,
			igual("/v1/clicknm/consulta-tarefas", `{"dono":`+d+`,"config":{"incluirFechadas":true,"incluirSubtarefas":true,"subtarefas":"como_linhas"}}`),
			igual("/v1/clicknm/consulta-tarefas", `{"dono":`+d+`,"config":{"agruparPor":{"tipo":"tag"},"incluirFechadas":true}}`),
			igual("/v1/clicknm/consulta-card", `{"no":`+d+`,"card":{"id":"`+id+`","tipo":"lista","titulo":"C","largura":2,"limite":20}}`),
			igual("/v1/clicknm/consulta-card", `{"no":`+d+`,"card":{"id":"`+id+`","tipo":"carga","titulo":"C","largura":2,"por":"tag"}}`),
			igual("/v1/clicknm/consulta-card", `{"no":`+d+`,"card":{"id":"`+id+`","tipo":"carga","titulo":"C","largura":2,"por":"status"}}`))
	}
	for _, assunto := range []string{"atrasadas", "hoje", "riscos", "carteira", "prazos"} {
		ls = append(ls, igual("/v1/caco/voz/ferramenta", `{"nome":"ver_operacao","argumentos":{"assunto":"`+assunto+`"}}`))
	}
	for _, f := range []string{"memorias", "ler_prazos_em_aberto"} {
		ls = append(ls, igual("/v1/caco/voz/ferramenta", `{"nome":"`+f+`","argumentos":{}}`))
	}
	for _, v := range c.ids["visualizacoes"] {
		ls = append(ls, leituraPorPost{"/v1/clicknm/visualizacoes/{id}/resumo", "/v1/clicknm/visualizacoes/" + v + "/resumo", ""})
	}
	return append(ls, igual("/v1/busca/ia", `{"pergunta":"`+c.termo()+`"}`), igual("/v1/caco/voz/sessao", ""), igual("/v1/painel/resumo-do-dia", ""))
}

func ordenados[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }
