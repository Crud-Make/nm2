package agente

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 049-A, "Agente integrado": a ferramenta devolve o mesmo JSON do painel para o tenant da conversa; o
// dinheiro de outro escritório não aparece.
func TestTurno_LerPainelEmpresarial(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaPainelEmpresarial, Entrada: json.RawMessage(`{"periodo":"mensal"}`)}),
		iateste.Chamadas(enviarTexto("2", "Entrou R$ 1.234,00.")),
		iateste.Texto(""),
	)
	var outro pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Outro') RETURNING id`).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	pagar := func(tenant pgtype.UUID, centavos int64) {
		c.exec(t, `WITH ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511988887777', 'X') RETURNING id),
			h AS (INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma, situacao)
			      SELECT $1, id, 'Ação', 1, 'parcelado', 'ativo' FROM ct RETURNING id)
			INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento, situacao, pago_em)
			SELECT $1, id, 1, $2, current_date, 'paga', now() FROM h`, tenant, centavos)
	}
	pagar(c.tenant, 123400)
	pagar(outro, 999900)

	conv := c.receber(t, "5511900000249", "quanto entrou este mês?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	esperado, err := painel.VerEmpresarial(t.Context(), c.pool, semNomes, sessao.Identidade{TenantID: c.tenant}, "mensal", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	quero, _ := json.Marshal(esperado)
	var achou bool
	for _, p := range c.modelo.Pedidos() {
		for _, m := range p.Mensagens {
			for _, r := range m.Resultados {
				if strings.Contains(r.Conteudo, `"entrou"`) {
					achou = true
					if r.Conteudo != string(quero) {
						t.Errorf("ferramenta = %s\nendpoint = %s", r.Conteudo, quero)
					}
					if strings.Contains(r.Conteudo, "999900") {
						t.Error("painel do agente trouxe dinheiro de outro escritório")
					}
				}
			}
		}
	}
	if !achou || esperado.Entrou.Centavos != 123400 {
		t.Fatalf("resultado da ferramenta achado=%v recebido=%d", achou, esperado.Entrou.Centavos)
	}
}
