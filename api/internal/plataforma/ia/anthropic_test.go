package ia

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const respostaComFerramenta = `{"content":[{"type":"thinking","thinking":"","signature":"sig"},{"type":"text","text":"Vou ver."},
{"type":"tool_use","id":"toolu_1","name":"ver_agenda","input":{"dia":"2026-10-26"}}],"stop_reason":"tool_use",
"usage":{"input_tokens":1000,"output_tokens":200,"cache_read_input_tokens":5000,"cache_creation_input_tokens":0}}`

func servidor(t *testing.T, status int, corpo string, visto func(*http.Request, []byte)) *Anthropic {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lido, _ := io.ReadAll(r.Body)
		if visto != nil {
			visto(r, lido)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, corpo)
	}))
	t.Cleanup(srv.Close)
	a := NovoAnthropic(&chaveFixa{chave: "chave-teste"}, srv.Client())
	a.url = srv.URL
	return a
}

func pedidoSimples() Pedido {
	return Pedido{Modelo: "claude-sonnet-5-5", MaxTokens: 1000, Mensagens: []Mensagem{{Papel: PapelUsuario, Texto: "oi"}}}
}

func TestConversar_MontaPedidoELeResposta(t *testing.T) {
	var corpo map[string]any
	a := servidor(t, http.StatusOK, respostaComFerramenta, func(r *http.Request, lido []byte) {
		if r.URL.Path != "/v1/messages" || r.Header.Get("x-api-key") != "chave-teste" || r.Header.Get("anthropic-version") != versaoAPI {
			t.Errorf("requisição = %s %v, quero /v1/messages com chave e versão", r.URL.Path, r.Header)
		}
		if err := json.Unmarshal(lido, &corpo); err != nil {
			t.Fatal(err)
		}
	})
	anterior := Resposta{Bruto: json.RawMessage(`[{"type":"thinking","thinking":"","signature":"x"},{"type":"tool_use","id":"toolu_0","name":"f","input":{}}]`)}
	p := Pedido{
		Modelo: "claude-sonnet-5-5", MaxTokens: 1000, Estavel: "instruções", Volatil: "agora: segunda",
		Ferramentas: []Ferramenta{{Nome: "ver_agenda", Descricao: "agenda", Esquema: json.RawMessage(`{"type":"object"}`)}},
		Mensagens: []Mensagem{
			{Papel: PapelUsuario, Texto: "marca pra segunda"},
			anterior.Mensagem(),
			{Papel: PapelUsuario, Texto: "e então?", Resultados: []Resultado{{ChamadaID: "toolu_0", Conteudo: "falhou", Erro: true}}},
		},
	}
	r, err := a.Conversar(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	confereResposta(t, r)
	confereCorpo(t, corpo)
}

func confereResposta(t *testing.T, r Resposta) {
	t.Helper()
	if r.Texto != "Vou ver." || len(r.Chamadas) != 1 || r.Chamadas[0].Nome != "ver_agenda" || string(r.Chamadas[0].Entrada) != `{"dia":"2026-10-26"}` {
		t.Errorf("resposta = %+v", r)
	}
	if !strings.Contains(string(r.Bruto), `"signature":"sig"`) {
		t.Errorf("Bruto perdeu o raciocínio: %s", r.Bruto)
	}
	if r.Uso.Entrada != 1000 || r.Uso.Saida != 200 || r.Uso.CacheLida != 5000 || r.Uso.Modelo != "claude-sonnet-5-5" {
		t.Errorf("uso = %+v", r.Uso)
	}
	// 1000×2 + 5000×0,2 + 200×10 = 5000 dólares por milhão = 0,5 centavo.
	if math.Abs(r.Uso.CustoCentavos-0.5) > 1e-9 {
		t.Errorf("custo = %v, quero 0.5", r.Uso.CustoCentavos)
	}
}

func confereCorpo(t *testing.T, corpo map[string]any) {
	t.Helper()
	system := corpo["system"].([]any)
	if len(system) != 2 || system[0].(map[string]any)["cache_control"] == nil || system[1].(map[string]any)["cache_control"] != nil {
		t.Errorf("system = %v, quero cache só no estável", system)
	}
	if tools := corpo["tools"].([]any); tools[0].(map[string]any)["input_schema"] == nil {
		t.Errorf("tools = %v, quero input_schema", tools)
	}
	msgs := corpo["messages"].([]any)
	assistente := msgs[1].(map[string]any)["content"].([]any)
	if assistente[0].(map[string]any)["signature"] != "x" {
		t.Errorf("assistente = %v, quero o Bruto intacto", assistente)
	}
	usuario := msgs[2].(map[string]any)["content"].([]any)
	primeiro := usuario[0].(map[string]any)
	if primeiro["type"] != "tool_result" || primeiro["is_error"] != true || usuario[1].(map[string]any)["type"] != "text" {
		t.Errorf("usuário = %v, quero tool_result antes do texto", usuario)
	}
}

func TestConversar_ErrosDoStatus(t *testing.T) {
	casos := []struct {
		status int
		quero  error
	}{
		{http.StatusUnauthorized, ErrChaveRecusada},
		{http.StatusPaymentRequired, ErrChaveRecusada},
		{http.StatusForbidden, ErrChaveRecusada},
		{http.StatusTooManyRequests, ErrIndisponivel},
		{http.StatusInternalServerError, ErrIndisponivel},
		{529, ErrIndisponivel},
	}
	for _, c := range casos {
		a := servidor(t, c.status, `{"type":"error","error":{"type":"x","message":"m"}}`, nil)
		if _, err := a.Conversar(context.Background(), pedidoSimples()); !errors.Is(err, c.quero) {
			t.Errorf("status %d: erro = %v, quero %v", c.status, err, c.quero)
		}
	}
	a := servidor(t, http.StatusBadRequest, `{"type":"error","error":{"type":"invalid_request_error","message":"m"}}`, nil)
	_, err := a.Conversar(context.Background(), pedidoSimples())
	if err == nil || errors.Is(err, ErrIndisponivel) || errors.Is(err, ErrChaveRecusada) {
		t.Errorf("status 400: erro = %v, quero erro que não é de chave nem de indisponibilidade", err)
	}
}

func TestConversar_SemChaveNaoVaiARede(t *testing.T) {
	var chamadas atomic.Int32
	a := servidor(t, http.StatusOK, respostaComFerramenta, func(*http.Request, []byte) { chamadas.Add(1) })
	a.chave = &chaveFixa{}
	if _, err := a.Conversar(context.Background(), pedidoSimples()); !errors.Is(err, ErrChaveRecusada) {
		t.Errorf("erro = %v, quero ErrChaveRecusada", err)
	}
	if chamadas.Load() != 0 {
		t.Error("chamou a rede sem chave")
	}
}

func TestConversar_TimeoutViraIndisponivel(t *testing.T) {
	liberar := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-liberar }))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(liberar) }) // roda antes do Close: o servidor só fecha com o handler livre
	a := NovoAnthropic(&chaveFixa{chave: "k"}, srv.Client())
	a.url = srv.URL
	ctx, cancelar := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelar()
	if _, err := a.Conversar(ctx, pedidoSimples()); !errors.Is(err, ErrIndisponivel) {
		t.Errorf("erro = %v, quero ErrIndisponivel", err)
	}
}

