package reunioes

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 117, item 3: a agenda inteira vem da leitura da operação; sem ela oferecida, o prompt não a cita.
func TestAgenda_InteiraSoComALeitura(t *testing.T) {
	for _, ls := range [][]equipe.LeituraComum{nil, {{Ferramenta: ia.Ferramenta{Nome: "ver_operacao", Nivel: 1}}}} {
		m := iateste.Novo(iateste.Texto("ok"))
		if _, err := New(nil, m).ResponderEquipe(t.Context(), equipe.Pedido{Leituras: ls}); err != nil {
			t.Fatal(err)
		}
		if cita := strings.Contains(m.Pedidos()[0].Estavel, "ver_operacao"); cita != (len(ls) > 0) {
			t.Errorf("com %d leituras, cita ver_operacao = %v", len(ls), cita)
		}
	}
}
