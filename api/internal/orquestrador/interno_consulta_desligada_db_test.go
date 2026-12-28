package orquestrador

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 094, cenário 32: com a consulta estruturada desligada, a pergunta com "quantos" em outro domínio responde como
// antes dela: o texto do agente sai igual, sem prefixo, e o classificador não cita registros.
func TestResponder_DesligadaQuantosSaiSemPrefixo(t *testing.T) {
	for dominio, pergunta := range map[string]string{
		dominioFinanceiro: "quantos recebimentos tivemos este mês?", dominioAgenda: "quantas reuniões tenho hoje?"} {
		t.Run(dominio, func(t *testing.T) {
			const resposta = "São 3."
			a := novoInterno(t, iateste.Texto(`{"dominio":"`+dominio+`","confianca":0.9}`))
			doDominio, registros := &agenteFalso{resposta: equipe.Resposta{Texto: resposta}}, &agenteFalso{}
			a.n.agentes.Financeiro, a.n.agentes.Agenda, a.n.agentes.Registros = doDominio, doDominio, registros
			a.n.ComConsultaEstruturada(ligadaFixa(false))
			e := a.equipe(t)
			if _, err := a.pool.Exec(t.Context(), `UPDATE chat_mensagens SET texto = $3 WHERE tenant_id = $1 AND id = $2`,
				e.tenant, e.mensagem, pergunta); err != nil {
				t.Fatal(err)
			}
			a.perguntar(t, e)
			if r := a.respostas(t, e); len(r) != 1 || r[0] != resposta {
				t.Errorf("respostas = %q", r)
			}
			if doDominio.chamadas() != 1 || registros.chamadas() != 0 || strings.Contains(a.modelo.Pedidos()[0].Estavel, dominioRegistros) {
				t.Errorf("domínio %d, registros %d chamadas", doDominio.chamadas(), registros.chamadas())
			}
		})
	}
}