func TestConversar_RecusaDevolveUso(t *testing.T) {
	a := servidor(t, http.StatusOK, `{"content":[],"stop_reason":"refusal","usage":{"input_tokens":10,"output_tokens":0}}`, nil)
	r, err := a.Conversar(context.Background(), pedidoSimples())
	if !errors.Is(err, ErrRecusado) || r.Uso.Entrada != 10 {
		t.Errorf("recusa = %+v, %v; quero ErrRecusado com o uso", r.Uso, err)
	}
}

func TestConversar_PedidoInvalidoNaoVaiARede(t *testing.T) {
	var chamadas atomic.Int32
	a := servidor(t, http.StatusOK, respostaComFerramenta, func(*http.Request, []byte) { chamadas.Add(1) })
	invalidos := map[string]Pedido{
		"modelo sem preço": {Modelo: "outro", MaxTokens: 10, Mensagens: pedidoSimples().Mensagens},
		"sem teto":         {Modelo: ModeloRapido, Mensagens: pedidoSimples().Mensagens},
		"mensagem vazia":   {Modelo: ModeloRapido, MaxTokens: 10, Mensagens: []Mensagem{{Papel: PapelUsuario}}},
		"papel errado":     {Modelo: ModeloRapido, MaxTokens: 10, Mensagens: []Mensagem{{Papel: "user", Texto: "x"}}},
	}
	for nome, p := range invalidos {
		if _, err := a.Conversar(context.Background(), p); err == nil {
			t.Errorf("%s: erro nil", nome)
		}
	}
	if chamadas.Load() != 0 {
		t.Error("pedido inválido chegou à rede")
	}
}

