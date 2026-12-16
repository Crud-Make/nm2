package ia

import (
	"strings"
	"testing"
)

func TestLerStreamRemontaTextoEFerramenta(t *testing.T) {
	sse := `event: message_start
data: {"type":"message_start","message":{"content":[],"usage":{"input_tokens":10}}}

data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Olá, "}}
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"mundo"}}
data: {"type":"content_block_stop","index":0}
data: {"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"t1","name":"x","input":{}}}
data: {"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{\"a\":"}}
data: {"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"1}"}}
data: {"type":"content_block_stop","index":1}
data: {"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"output_tokens":7}}
data: {"type":"message_stop"}
`
	var ultimo string
	c, err := lerStream(strings.NewReader(sse), func(s string) { ultimo = s })
	if err != nil {
		t.Fatal(err)
	}
	r, err := ler(ModeloConversa, c)
	if err != nil {
		t.Fatal(err)
	}
	if r.Texto != "Olá, mundo" || ultimo != "Olá, mundo" || len(r.Chamadas) != 1 || string(r.Chamadas[0].Entrada) != `{"a":1}` {
		t.Fatalf("texto=%q parcial=%q chamadas=%+v", r.Texto, ultimo, r.Chamadas)
	}
	if c.StopReason != "tool_use" || c.Usage.Input != 10 || c.Usage.Output != 7 {
		t.Fatalf("parada/uso: %+v", c)
	}
}

func TestLerStreamSemFimFalha(t *testing.T) {
	if _, err := lerStream(strings.NewReader(`data: {"type":"message_start","message":{"usage":{}}}`), nil); err == nil {
		t.Fatal("esperava erro sem message_stop")
	}
}
