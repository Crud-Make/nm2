package equipe

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// A área que só pode propor (coordenador, internet) não oferece lembrar: ele viraria cartão no lugar da tarefa pedida.
func TestOfereceLembrar_SoOndeGravaNaHora(t *testing.T) {
	p := Pedido{Lembrar: func(context.Context, ia.Chamada) ia.Resultado { return ia.Resultado{} }}
	for nome, c := range map[string]struct {
		portao *Portao
		quer   bool
	}{
		"área direta":     {&Portao{Dominio: "tarefas", Teto: TetoPadrao}, true},
		"só propõe":       {&Portao{Dominio: "tarefas", Teto: TetoPadrao, SoPropoe: true}, false},
		"só lê":           {&Portao{Dominio: "tarefas", Teto: TetoPadrao, SoLeitura: true}, false},
		"leu ordem":       {&Portao{Dominio: "tarefas", Teto: TetoPadrao, LeuOrdem: true}, false},
		"Caco suspenso":   {&Portao{Dominio: "tarefas", Teto: TetoPadrao, Suspenso: true}, false},
		"teto consultivo": {&Portao{Dominio: "tarefas", Teto: NivelConsultivo}, false},
	} {
		if tem := p.OfereceLembrar(ComPortao(t.Context(), c.portao)); tem != c.quer {
			t.Errorf("%s: oferece = %v, quero %v", nome, tem, c.quer)
		}
	}
	if (Pedido{}).OfereceLembrar(t.Context()) {
		t.Error("sem quem grave, não oferece")
	}
}
