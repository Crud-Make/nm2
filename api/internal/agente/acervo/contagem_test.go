package acervo

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 094, cenário 32: ligada ou desligada, o prompt chama número de trechos de "nos trechos encontrados" e as
// contagens do Drive são de arquivos; marcado, o pedido ganha a nota de contagem indisponível.
func TestContagem_PromptENotaDoPedidoMarcado(t *testing.T) {
	if !strings.Contains(prompt, `"nos trechos encontrados"`) || !strings.Contains(prompt, "não de\ntarefas") {
		t.Fatal("prompt do acervo sem a regra de contagem da spec 094")
	}
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) {
		return []Trecho{{Conteudo: "tarefa 1", Fonte: "a.md"}}, nil
	}
	pedido := equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "quantas tarefas?"}}}
	for _, marcado := range []bool{false, true} {
		m := iateste.Novo(iateste.Texto("Nos trechos encontrados há 1."))
		ctx := t.Context()
		if marcado {
			ctx = ComContagemIndisponivel(ctx)
		}
		if _, err := New(buscar, m).ResponderEquipe(ctx, pedido); err != nil {
			t.Fatal(err)
		}
		if tem := strings.Contains(m.Pedidos()[0].Volatil, "## Contagem indisponível"); tem != marcado {
			t.Fatalf("marcado=%v, nota no pedido=%v", marcado, tem)
		}
	}
}
