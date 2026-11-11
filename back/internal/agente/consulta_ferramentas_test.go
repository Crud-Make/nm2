package agente

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

func chamarConsultarEquipe(id string) ia.Chamada {
	return ia.Chamada{ID: id, Nome: ferramentaConsultarEquipe, Entrada: json.RawMessage(corpoConsulta)}
}

// consultaDaConversa lê status, origem e quantas falas a consulta congelou; vazio sem consulta.
func (c *cenario) consultaDaConversa(t *testing.T, conv pgtype.UUID) (status, origem string, falas int) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `SELECT coalesce(max(status), ''), coalesce(max(origem), ''),
		coalesce(max(jsonb_array_length(falas)), 0) FROM consultas WHERE tenant_id = $1 AND conversa_id = $2`,
		c.tenant, conv).Scan(&status, &origem, &falas)
	if err != nil {
		t.Fatal(err)
	}
	return status, origem, falas
}

// Cenários 1, 2 e 3: o agente consulta, continua o turno e diz que vai confirmar; a segunda consulta é recusada.
func TestTurno_ConsultaEContinua(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(chamarConsultarEquipe("1"), chamarConsultarEquipe("2")),
		iateste.Chamadas(enviarTexto("3", "Vou confirmar com a equipe e volto com a resposta.")),
		iateste.Texto(""),
	)
	conv := c.receber(t, "5511900002101", "posso remarcar para sexta?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if status, origem, falas := c.consultaDaConversa(t, conv); status != ConsultaAguardandoEquipe || origem != OrigemAgente || falas != 1 {
		t.Errorf("consulta = %s %s %d falas", status, origem, falas)
	}
	if at, _ := c.atendimento(t, conv); at != "ia" {
		t.Errorf("atendimento = %s, quero ia: a consulta não passa a conversa", at)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"Vou confirmar com a equipe e volto com a resposta."}) {
		t.Errorf("enviados = %q", got)
	}
	resultados := c.modelo.Pedidos()[1].Mensagens
	ultimo := resultados[len(resultados)-1].Resultados
	if len(ultimo) != 2 || ultimo[0].Erro || !ultimo[1].Erro || !strings.Contains(ultimo[1].Conteudo, "Já existe consulta aberta") {
		t.Errorf("resultados = %+v", ultimo)
	}
}

// Cenário 4: no 2º veto de promessa o sistema abre a consulta com a mensagem barrada e a mensagem sai.
func TestTurno_SegundoVetoAbreConsulta(t *testing.T) {
	promessa := "Vou verificar com o advogado e te falo."
	c := novoCenario(t,
		iateste.Chamadas(enviarTexto("1", promessa)),
		iateste.Chamadas(enviarTexto("2", promessa)),
		iateste.Texto(""),
	)
	conv := c.receber(t, "5511900002102", "o escritório aceita meu caso?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if status, origem, _ := c.consultaDaConversa(t, conv); status != ConsultaAguardandoEquipe || origem != OrigemVeto {
		t.Errorf("consulta = %s %s, quero aberta pelo veto", status, origem)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{promessa}) {
		t.Errorf("enviados = %q", got)
	}
	if rs := c.turnos(t, conv); len(rs) != 1 || strings.Count(rs[0].vetos, VetoConsulta) != 2 {
		t.Errorf("turnos = %+v, quero os dois vetos registrados", rs)
	}
}

// Cenário 9: com consulta aberta o turno seguinte segue normal, leva a consulta no contexto e a promessa passa.
func TestTurno_ConsultaAbertaLiberaAPromessa(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(chamarConsultarEquipe("1")),
		iateste.Chamadas(enviarTexto("2", "Vou confirmar com a equipe.")),
		iateste.Texto(""),
		iateste.Chamadas(enviarTexto("3", "Ainda vou confirmar com a equipe.")),
		iateste.Texto(""),
	)
	conv := c.receber(t, "5511900002103", "posso remarcar?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	c.receber(t, "5511900002103", "e aí?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"Vou confirmar com a equipe.", "Ainda vou confirmar com a equipe."}) {
		t.Errorf("enviados = %q", got)
	}
	pedidos := c.modelo.Pedidos()
	if v := pedidos[len(pedidos)-1].Volatil; !strings.Contains(v, "Consulta à equipe aberta") {
		t.Errorf("contexto sem a consulta:\n%s", v)
	}
}

