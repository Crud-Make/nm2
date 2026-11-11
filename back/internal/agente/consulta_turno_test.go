package agente

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// rodarResposta roda o último turno da resposta enfileirado para a conversa, como o worker rodaria.
func (c *cenario) rodarResposta(t *testing.T, conv pgtype.UUID, tentativa int) error {
	t.Helper()
	var evento string
	err := c.pool.QueryRow(t.Context(), `SELECT args->>'evento_id' FROM river_job WHERE kind = 'agente.consulta_respondida'
		AND args->>'conversa_id' = $1 ORDER BY id DESC LIMIT 1`, conv.String()).Scan(&evento)
	if err != nil {
		t.Fatal(err)
	}
	job := &river.Job[RespondidaArgs]{
		JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: tentativas},
		Args:   RespondidaArgs{TenantID: c.tenant.String(), ConversaID: conv.String(), EventoID: evento},
	}
	return NewRespondedor(c.turno).trabalhar(t.Context(), c.fila, job)
}

// Spec 021, cenário 7: o agente retoma pelo turno normal com a decisão da equipe na abertura; a repetição do job não
// manda de novo.
func TestConsulta_RespostaVoltaAoCliente(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Boa notícia: podemos remarcar para sexta às 10h.")), iateste.Texto(""))
	conv := c.receber(t, "5511900000901", "dá para remarcar para sexta?")
	consulta := consultaAberta(t, c.pool, c.tenant, conv)
	_, err := ResponderConsulta(t.Context(), c.pool, c.fila, PedidoResposta{
		Tenant: c.tenant, Consulta: consulta, Usuario: novoUsuario(t, c.pool, c.tenant, "Dra. Ana"),
		Acao: AcaoResolvi, Texto: "Pode remarcar para sexta às 10h",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.rodarResposta(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"Boa notícia: podemos remarcar para sexta às 10h."}) {
		t.Errorf("enviados = %q", got)
	}
	v := c.modelo.Pedidos()[0].Volatil
	if !strings.Contains(v, "## Resposta da equipe") || !strings.Contains(v, "A equipe decidiu: Pode remarcar para sexta às 10h") ||
		!strings.Contains(v, "Podemos remarcar para sexta?") {
		t.Errorf("volátil sem a decisão da equipe: %q", v)
	}
	if err := c.rodarResposta(t, conv, 2); err != nil {
		t.Fatal(err)
	}
	if n := len(c.meta.enviados()); n != 1 {
		t.Errorf("enviados = %d depois da repetição, quero 1", n)
	}
}

// Cenário 5: preciso do cliente manda o agente perguntar e lembrar de atualizar a consulta.
func TestBlocoDaResposta_PrecisoDoCliente(t *testing.T) {
	e := &execucao{resposta: &RespostaDaEquipe{Acao: AcaoPrecisoDoCliente, Titulo: "Documento", Falta: "Qual o CPF?", Texto: "Peça o RG"}}
	b := blocoDaResposta(e)
	if !strings.Contains(b, "A equipe precisa de uma informação do cliente: Peça o RG") || !strings.Contains(b, "atualizar_consulta") {
		t.Errorf("bloco = %q", b)
	}
	if blocoDaResposta(&execucao{}) != "" {
		t.Error("turno sem resposta da equipe ganhou bloco")
	}
}

// Cenário 7: com o atendimento automático desligado, a resposta não fica em silêncio: a Central avisa a equipe.
func TestConsulta_RespostaComAgenteDesligadoAvisa(t *testing.T) {
	c := novoCenario(t)
	conv := c.receber(t, "5511900000902", "dá para remarcar?")
	consulta := consultaAberta(t, c.pool, c.tenant, conv)
	_, err := ResponderConsulta(t.Context(), c.pool, c.fila, PedidoResposta{
		Tenant: c.tenant, Consulta: consulta, Usuario: novoUsuario(t, c.pool, c.tenant, "Dra. Ana"), Acao: AcaoResolvi, Texto: "Pode",
	})
	if err != nil {
		t.Fatal(err)
	}
	c.exec(t, `UPDATE agentes SET ligado = false WHERE tenant_id = $1 AND papel = 'atendimento'`, c.tenant)
	if err := c.rodarResposta(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if n := c.avisos(t, conv, "agente_falhou", tituloRespostaParada); n != 1 || len(c.meta.enviados()) != 0 {
		t.Errorf("avisos = %d, enviados %d; quero 1 aviso e nada enviado", n, len(c.meta.enviados()))
	}
}
