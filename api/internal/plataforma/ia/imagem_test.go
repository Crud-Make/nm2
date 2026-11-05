package ia

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestImagemAceita(t *testing.T) {
	casos := []struct {
		tipo    string
		tamanho int
		quer    bool
	}{
		{"image/png", 100, true},
		{"image/jpeg", 7 << 20, true},
		{"image/heic", 100, false},
		{"image/jpeg", 8 << 20, false}, // 8 MB vira mais de 10 MB em base64
	}
	for _, c := range casos {
		if got := ImagemAceita(c.tipo, c.tamanho); got != c.quer {
			t.Errorf("ImagemAceita(%q, %d) = %v", c.tipo, c.tamanho, got)
		}
	}
}

func TestMontar_ImagemAntesDoTexto(t *testing.T) {
	c, err := montar(Pedido{Modelo: ModeloRapido, MaxTokens: 10, Mensagens: []Mensagem{{
		Papel: PapelUsuario, Texto: "leia", Imagens: []Imagem{{Tipo: "image/png", Dados: []byte("abc")}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	var blocos []map[string]any
	if err := json.Unmarshal(c.Messages[0].Content, &blocos); err != nil {
		t.Fatal(err)
	}
	bruto := string(c.Messages[0].Content)
	if len(blocos) != 2 || blocos[0]["type"] != "image" || blocos[1]["type"] != "text" ||
		!strings.Contains(bruto, `"source":{"type":"base64","media_type":"image/png","data":"YWJj"}`) {
		t.Fatalf("conteúdo: %s", bruto)
	}
}

func TestMontar_PDFViraDocumento(t *testing.T) {
	c, err := montar(Pedido{Modelo: ModeloRapido, MaxTokens: 10, Mensagens: []Mensagem{{
		Papel: PapelUsuario, Texto: "leia", Imagens: []Imagem{{Tipo: TipoPDF, Dados: []byte("abc")}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	bruto := string(c.Messages[0].Content)
	if !strings.Contains(bruto, `{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"YWJj"}}`) {
		t.Errorf("bloco do PDF: %s", bruto)
	}
}
