package ia

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// Eventos como na referência (responses/streaming-events).
const (
	eventoOla = "event: response.output_text.delta\n" +
		`data: {"type":"response.output_text.delta","item_id":"msg_1","output_index":0,"content_index":0,"delta":"Olá, ","sequence_number":4}` + "\n\n"
	eventoMundo = `data: {"type":"response.output_text.delta","item_id":"msg_1","delta":"mundo"}` + "\n\n"
	respostaOla = `{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"Olá, mundo"}]},` +
		`{"type":"function_call","call_id":"call_1","name":"x","arguments":"{\"a\":1}"}],"usage":{"input_tokens":10,"output_tokens":7}}`
)

func TestConversar_TextoParcialChegaDuranteAResposta(t *testing.T) {
	chegou := make(chan struct{})
	o := comHandler(t, func(w http.ResponseWriter, r *http.Request) {
		if lido, _ := io.ReadAll(r.Body); !strings.Contains(string(lido), `"stream":true`) {
			t.Error("pediu sem stream")
		}
		_, _ = io.WriteString(w, `data: {"type":"response.created","response":{"status":"in_progress","output":[]}}`+"\n\n"+eventoOla)
		w.(http.Flusher).Flush()
		select {
		case <-chegou:
		case <-time.After(5 * time.Second):
			t.Error("o parcial não chegou antes do fim da resposta")
		}
		_, _ = io.WriteString(w, eventoMundo+`data: {"type":"response.completed","response":`+respostaOla+"}\n\n")
	})
	var parciais []string
	r, err := o.Conversar(ComParcial(t.Context(), func(s string) {
		if parciais = append(parciais, s); len(parciais) == 1 {
			close(chegou)
		}
	}), pedidoSimples())
	if err != nil {
		t.Fatal(err)
	}
	if parciais[0] != "Olá, " || parciais[len(parciais)-1] != "Olá, mundo" {
		t.Errorf("parciais = %q, quero o começo e, no fim, o texto inteiro", parciais)
	}
	if r.Texto != "Olá, mundo" || r.Parada != "tool_use" || len(r.Chamadas) != 1 || string(r.Chamadas[0].Entrada) != `{"a":1}` || r.Uso.Entrada != 10 || r.Uso.Saida != 7 {
		t.Errorf("resposta = %+v, quero a do evento final", r)
	}
}

// A marca chega partida em dois pedaços do stream: aberta não aparece na tela, fechada vira o nome do arquivo.
func TestConversar_MarcaInternaPartidaNoStream(t *testing.T) {
	corpo := `data: {"type":"response.output_text.delta","delta":"Vence em maio \ue200cite\ue202Contr"}` + "\n\n" +
		`data: {"type":"response.output_text.delta","delta":"ato.pdf\ue201."}` + "\n\n" +
		`data: {"type":"response.completed","response":{"status":"completed","output":[{"type":"message","content":[{"type":"output_text",` +
		`"text":"Vence em maio \ue200cite\ue202Contrato.pdf\ue201."}]}]}}` + "\n\n"
	var parciais []string
	r, err := servidor(t, http.StatusOK, corpo, nil).Conversar(ComParcial(t.Context(), func(s string) { parciais = append(parciais, s) }), pedidoSimples())
	if err != nil {
		t.Fatal(err)
	}
	const quero = "Vence em maio (Contrato.pdf)."
	if r.Texto != quero || parciais[0] != "Vence em maio" || parciais[len(parciais)-1] != quero {
		t.Errorf("texto = %q, parciais = %q; quero o começo sem a marca aberta e %q no fim", r.Texto, parciais, quero)
	}
}

func TestConversar_StreamFalhouCaiNaChamadaInteira(t *testing.T) {
	falhas := map[string]struct {
		status int
		corpo  string
	}{
		"sem evento final": {http.StatusOK, eventoOla},
		"evento error":     {http.StatusOK, eventoOla + `data: {"type":"error","code":"server_error","message":"m","param":null}` + "\n\n"},
		"response.failed":  {http.StatusOK, `data: {"type":"response.failed","response":{"status":"failed","error":{"code":"server_error","message":"m"},"output":[]}}` + "\n\n"},
		"evento quebrado":  {http.StatusOK, "data: {\n\n"},
		"stream recusado":  {http.StatusBadRequest, `{"error":{"type":"invalid_request_error","code":"unsupported_value","param":"stream","message":"m"}}`},
	}
	for nome, f := range falhas {
		var comStream []bool
		o := comHandler(t, func(w http.ResponseWriter, r *http.Request) {
			lido, _ := io.ReadAll(r.Body)
			comStream = append(comStream, strings.Contains(string(lido), `"stream":true`))
			if len(comStream) == 1 {
				w.WriteHeader(f.status)
				_, _ = io.WriteString(w, f.corpo)
				return
			}
			_, _ = io.WriteString(w, respostaOla)
		})
		r, err := o.Conversar(ComParcial(t.Context(), func(string) {}), pedidoSimples())
		if err != nil || r.Texto != "Olá, mundo" || !slices.Equal(comStream, []bool{true, false}) {
			t.Errorf("%s: texto = %q, erro = %v, chamadas com stream = %v; quero a resposta inteira na segunda", nome, r.Texto, err, comStream)
		}
	}
}

