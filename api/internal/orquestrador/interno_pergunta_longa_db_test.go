package orquestrador

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// A última pergunta vai inteira ao modelo (spec 057); só acima do teto ela é cortada, e a resposta diz que leu o começo.
func TestInterno_PerguntaLongaVaiInteira(t *testing.T) {
	casos := []struct {
		nome    string
		letras  int
		cortada bool
	}{{"documento colado", 30000, false}, {"acima do teto", 90000, true}}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoInterno(t, classificou("nenhum", 0.9), iateste.Texto("Resumi o texto."))
			e := a.equipe(t)
			a.falar(t, &e, strings.Repeat("a", c.letras)+" qual é o prazo?")
			for i, p := range a.modelo.Pedidos() {
				if fim := p.Mensagens[len(p.Mensagens)-1].Texto; strings.HasSuffix(fim, "qual é o prazo?") == c.cortada {
					t.Errorf("chamada %d ao modelo recebeu %d letras, cortada quer %v", i, len(fim), c.cortada)
				}
			}
			rs := a.respostas(t, e)
			if len(rs) != 1 || !strings.HasSuffix(rs[0], "Resumi o texto.") || strings.Contains(rs[0], "só o começo") != c.cortada {
				t.Errorf("respostas = %q; aviso de corte quer %v", rs, c.cortada)
			}
		})
	}
}
