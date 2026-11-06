package ia

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Blocos como na página da ferramenta web search ("Response" e "Errors").
const respostaComBusca = `{"content":[
{"type":"text","text":"Vou pesquisar."},
{"type":"server_tool_use","id":"srvtoolu_1","name":"web_search","input":{"query":"prazo prescricional cobrança"}},
{"type":"web_search_tool_result","tool_use_id":"srvtoolu_1","content":[{"type":"web_search_result","url":"https://stj.jus.br/a","title":"STJ","encrypted_content":"Eqgf","page_age":"April 30, 2025"}]},
{"type":"text","text":"Achei o STJ."},
{"type":"server_tool_use","id":"srvtoolu_2","name":"web_search","input":{"query":"outra"}},
{"type":"web_search_tool_result","tool_use_id":"srvtoolu_2","content":{"type":"web_search_tool_result_error","error_code":"too_many_requests"}},
{"type":"text","text":"Conforme o STJ, "},
{"type":"text","text":"o prazo é de cinco anos","citations":[{"type":"web_search_result_location","url":"https://stj.jus.br/a","title":"STJ","encrypted_index":"Eo8B","cited_text":"prazo de cinco anos"}]},
{"type":"text","text":"."}],
"stop_reason":"end_turn",
"usage":{"input_tokens":1000000,"output_tokens":0,"server_tool_use":{"web_search_requests":2}}}`

