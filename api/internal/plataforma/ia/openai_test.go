package ia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// respostaComFerramenta segue o objeto response da referência (responses/methods/create, "Returns").
const respostaComFerramenta = `{"id":"resp_1","object":"response","status":"completed","error":null,"incomplete_details":null,"output":[
{"id":"rs_1","type":"reasoning","summary":[],"encrypted_content":"gAAAcifrado"},
{"id":"msg_1","type":"message","role":"assistant","phase":"commentary","status":"completed","content":[{"type":"output_text","text":"Vou ver.","annotations":[]}]},
{"id":"fc_1","type":"function_call","status":"completed","call_id":"call_1","name":"ver_agenda","arguments":"{\"dia\":\"2026-10-26\"}"},
{"id":"fc_2","type":"function_call","status":"completed","call_id":"call_2","name":"ver_ficha","arguments":"{}"}],
"usage":{"input_tokens":6000,"input_tokens_details":{"cached_tokens":4000,"cache_write_tokens":1000},"output_tokens":200,"total_tokens":6200}}`

// respostaDeTexto é uma resposta simples com os campos do status e do output trocados pelo teste.
func respostaDeTexto(status, output string) string {
	return fmt.Sprintf(`{"status":%s,"output":[%s],"usage":{"input_tokens":10,"output_tokens":5}}`, status, output)
}

const mensagemOi = `{"type":"message","role":"assistant","content":[{"type":"output_text","text":"oi","annotations":[]}]}`

func servidor(t *testing.T, status int, corpo string, visto func(*http.Request, []byte)) *OpenAI {
	t.Helper()
	return comHandler(t, func(w http.ResponseWriter, r *http.Request) {
		lido, _ := io.ReadAll(r.Body)
		if visto != nil {
			visto(r, lido)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, corpo)
	})
}

func comHandler(t *testing.T, h http.HandlerFunc) *OpenAI {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	o := NovoOpenAI(&chaveFixa{chave: "chave-teste"}, srv.Client())
	o.url, o.espera = srv.URL, time.Millisecond
	return o
}

// chaveFixa é o chaveiro do teste: guarda o último status para o teste conferir que o chaveiro o recebe.
type chaveFixa struct {
	chave  string
	status int
	avisos int
}

func (c *chaveFixa) Chave(context.Context) string { return c.chave }
func (c *chaveFixa) Resultado(status int)         { c.status = status; c.avisos++ }

func pedidoSimples() Pedido {
	return Pedido{Modelo: ModeloConversa, MaxTokens: 1000, Mensagens: []Mensagem{{Papel: PapelUsuario, Texto: "oi"}}}
}

// enviado é o corpo que o pedido leva à rede.
func enviado(t *testing.T, p Pedido) map[string]any {
	t.Helper()
	var corpo map[string]any
	o := servidor(t, http.StatusOK, respostaDeTexto(`"completed"`, mensagemOi), func(_ *http.Request, lido []byte) {
		if err := json.Unmarshal(lido, &corpo); err != nil {
			t.Error(err)
		}
	})
	if _, err := o.Conversar(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	return corpo
}

// igualJSON compara o valor enviado com o JSON esperado, sem depender da ordem dos campos.
func igualJSON(t *testing.T, nome string, got any, quero string) {
	t.Helper()
	var q any
	if err := json.Unmarshal([]byte(quero), &q); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, q) {
		g, _ := json.Marshal(got)
		t.Errorf("%s = %s\nquero %s", nome, g, quero)
	}
}

