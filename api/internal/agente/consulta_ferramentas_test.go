package agente

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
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
