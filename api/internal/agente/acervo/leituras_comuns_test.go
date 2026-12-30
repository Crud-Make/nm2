package acervo

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 117, item 3: o dado que veio da leitura comum vale como material achado, a que falhou não vira "não encontrei" e a vazia não
// deixa o modelo responder de cabeça.
func TestAcervo_LeituraComumContaComoMaterial(t *testing.T) {
	for nome, c := range map[string]struct {
		lida equipe.Lida
		quer string
	}{
		"achou":  {equipe.Lida{Achou: true}, "Está com a Lia."},
		"falhou": {equipe.Lida{NaoLeu: true}, SemBusca},
		"vazia":  {equipe.Lida{}, SemAcervo},
	} {
		t.Run(nome, func(t *testing.T) {
			p := perguntaSobreMaria()
			p.Leituras = []equipe.LeituraComum{{Ferramenta: ia.Ferramenta{Nome: "ver_comum", Nivel: 1},
				Ler: func(context.Context, ia.Chamada, equipe.Pedido) equipe.Lida { return c.lida }}}
			m := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "1", Nome: "ver_comum"}), iateste.Texto("Está com a Lia."))
			if r, err := New(buscaCom(), m).ResponderEquipe(t.Context(), p); err != nil || r.Texto != c.quer {
				t.Errorf("texto = %q, %v; quer %q", r.Texto, err, c.quer)
			}
		})
	}
}