func TestConversar_MontaPedidoELeResposta(t *testing.T) {
	var corpo map[string]any
	o := servidor(t, http.StatusOK, respostaComFerramenta, func(r *http.Request, lido []byte) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/responses" || r.Header.Get("Authorization") != "Bearer chave-teste" {
			t.Errorf("requisição = %s %s, quero POST /v1/responses com a chave", r.Method, r.URL.Path)
		}
		_ = json.Unmarshal(lido, &corpo)
	})
	r, err := o.Conversar(t.Context(), Pedido{
		Modelo: ModeloConversa, MaxTokens: 1000, Estavel: "instruções", Volatil: "agora: segunda",
		Ferramentas: []Ferramenta{{Nome: "ver_agenda", Descricao: "agenda", Esquema: json.RawMessage(`{"type":"object","properties":{}}`)}},
		Mensagens:   []Mensagem{{Papel: PapelUsuario, Texto: "marca pra segunda"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	igualJSON(t, "corpo", corpo, `{"model":"gpt-6-luna","store":false,"max_output_tokens":26000,"reasoning":{"effort":"low"},
		"input":[
			{"type":"message","role":"developer","content":[
				{"type":"input_text","text":"instruções","prompt_cache_breakpoint":{"mode":"explicit"}},
				{"type":"input_text","text":"agora: segunda"}]},
			{"type":"message","role":"user","content":[{"type":"input_text","text":"marca pra segunda"}]}],
		"tools":[{"type":"function","name":"ver_agenda","description":"agenda","parameters":{"type":"object","properties":{}},"strict":false}]}`)
	if r.Texto != "Vou ver." || r.Parada != "tool_use" || len(r.Chamadas) != 2 || r.Chamadas[0].ID != "call_1" ||
		r.Chamadas[0].Nome != "ver_agenda" || string(r.Chamadas[0].Entrada) != `{"dia":"2026-10-26"}` {
		t.Errorf("resposta = %+v", r)
	}
	// O input_tokens (6000) já inclui o cache: 1000×0,10 + 1000×0,125 + 4000×0,01 + 200×0,50 = US$ 365 por milhão.
	quero := Uso{Modelo: "gpt-6-luna", Entrada: 1000, Saida: 200, CacheLida: 4000, CacheEscrita: 1000, CustoCentavos: 0.0365}
	custo := r.Uso.CustoCentavos
	r.Uso.CustoCentavos = quero.CustoCentavos
	if r.Uso != quero || math.Abs(custo-quero.CustoCentavos) > 1e-9 {
		t.Errorf("uso = %+v, custo %v; quero %+v", r.Uso, custo, quero)
	}
}

func TestConversar_SemChaveNaoVaiARede(t *testing.T) {
	var chamadas atomic.Int32
	o := servidor(t, http.StatusOK, respostaComFerramenta, func(*http.Request, []byte) { chamadas.Add(1) })
	o.chave = &chaveFixa{}
	if _, err := o.Conversar(t.Context(), pedidoSimples()); !errors.Is(err, ErrChaveRecusada) {
		t.Errorf("erro = %v, quero ErrChaveRecusada", err)
	}
	if chamadas.Load() != 0 {
		t.Error("chamou a rede sem chave")
	}
}

func TestConversar_ErrosDoStatus(t *testing.T) {
	casos := []struct {
		status       int
		tipo, codigo string
		quero        error
	}{
		{http.StatusUnauthorized, "invalid_request_error", "invalid_api_key", ErrChaveRecusada},
		{http.StatusForbidden, "x", "unsupported_country_region_territory", ErrChaveRecusada},
		{http.StatusTooManyRequests, "insufficient_quota", "credit_balance_exhausted", ErrChaveRecusada},
		{http.StatusTooManyRequests, "insufficient_quota", "", ErrChaveRecusada},
		{http.StatusTooManyRequests, "x", "organization_spend_limit_exceeded", ErrChaveRecusada},
		{http.StatusTooManyRequests, "x", "project_spend_limit_exceeded", ErrChaveRecusada},
		{http.StatusTooManyRequests, "x", "api_key_spend_limit_exceeded", ErrChaveRecusada},
		{http.StatusTooManyRequests, "x", "organization_usage_limit_exceeded", ErrChaveRecusada},
		{http.StatusTooManyRequests, "rate_limit_error", "slow_down", ErrIndisponivel},
		{http.StatusTooManyRequests, "requests", "rate_limit_exceeded", ErrIndisponivel},
		{http.StatusRequestTimeout, "", "", ErrIndisponivel},
		{http.StatusInternalServerError, "server_error", "", ErrIndisponivel},
		{http.StatusServiceUnavailable, "service_unavailable_error", "server_is_overloaded", ErrIndisponivel},
		{http.StatusBadRequest, "invalid_request_error", "unsupported_parameter", ErrPedidoInvalido},
		{http.StatusNotFound, "invalid_request_error", "model_not_found", ErrPedidoInvalido},
		{http.StatusRequestEntityTooLarge, "", "", ErrPedidoInvalido},
	}
	for _, c := range casos {
		o := servidor(t, c.status, fmt.Sprintf(`{"error":{"type":%q,"code":%q,"message":"Incorrect API key: chave-teste","param":null}}`, c.tipo, c.codigo), nil)
		_, err := o.Conversar(t.Context(), pedidoSimples())
		if !errors.Is(err, c.quero) {
			t.Errorf("status %d %s %s: erro = %v, quero %v", c.status, c.tipo, c.codigo, err, c.quero)
		}
		if c.quero == ErrChaveRecusada && strings.Contains(err.Error(), "chave-teste") {
			t.Errorf("status %d: a chave vazou no erro: %v", c.status, err)
		}
		// calculo e producao procuram "status 402" para dizer "sem crédito" em vez de "chave inválida".
		if semCredito := c.status == http.StatusTooManyRequests && c.quero == ErrChaveRecusada; semCredito != strings.Contains(err.Error(), "status 402") {
			t.Errorf("status %d %s: texto do erro = %v, sem crédito = %v", c.status, c.codigo, err, semCredito)
		}
		avisado := c.status
		if c.status == http.StatusTooManyRequests && errors.Is(c.quero, ErrChaveRecusada) {
			avisado = http.StatusPaymentRequired // spec 025, cenário 11: a Central mostra sem_credito
		}
		avisos := 1
		if c.status >= 500 {
			avisos = 2 // a falha passageira é repetida uma vez, e cada resposta é um aviso
		}
		if got := o.chave.(*chaveFixa); got.status != avisado || got.avisos != avisos {
			t.Errorf("status %d %s: chaveiro recebeu %d em %d avisos, quero %d em %d", c.status, c.codigo, got.status, got.avisos, avisado, avisos)
		}
	}
	if _, err := servidor(t, http.StatusBadGateway, "<html>", nil).Conversar(t.Context(), pedidoSimples()); !errors.Is(err, ErrIndisponivel) {
		t.Errorf("corpo fora do formato: erro = %v, quero ErrIndisponivel", err)
	}
}

func TestConversar_StatusFailedCom200(t *testing.T) {
	casos := map[string]error{
		"server_error": ErrIndisponivel, "rate_limit_exceeded": ErrIndisponivel,
		"credit_balance_exhausted": ErrChaveRecusada, "project_spend_limit_exceeded": ErrChaveRecusada,
		"invalid_prompt": ErrPedidoInvalido, "image_too_large": ErrPedidoInvalido,
	}
	for codigo, quero := range casos {
		o := servidor(t, http.StatusOK, fmt.Sprintf(`{"status":"failed","error":{"code":%q,"message":"m"},"output":[],"usage":null}`, codigo), nil)
		if _, err := o.Conversar(t.Context(), pedidoSimples()); !errors.Is(err, quero) {
			t.Errorf("%s: erro = %v, quero %v", codigo, err, quero)
		}
		avisado := http.StatusOK
		if quero == ErrChaveRecusada {
			avisado = http.StatusPaymentRequired
		}
		if got := o.chave.(*chaveFixa).status; got != avisado {
			t.Errorf("%s: chaveiro recebeu %d, quero %d", codigo, got, avisado)
		}
	}
}

func TestConversar_TimeoutViraIndisponivel(t *testing.T) {
	liberar := make(chan struct{})
	o := comHandler(t, func(http.ResponseWriter, *http.Request) { <-liberar })
	t.Cleanup(func() { close(liberar) }) // roda antes do Close: o servidor só fecha com o handler livre
	ctx, cancelar := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancelar()
	if _, err := o.Conversar(ctx, pedidoSimples()); !errors.Is(err, ErrIndisponivel) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("erro = %v, quero ErrIndisponivel com o prazo vencido", err)
	}
}

func TestConversar_RaciocinioEChamadasVoltamIntactos(t *testing.T) {
	r, err := servidor(t, http.StatusOK, respostaComFerramenta, nil).Conversar(t.Context(), pedidoSimples())
	if err != nil {
		t.Fatal(err)
	}
	p := pedidoSimples()
	p.Mensagens = append(p.Mensagens, r.Mensagem(), Mensagem{Papel: PapelUsuario, Texto: "e então?", Resultados: []Resultado{
		{ChamadaID: "call_1", Conteudo: "agenda fora do ar", Erro: true}, {ChamadaID: "call_2"},
	}})
	var resposta struct {
		Output []any `json:"output"`
	}
	if err := json.Unmarshal([]byte(respostaComFerramenta), &resposta); err != nil {
		t.Fatal(err)
	}
	input := enviado(t, p)["input"].([]any)
	if len(input) != 8 || !reflect.DeepEqual(input[1:5], resposta.Output) {
		t.Fatalf("input = %v\nquero os quatro itens da resposta intactos, na ordem, depois da pergunta", input)
	}
	igualJSON(t, "depois da resposta", input[5:], `[
		{"type":"function_call_output","call_id":"call_1","output":"ERRO: agenda fora do ar"},
		{"type":"function_call_output","call_id":"call_2","output":""},
		{"type":"message","role":"user","content":[{"type":"input_text","text":"e então?"}]}]`)
}

func TestConversar_AssistenteSemBruto(t *testing.T) {
	p := pedidoSimples()
	p.Mensagens = append(p.Mensagens, Mensagem{Papel: PapelAssistente, Texto: "Vou ver.", Chamadas: []Chamada{
		{ID: "call_1", Nome: "ver_agenda", Entrada: json.RawMessage(`{"dia":"2026-10-26"}`)}, {ID: "call_2", Nome: "ver_ficha"},
	}}, Mensagem{Papel: PapelAssistente, Bruto: json.RawMessage(`[]`)})
	igualJSON(t, "input", enviado(t, p)["input"].([]any)[1:], `[
		{"type":"message","role":"assistant","content":"Vou ver."},
		{"type":"function_call","call_id":"call_1","name":"ver_agenda","arguments":"{\"dia\":\"2026-10-26\"}"},
		{"type":"function_call","call_id":"call_2","name":"ver_ficha","arguments":"{}"}]`)
}

func TestConversar_TetoComFolgaERespostaCortada(t *testing.T) {
	var corpo map[string]any
	cortada := `{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[` + mensagemOi + `],"usage":{"input_tokens":10,"output_tokens":25300}}`
	o := servidor(t, http.StatusOK, cortada, func(_ *http.Request, lido []byte) { _ = json.Unmarshal(lido, &corpo) })
	p := pedidoSimples()
	p.MaxTokens = 300
	r, err := o.Conversar(t.Context(), p)
	if err != nil || corpo["max_output_tokens"] != float64(25_300) || r.Parada != "max_tokens" || r.Texto != "oi" {
		t.Errorf("teto = %v, parada = %q, texto = %q, erro = %v; quero 25300 e max_tokens", corpo["max_output_tokens"], r.Parada, r.Texto, err)
	}
	if r, err = servidor(t, http.StatusOK, respostaDeTexto(`"completed"`, mensagemOi), nil).Conversar(t.Context(), p); err != nil || r.Parada != "end_turn" {
		t.Errorf("resposta inteira: parada = %q, erro = %v; quero end_turn", r.Parada, err)
	}
}

func TestConversar_RecusaDevolveUso(t *testing.T) {
	casos := map[string]string{
		"recusa do modelo":   respostaDeTexto(`"completed"`, `{"type":"message","content":[{"type":"refusal","refusal":"não posso"}]}`),
		"filtro de conteúdo": respostaDeTexto(`"incomplete","incomplete_details":{"reason":"content_filter"}`, ""),
	}
	for nome, corpo := range casos {
		r, err := servidor(t, http.StatusOK, corpo, nil).Conversar(t.Context(), pedidoSimples())
		if !errors.Is(err, ErrRecusado) || r.Uso.Entrada != 10 || r.Uso.Saida != 5 || r.Uso.CustoCentavos == 0 {
			t.Errorf("%s = %+v, %v; quero ErrRecusado com o uso", nome, r.Uso, err)
		}
	}
}

func TestConversar_SoARespostaFinalViraTexto(t *testing.T) {
	const comentario = `{"type":"message","phase":"commentary","content":[{"type":"output_text","text":"Vou pesquisar."}]}`
	casos := map[string]struct{ output, quero string }{
		"com final": {comentario + `,{"type":"message","phase":"final_answer","content":[{"type":"output_text","text":"São "},{"type":"output_text","text":"5 anos."}]}`, "São 5 anos."},
		"sem final": {comentario + "," + mensagemOi, "Vou pesquisar.\n\noi"},
	}
	for nome, c := range casos {
		r, err := servidor(t, http.StatusOK, respostaDeTexto(`"completed"`, c.output), nil).Conversar(t.Context(), pedidoSimples())
		if err != nil || r.Texto != c.quero {
			t.Errorf("%s: texto = %q, erro = %v; quero %q", nome, r.Texto, err, c.quero)
		}
	}
}

func TestConversar_PedidoInvalidoNaoVaiARede(t *testing.T) {
	var chamadas atomic.Int32
	o := servidor(t, http.StatusOK, respostaComFerramenta, func(*http.Request, []byte) { chamadas.Add(1) })
	invalidos := map[string]Pedido{
		"modelo sem preço": {Modelo: "outro", MaxTokens: 10, Mensagens: pedidoSimples().Mensagens},
		"sem teto":         {Modelo: ModeloRapido, Mensagens: pedidoSimples().Mensagens},
		"mensagem vazia":   {Modelo: ModeloRapido, MaxTokens: 10, Mensagens: []Mensagem{{Papel: PapelUsuario}}},
		"papel errado":     {Modelo: ModeloRapido, MaxTokens: 10, Mensagens: []Mensagem{{Papel: "user", Texto: "x"}}},
	}
	for nome, p := range invalidos {
		if _, err := o.Conversar(t.Context(), p); err == nil {
			t.Errorf("%s: erro nil", nome)
		}
	}
	if chamadas.Load() != 0 {
		t.Error("pedido inválido chegou à rede")
	}
}

func TestConversar_EsforcoSempreVai(t *testing.T) {
	casos := map[string]string{"": "low", EsforcoBaixo: "low", EsforcoMedio: "medium", EsforcoAlto: "high"}
	for esforco, quero := range casos {
		p := pedidoSimples()
		p.Esforco = esforco
		igualJSON(t, fmt.Sprintf("reasoning do esforço %q", esforco), enviado(t, p)["reasoning"], fmt.Sprintf(`{"effort":%q}`, quero))
	}
}

func TestCustoCentavos(t *testing.T) {
	casos := []struct {
		nome  string
		uso   Uso
		quero float64
	}{
		{"entrada, cache e saída", Uso{Modelo: ModeloRapido, Entrada: 100_000, CacheLida: 100_000, CacheEscrita: 72_000, Saida: 10_000}, 1 + 0.1 + 0.9 + 0.5},
		{"acima de 272 mil", Uso{Modelo: ModeloRapido, Entrada: 100_000, CacheLida: 100_000, CacheEscrita: 72_001, Saida: 10_000}, 2 + 0.2 + 1.800025 + 0.75},
		{"buscas", Uso{Modelo: ModeloConversa, BuscasWeb: 3}, 3},
	}
	for _, c := range casos {
		got, ok := custoCentavos(c.uso)
		if !ok || math.Abs(got-c.quero) > 1e-9 {
			t.Errorf("%s: custo = %v (%v), quero %v", c.nome, got, ok, c.quero)
		}
	}
	if _, ok := custoCentavos(Uso{Modelo: "outro"}); ok {
		t.Error("modelo sem preço deu ok")
	}
}