func TestConversar_StreamMudoCaiNaChamadaInteira(t *testing.T) {
	casos := map[string]http.HandlerFunc{
		"antes do cabeçalho": mudo,
		"depois do evento": func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, eventoOla)
			w.(http.Flusher).Flush()
			mudo(w, r)
		},
	}
	for nome, h := range casos {
		ctx, cancelar := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancelar()
		o, chamadas := emOrdem(t, h, responde(http.StatusOK, respostaOla))
		o.silencio = 50 * time.Millisecond
		r, err := o.Conversar(ComParcial(ctx, func(string) {}), pedidoSimples())
		if err != nil || r.Texto != "Olá, mundo" || r.Uso.Entrada != 10 || chamadas.Load() != 2 {
			t.Errorf("%s: resposta = %+v, erro = %v, chamadas = %d; quero a da chamada inteira", nome, r, err, chamadas.Load())
		}
	}
}

// O silêncio conta do último evento: o stream dura mais que ele e não é cortado, nem quando só chega keepalive.
func TestConversar_StreamLentoMasVivoNaoECortado(t *testing.T) {
	o, chamadas := emOrdem(t, func(w http.ResponseWriter, _ *http.Request) {
		for range 5 {
			_, _ = io.WriteString(w, `data: {"type":"keepalive","sequence_number":3}`+"\n\n")
			w.(http.Flusher).Flush()
			time.Sleep(80 * time.Millisecond)
		}
		_, _ = io.WriteString(w, `data: {"type":"response.completed","response":`+respostaOla+"}\n\n")
	})
	o.silencio = 250 * time.Millisecond
	r, err := o.Conversar(ComParcial(t.Context(), func(string) {}), pedidoSimples())
	if err != nil || r.Texto != "Olá, mundo" || chamadas.Load() != 1 {
		t.Errorf("texto = %q, erro = %v, chamadas = %d; quero a resposta do próprio stream", r.Texto, err, chamadas.Load())
	}
}

func TestConversar_RecusaNoStreamNaoRepete(t *testing.T) {
	chamadas := 0
	recusa := `data: {"type":"response.incomplete","response":{"status":"incomplete","incomplete_details":{"reason":"content_filter"},"output":[],"usage":{"input_tokens":10}}}` + "\n\n"
	o := servidor(t, http.StatusOK, recusa, func(*http.Request, []byte) { chamadas++ })
	r, err := o.Conversar(ComParcial(t.Context(), func(string) {}), pedidoSimples())
	if !errors.Is(err, ErrRecusado) || r.Uso.Entrada != 10 || chamadas != 1 {
		t.Errorf("uso = %+v, erro = %v, chamadas = %d; quero ErrRecusado com o uso numa chamada só", r.Uso, err, chamadas)
	}
}

// A referência manda reusar o raciocínio de response.output_item.done; o item que não fechou só existe no evento final.
func TestConversar_RaciocinioDoStreamVemDoItemPronto(t *testing.T) {
	corpo := `data: {"type":"response.output_item.done","output_index":0,"item":{"type":"reasoning","id":"rs_1","encrypted_content":"inteiro"}}` + "\n\n" +
		`data: {"type":"response.incomplete","response":{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[` +
		`{"type":"reasoning","id":"rs_1","encrypted_content":"pedaço"},{"type":"message","content":[{"type":"output_text","text":"cortado"}]}],"usage":{"output_tokens":7}}}` + "\n\n"
	o := servidor(t, http.StatusOK, corpo, func(*http.Request, []byte) {})
	r, err := o.Conversar(ComParcial(t.Context(), func(string) {}), pedidoSimples())
	if err != nil || r.Texto != "cortado" || r.Parada != "max_tokens" || r.Uso.Saida != 7 {
		t.Fatalf("resposta = %+v, erro = %v; quero o texto cortado do evento final", r, err)
	}
	if b := string(r.Bruto); !strings.Contains(b, "inteiro") || strings.Contains(b, "pedaço") {
		t.Errorf("bruto = %s, quero o raciocínio do output_item.done", b)
	}
}

// Sem crédito no meio do stream, a Central recebe 402 nas duas chamadas (a do stream e a inteira), nunca o 200 cru.
func TestConversar_SemCreditoNoStream(t *testing.T) {
	falhas := map[string]string{
		"evento error":    `data: {"type":"error","code":"insufficient_quota","message":"m","param":null}` + "\n\n",
		"response.failed": `data: {"type":"response.failed","response":{"status":"failed","error":{"code":"credit_balance_exhausted","message":"m"},"output":[]}}` + "\n\n",
	}
	for nome, corpo := range falhas {
		chamadas := 0
		var o *OpenAI
		o = comHandler(t, func(w http.ResponseWriter, _ *http.Request) {
			if chamadas++; chamadas == 1 {
				_, _ = io.WriteString(w, corpo)
				return
			}
			if got := o.chave.(*chaveFixa); got.status != http.StatusPaymentRequired || got.avisos != 1 {
				t.Errorf("%s: depois do stream, chaveiro recebeu %d em %d avisos, quero 402 em um", nome, got.status, got.avisos)
			}
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"error":{"type":"insufficient_quota","code":"insufficient_quota"}}`)
		})
		_, err := o.Conversar(ComParcial(t.Context(), func(string) {}), pedidoSimples())
		if got := o.chave.(*chaveFixa); !errors.Is(err, ErrChaveRecusada) || chamadas != 2 || got.status != http.StatusPaymentRequired {
			t.Errorf("%s: erro = %v, chamadas = %d, chaveiro = %d; quero ErrChaveRecusada, 2 e 402", nome, err, chamadas, got.status)
		}
	}
}
