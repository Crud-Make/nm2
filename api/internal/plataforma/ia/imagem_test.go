package ia

import "testing"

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

func TestConversar_AnexosAntesDoTexto(t *testing.T) {
	p := pedidoSimples()
	p.Mensagens = []Mensagem{{Papel: PapelUsuario, Texto: "leia", Imagens: []Imagem{
		{Tipo: "image/png", Dados: []byte("abc")}, {Tipo: TipoPDF, Dados: []byte("abc")},
	}}}
	igualJSON(t, "input", enviado(t, p)["input"], `[{"type":"message","role":"user","content":[
		{"type":"input_image","image_url":"data:image/png;base64,YWJj"},
		{"type":"input_file","filename":"documento.pdf","file_data":"data:application/pdf;base64,YWJj"},
		{"type":"input_text","text":"leia"}]}]`)
}