func TestConversar_PesquisaWeb(t *testing.T) {
	var corpo struct {
		Tools []map[string]any `json:"tools"`
	}
	a := servidor(t, http.StatusOK, respostaComBusca, func(_ *http.Request, lido []byte) {
		if err := json.Unmarshal(lido, &corpo); err != nil {
			t.Fatal(err)
		}
	})
	p := pedidoSimples()
	p.PesquisaWeb = true
	r, err := a.Conversar(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if len(corpo.Tools) != 1 || corpo.Tools[0]["type"] != "web_search_20250305" || corpo.Tools[0]["name"] != "web_search" ||
		corpo.Tools[0]["max_uses"] != float64(5) || corpo.Tools[0]["input_schema"] != nil {
		t.Errorf("tools = %v, quero só web_search_20250305 com max_uses 5", corpo.Tools)
	}
	if r.Texto != "Vou pesquisar.\n\nAchei o STJ.\n\nConforme o STJ, o prazo é de cinco anos." {
		t.Errorf("texto = %q, quero todo texto: parágrafo entre buscas, continuação sem separador", r.Texto)
	}
	if len(r.Citacoes) != 1 || r.Citacoes[0] != (Citacao{URL: "https://stj.jus.br/a", Titulo: "STJ", Trecho: "prazo de cinco anos"}) {
		t.Errorf("citações = %+v", r.Citacoes)
	}
	if !r.BuscaFalhou || r.Uso.BuscasWeb != 2 {
		t.Errorf("busca falhou = %v, buscas = %d; quero true e 2", r.BuscaFalhou, r.Uso.BuscasWeb)
	}
	// 1M de entrada no Sonnet = US$ 2 = 200 centavos, mais 2 buscas a 1 centavo.
	if math.Abs(r.Uso.CustoCentavos-202) > 1e-9 {
		t.Errorf("custo = %v, quero 202", r.Uso.CustoCentavos)
	}
	if string(r.Bruto) != string(mustContent(t, respostaComBusca)) {
		t.Error("o Bruto precisa voltar intacto (encrypted_content)")
	}
}

func mustContent(t *testing.T, corpo string) json.RawMessage {
	t.Helper()
	var c struct {
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal([]byte(corpo), &c); err != nil {
		t.Fatal(err)
	}
	return c.Content
}

func TestConversar_SemPesquisaWebNaoMandaAFerramenta(t *testing.T) {
	a := servidor(t, http.StatusOK, respostaComFerramenta, func(_ *http.Request, lido []byte) {
		var corpo map[string]any
		_ = json.Unmarshal(lido, &corpo)
		if _, tem := corpo["tools"]; tem {
			t.Errorf("tools = %v, quero ausente", corpo["tools"])
		}
	})
	if _, err := a.Conversar(context.Background(), pedidoSimples()); err != nil {
		t.Fatal(err)
	}
}

func TestConversar_PesquisaWebDesligadaNaConta(t *testing.T) {
	desligada := `{"type":"error","error":{"type":"invalid_request_error","message":"Web search is not enabled for this organization."}}`
	p := pedidoSimples()
	p.PesquisaWeb = true
	_, err := servidor(t, http.StatusBadRequest, desligada, nil).Conversar(context.Background(), p)
	if !errors.Is(err, ErrPesquisaWebDesligada) {
		t.Errorf("erro = %v, quero ErrPesquisaWebDesligada", err)
	}
	ferramenta := `{"type":"error","error":{"type":"invalid_request_error","message":"tools.0: web_search_20250305 is not available"}}`
	if _, err = servidor(t, http.StatusBadRequest, ferramenta, nil).Conversar(context.Background(), p); !errors.Is(err, ErrPesquisaWebDesligada) {
		t.Errorf("erro = %v, quero ErrPesquisaWebDesligada no 400 que cita web_search", err)
	}
	outro := `{"type":"error","error":{"type":"invalid_request_error","message":"max_tokens: too large"}}`
	_, err = servidor(t, http.StatusBadRequest, outro, nil).Conversar(context.Background(), p)
	if err == nil || errors.Is(err, ErrPesquisaWebDesligada) {
		t.Errorf("erro = %v, quero 400 comum", err)
	}
}

func TestConversar_PauseTurnRetomaESoma(t *testing.T) {
	pausa := `{"content":[{"type":"server_tool_use","id":"srvtoolu_1","name":"web_search","input":{"query":"q"}}],
"stop_reason":"pause_turn","usage":{"input_tokens":100,"output_tokens":10,"server_tool_use":{"web_search_requests":1}}}`
	fim := `{"content":[{"type":"web_search_tool_result","tool_use_id":"srvtoolu_1","content":[]},{"type":"text","text":"Pronto."}],
"stop_reason":"end_turn","usage":{"input_tokens":200,"output_tokens":20,"server_tool_use":{"web_search_requests":1}}}`
	var corpos [][]byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lido, _ := io.ReadAll(r.Body)
		corpos = append(corpos, lido)
		if len(corpos) == 1 {
			_, _ = io.WriteString(w, pausa)
			return
		}
		_, _ = io.WriteString(w, fim)
	}))
	t.Cleanup(srv.Close)
	a := NovoAnthropic(&chaveFixa{chave: "k"}, srv.Client())
	a.url = srv.URL
	p := pedidoSimples()
	p.PesquisaWeb = true
	r, err := a.Conversar(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	var segundo struct {
		Messages []struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(corpos[len(corpos)-1], &segundo); err != nil || len(corpos) != 2 || len(segundo.Messages) != 2 ||
		segundo.Messages[1].Role != "assistant" || string(segundo.Messages[1].Content) != string(mustContent(t, pausa)) {
		t.Fatalf("chamadas = %d, retomada = %+v; quero a pausa reenviada intacta", len(corpos), segundo.Messages)
	}
	if r.Texto != "Pronto." || r.Parada != "end_turn" || r.Uso.Entrada != 300 || r.Uso.Saida != 30 || r.Uso.BuscasWeb != 2 {
		t.Errorf("resposta = %q %s %+v; quero o texto final e o uso somado", r.Texto, r.Parada, r.Uso)
	}
}

func TestConversar_PauseTurnParaNaTerceiraVolta(t *testing.T) {
	pausa := `{"content":[{"type":"text","text":"x"}],"stop_reason":"pause_turn","usage":{"input_tokens":1,"output_tokens":1}}`
	chamadas := 0
	a := servidor(t, http.StatusOK, pausa, func(*http.Request, []byte) { chamadas++ })
	r, err := a.Conversar(context.Background(), pedidoSimples())
	if err != nil || chamadas != 1+maxVoltasPausa || r.Parada != "pause_turn" {
		t.Errorf("chamadas = %d, parada = %q, err = %v", chamadas, r.Parada, err)
	}
}
