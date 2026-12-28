package processos

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/producao"
)

// O rascunho que a IA não terminou não chega à pessoa como pronto (spec 090, item 9).
func TestTextoDaRedacao_Incompleto(t *testing.T) {
	inteiro := producao.Documento{Nome: "Petição", Conteudo: "DOS FATOS"}
	cortado := producao.Documento{Nome: "Petição", Conteudo: "DOS FATOS\n\n[TEXTO INCOMPLETO: a IA parou aqui.]"}
	if s, _ := textoDaRedacao(producao.PedidoRedigir{}, inteiro, nil); !strings.Contains(s, "Rascunho pronto") {
		t.Errorf("inteiro: %q", s)
	}
	if s, _ := textoDaRedacao(producao.PedidoRedigir{}, cortado, nil); strings.Contains(s, "pronto") || !strings.Contains(s, "pela metade") {
		t.Errorf("cortado: %q", s)
	}
}
