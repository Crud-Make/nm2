package ia

import (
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