// abrirParaOTurno abre a consulta da conversa no estado pedido, como se a equipe já tivesse respondido.
func (c *cenario) abrirParaOTurno(t *testing.T, conv pgtype.UUID, status string) {
	t.Helper()
	nova := NovaConsulta{Titulo: "Remarcar", Situacao: "O cliente quer sexta", Falta: "Pode sexta?", Tipo: "agendamento"}
	if _, err := AbrirConsulta(t.Context(), c.pool, PedidoConsulta{Tenant: c.tenant, Conversa: conv, Origem: OrigemAgente, Nova: nova}); err != nil {
		t.Fatal(err)
	}
	c.exec(t, `UPDATE consultas SET status = $2 WHERE tenant_id = $1 AND conversa_id = $3`, c.tenant, status, conv)
}

// ultimoEvento lê o status da consulta e o tipo, quem e texto do último evento.
func (c *cenario) ultimoEvento(t *testing.T, conv pgtype.UUID) (status, tipo, quem, texto string) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `SELECT c.status, e.tipo, e.quem, coalesce(e.texto, '') FROM consultas c
		JOIN eventos_consulta e ON e.consulta_id = c.id WHERE c.tenant_id = $1 AND c.conversa_id = $2
		ORDER BY e.criado_em DESC, e.id DESC LIMIT 1`, c.tenant, conv).Scan(&status, &tipo, &quem, &texto)
	if err != nil {
		t.Fatal(err)
	}
	return status, tipo, quem, texto
}

// Cenário 8: o cliente responde ao que a equipe pediu; o agente leva pela atualizar_consulta e a consulta volta à equipe.
func TestTurno_AtualizaConsulta(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaAtualizarConsulta, Entrada: json.RawMessage(`{"texto":"Sexta às 10h serve"}`)}),
		iateste.Chamadas(enviarTexto("2", "Anotei, já passei para a equipe.")),
		iateste.Texto(""),
	)
	conv := c.receber(t, "5511900002104", "quero remarcar")
	c.abrirParaOTurno(t, conv, ConsultaAguardandoCliente)
	c.receber(t, "5511900002104", "sexta às 10h serve")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if status, tipo, quem, texto := c.ultimoEvento(t, conv); status != ConsultaAguardandoEquipe || tipo != EventoAtualizada ||
		quem != QuemAgente || texto != "Sexta às 10h serve" {
		t.Errorf("consulta = %s, evento = %s %s %q", status, tipo, quem, texto)
	}
	for _, nome := range []string{EventoConsultaAberta, EventoConsultaAtualizada} {
		if n := testebanco.Eventos(t, c.pool, c.tenant, nome); n != 1 {
			t.Errorf("%s no barramento = %d, quero 1", nome, n)
		}
	}
}

// Cenário 11: o cliente resolveu sozinho; o agente fecha e o evento registra que foi ele.
func TestTurno_FechaConsulta(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaFecharConsulta, Entrada: json.RawMessage(`{"motivo":"O cliente já remarcou"}`)}),
		iateste.Chamadas(enviarTexto("2", "Que bom que deu certo!")),
		iateste.Texto(""),
	)
	conv := c.receber(t, "5511900002105", "quero remarcar")
	c.abrirParaOTurno(t, conv, ConsultaAguardandoEquipe)
	c.receber(t, "5511900002105", "já resolvi, obrigado")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if status, tipo, quem, texto := c.ultimoEvento(t, conv); status != ConsultaCancelada || tipo != EventoFechada ||
		quem != QuemAgente || texto != "O cliente já remarcou" {
		t.Errorf("consulta = %s, evento = %s %s %q", status, tipo, quem, texto)
	}
	if n := testebanco.Eventos(t, c.pool, c.tenant, EventoConsultaFechada); n != 1 {
		t.Errorf("%s no barramento = %d, quero 1", EventoConsultaFechada, n)
	}
}
