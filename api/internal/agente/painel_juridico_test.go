package agente

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 049-B, "Agente integrado": a ferramenta lê o painel Jurídico do tenant da conversa; o prazo de outro
// escritório não aparece.
func TestTurno_LerPainelJuridico(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaPainelJuridico, Entrada: json.RawMessage(`{}`)}),
		iateste.Chamadas(enviarTexto("2", "Você tem um prazo fatal.")),
		iateste.Texto(""),
	)
	var outro pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Outro') RETURNING id`).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	tarefa := func(tenant pgtype.UUID, descricao string) {
		c.exec(t, `INSERT INTO tarefas (tenant_id, descricao, prazo, origem) VALUES ($1, $2, now() + interval '1 hour', 'pessoa')`, tenant, descricao)
	}
	tarefa(c.tenant, "Contestação do nosso")
	tarefa(outro, "Recurso do vizinho")

	conv := c.receber(t, "5511900000249", "tenho prazo fatal?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	var achou bool
	for _, p := range c.modelo.Pedidos() {
		for _, m := range p.Mensagens {
			for _, r := range m.Resultados {
				if strings.Contains(r.Conteudo, `"prazosFatais"`) {
					achou = true
					if !strings.Contains(r.Conteudo, "Contestação do nosso") || strings.Contains(r.Conteudo, "vizinho") {
						t.Errorf("ferramenta = %s", r.Conteudo)
					}
				}
			}
		}
	}
	if !achou {
		t.Fatal("resultado da ferramenta não apareceu")
	}
}
