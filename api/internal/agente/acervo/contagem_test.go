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

// Spec 094, cenário 32: ligada ou desligada, o prompt diz que número tirado dos trechos é amostra, nunca o total de
// tarefas; a consulta estruturada só é citada com a chave ligada.
func TestContagem_AmostraSempreConsultaSoLigada(t *testing.T) {
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) {
		return []Trecho{{Conteudo: "tarefa 1", Fonte: "a.md"}}, nil
	}
	pedido := equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "quantas tarefas?"}}}
	for _, ligada := range []bool{false, true} {
		m := iateste.Novo(iateste.Texto("Nos trechos encontrados há 1."))
		ctx := t.Context()
		if ligada {
			ctx = ComConsultaEstruturada(ctx)
		}
		if _, err := New(buscar, m).ResponderEquipe(ctx, pedido); err != nil {
			t.Fatal(err)
		}
		p := m.Pedidos()[0]
		for _, regra := range []string{`"nos trechos encontrados", nunca o total de tarefas`, "os trechos são uma amostra", "não de tarefas"} {
			if !strings.Contains(p.Estavel, regra) {
				t.Errorf("ligada=%v: prompt sem %q", ligada, regra)
			}
		}
		if cita := strings.Contains(p.Estavel+p.Volatil, "consulta estruturada"); cita != ligada {
			t.Errorf("ligada=%v, prompt cita a consulta estruturada=%v", ligada, cita)
		}
	}
}