func TestCustoCentavos(t *testing.T) {
	casos := []struct {
		nome  string
		uso   Uso
		quero float64
	}{
		{"sonnet com escrita no cache", Uso{Modelo: "claude-sonnet-5-5", Entrada: 1_000_000, CacheEscrita: 1_000_000, Saida: 100_000}, 200 + 250 + 100},
		{"haiku curto", Uso{Modelo: ModeloRapido, Entrada: 50_000, Saida: 1_000}, 0.5 + 0.05},
		{"haiku acima de 100K", Uso{Modelo: ModeloRapido, Entrada: 60_000, CacheLida: 60_000, Saida: 1_000}, 3 + 0.3 + 0.25},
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

// chaveFixa é o chaveiro do teste: guarda o último status para o teste conferir que o chaveiro o recebe.
type chaveFixa struct {
	chave  string
	status int
}

func (c *chaveFixa) Chave(context.Context) string { return c.chave }
func (c *chaveFixa) Resultado(status int)         { c.status = status }

func TestConversar_EntregaOStatusAoChaveiro(t *testing.T) {
	a := servidor(t, http.StatusUnauthorized, `{"type":"error","error":{"type":"authentication_error","message":"m"}}`, nil)
	if _, err := a.Conversar(context.Background(), pedidoSimples()); !errors.Is(err, ErrChaveRecusada) {
		t.Fatalf("erro = %v, quero ErrChaveRecusada", err)
	}
	if got := a.chave.(*chaveFixa).status; got != http.StatusUnauthorized {
		t.Errorf("status entregue ao chaveiro = %d, quero 401", got)
	}
}

func TestConversar_MandaOEsforcoSoQuandoPedido(t *testing.T) {
	casos := map[string]string{"": "", EsforcoBaixo: "low", EsforcoMedio: "medium", EsforcoAlto: "high"}
	for esforco, quero := range casos {
		var corpo map[string]any
		a := servidor(t, http.StatusOK, respostaComFerramenta, func(_ *http.Request, lido []byte) {
			_ = json.Unmarshal(lido, &corpo)
		})
		p := pedidoSimples()
		p.Esforco = esforco
		if _, err := a.Conversar(context.Background(), p); err != nil {
			t.Fatal(err)
		}
		for _, proibido := range []string{"temperature", "thinking"} {
			if _, tem := corpo[proibido]; tem {
				t.Errorf("esforço %q: corpo mandou %s", esforco, proibido)
			}
		}
		cfg, tem := corpo["output_config"].(map[string]any)
		if quero == "" {
			if tem {
				t.Errorf("sem esforço mandou output_config = %v", cfg)
			}
			continue
		}
		if !tem || cfg["effort"] != quero {
			t.Errorf("esforço %q: output_config = %v, quero effort %s", esforco, corpo["output_config"], quero)
		}
	}
}
