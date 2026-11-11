package agente

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 028, cenários 1, 4, 5, 7, 9 e 10: o retorno pelo turno e pelo disparo, contra o Postgres, com o falso da IA e da Meta.

// meioDia é o relógio do teste: hoje às 12 h de São Paulo, dentro do horário do disparo.
func meioDia() time.Time {
	h := time.Now().In(fusoDoMes)
	return time.Date(h.Year(), h.Month(), h.Day(), 12, 0, 0, 0, fusoDoMes)
}

func agendar(id string, quando time.Time) ia.Chamada {
	return ia.Chamada{ID: id, Nome: ferramentaAgendarRetorno, Entrada: json.RawMessage(fmt.Sprintf(
		`{"motivo":"Conferir o depósito","paraQuando":%q,"prometido":"Ver se o valor caiu na conta"}`, quando.Format(time.RFC3339)))}
}

// cenarioDoRetorno é o cenário do turno com o relógio no meio do dia.
func cenarioDoRetorno(t *testing.T, roteiro ...iateste.Passo) *cenario {
	t.Helper()
	c := novoCenario(t, roteiro...)
	c.turno.agora = meioDia
	return c
}

// disparar roda o job do retorno vivo da conversa, já vencido, como o worker rodaria.
func (c *cenario) disparar(t *testing.T, conv pgtype.UUID, template TemplateDoAviso) error {
	t.Helper()
	return c.dispararNa(t, conv, template, 1)
}

// dispararNa roda o job na tentativa dada (a última é tentativas).
func (c *cenario) dispararNa(t *testing.T, conv pgtype.UUID, template TemplateDoAviso, tentativa int) error {
	t.Helper()
	var id pgtype.UUID
	var quando time.Time
	err := c.pool.QueryRow(t.Context(), `UPDATE retornos SET para_quando = now() - interval '1 minute'
		WHERE tenant_id = $1 AND conversa_id = $2 AND disparado_em IS NULL AND cancelado_em IS NULL
		RETURNING id, para_quando`, c.tenant, conv).Scan(&id, &quando)
	if err != nil {
		t.Fatal(err)
	}
	job := &river.Job[RetornoArgs]{
		JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: tentativas},
		Args:   RetornoArgs{TenantID: c.tenant.String(), ConversaID: conv.String(), RetornoID: id.String(), ParaQuando: quando},
	}
	return NewRetornador(c.turno, template).trabalhar(t.Context(), c.fila, job)
}

func (c *cenario) retorno(t *testing.T, conv pgtype.UUID) (disparado bool, motivoCancelamento string) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `SELECT disparado_em IS NOT NULL, coalesce(motivo_cancelamento, '') FROM retornos
		WHERE tenant_id = $1 AND conversa_id = $2 ORDER BY criado_em DESC LIMIT 1`, c.tenant, conv).Scan(&disparado, &motivoCancelamento)
	if err != nil {
		t.Fatal(err)
	}
	return disparado, motivoCancelamento
}

// Cenários 4, 1 e 5: a promessa sem agendar volta como veto; agendado, a mensagem sai; na hora, o agente volta com o combinado.
func TestRetorno_PromessaAgendaEDispara(t *testing.T) {
	quando := meioDia().Add(4 * 24 * time.Hour)
	c := cenarioDoRetorno(t,
		iateste.Chamadas(enviarTexto("1", "Combinado, te chamo na segunda!")),
		iateste.Chamadas(agendar("2", quando), enviarTexto("3", "Combinado, te chamo na segunda!")),
		iateste.Texto(""),
		iateste.Chamadas(enviarTexto("4", "Oi! Passando para ver se o depósito caiu.")),
		iateste.Texto(""),
	)
	conv := c.receber(t, "5511900000801", "vou receber dia 30, me chama depois")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if r := c.turnos(t, conv); len(r) != 1 || !strings.Contains(r[0].vetos, VetoRetorno) {
		t.Errorf("registro = %+v, quero o veto da promessa", r)
	}
	if n := c.jobs(t, "agente.retorno", conv); n != 1 {
		t.Fatalf("jobs do disparo = %d, quero 1", n)
	}
	if err := c.disparar(t, conv, nil); err != nil {
		t.Fatal(err)
	}
	want := []string{"Combinado, te chamo na segunda!", "Oi! Passando para ver se o depósito caiu."}
	if got := c.meta.enviados(); !slices.Equal(got, want) {
		t.Errorf("enviados = %q", got)
	}
	pedidos := c.modelo.Pedidos()
	if v := pedidos[len(pedidos)-2].Volatil; !strings.Contains(v, "## Retorno combinado") || !strings.Contains(v, "Ver se o valor caiu na conta") {
		t.Errorf("volátil do disparo sem o combinado: %q", v)
	}
	if disparado, _ := c.retorno(t, conv); !disparado {
		t.Error("retorno não ficou disparado")
	}
	if err := c.repetirDisparo(t, conv); err != nil { // a nova tentativa depois do turno fechado não manda de novo
		t.Fatal(err)
	}
	if n := len(c.meta.enviados()); n != 2 {
		t.Errorf("enviados = %d depois da repetição, quero 2", n)
	}
}

// repetirDisparo roda de novo o job do último retorno, já disparado (a repetição do River).
func (c *cenario) repetirDisparo(t *testing.T, conv pgtype.UUID) error {
	t.Helper()
	var id pgtype.UUID
	var quando time.Time
	err := c.pool.QueryRow(t.Context(), `SELECT id, para_quando FROM retornos WHERE tenant_id = $1 AND conversa_id = $2
		ORDER BY criado_em DESC LIMIT 1`, c.tenant, conv).Scan(&id, &quando)
	if err != nil {
		t.Fatal(err)
	}
	job := &river.Job[RetornoArgs]{
		JobRow: &rivertype.JobRow{Attempt: 2, MaxAttempts: tentativas},
		Args:   RetornoArgs{TenantID: c.tenant.String(), ConversaID: conv.String(), RetornoID: id.String(), ParaQuando: quando},
	}
	return NewRetornador(c.turno, nil).trabalhar(t.Context(), c.fila, job)
}

// Cenário 9: o cliente escreveu antes do prazo; o turno normal vê o retorno agendado e pode cancelar.
func TestRetorno_ClienteEscreveuAntes(t *testing.T) {
	quando := meioDia().Add(48 * time.Hour)
	cancelar := ia.Chamada{ID: "3", Nome: ferramentaCancelarRetorno, Entrada: json.RawMessage(`{"motivo":"O depósito já caiu"}`)}
	c := cenarioDoRetorno(t,
		iateste.Chamadas(agendar("1", quando), enviarTexto("2", "Combinado, te chamo quarta.")), iateste.Texto(""),
		iateste.Chamadas(cancelar, enviarTexto("4", "Que bom! Então está tudo certo.")), iateste.Texto(""),
	)
	conv := c.receber(t, "5511900000802", "me chama quarta para ver o depósito")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	c.receber(t, "5511900000802", "já caiu, obrigado")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	pedidos := c.modelo.Pedidos()
	if v := pedidos[2].Volatil; !strings.Contains(v, "## Retorno agendado") {
		t.Errorf("o turno normal não viu o retorno: %q", v)
	}
	if _, motivo := c.retorno(t, conv); motivo != "O depósito já caiu" {
		t.Errorf("motivo do cancelamento = %q", motivo)
	}
}

// Cenário 7: fora da janela e sem template, não envia, avisa a Central e cancela com o motivo.
func TestRetorno_ForaDaJanelaSemTemplate(t *testing.T) {
	c := cenarioDoRetorno(t, iateste.Chamadas(agendar("1", meioDia().Add(48*time.Hour)), enviarTexto("2", "Combinado, te chamo.")), iateste.Texto(""))
	conv := c.receber(t, "5511900000803", "me chama depois")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	c.exec(t, `UPDATE conversas SET janela_aberta_ate = now() - interval '1 hour' WHERE tenant_id = $1 AND id = $2`, c.tenant, conv)
	semTemplate := func(context.Context, pgtype.UUID) (conversa.Modelo, bool, error) {
		return conversa.Modelo{}, false, nil
	}
	if err := c.disparar(t, conv, semTemplate); err != nil {
		t.Fatal(err)
	}
	if n := len(c.meta.enviados()); n != 1 {
		t.Errorf("enviados = %d, quero só a resposta do turno", n)
	}
	if _, motivo := c.retorno(t, conv); motivo != canceladoTemplate.texto {
		t.Errorf("motivo = %q", motivo)
	}
	var avisos int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'aviso_sem_template'
		AND ref_id = $2 AND titulo = 'Retorno combinado não saiu: falta template'`, c.tenant, conv).Scan(&avisos)
	if err != nil || avisos != 1 {
		t.Errorf("avisos = %d (%v)", avisos, err)
	}
}

// Cenário 10: a conversa com a equipe na hora do retorno cancela com o motivo, sem mandar nada.
func TestRetorno_ComAEquipeCancela(t *testing.T) {
	c := cenarioDoRetorno(t, iateste.Chamadas(agendar("1", meioDia().Add(48*time.Hour)), enviarTexto("2", "Combinado, te chamo.")), iateste.Texto(""))
	conv := c.receber(t, "5511900000804", "me chama depois")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	c.exec(t, `UPDATE conversas SET atendimento = 'aguardando_humano', aguardando_desde = now() WHERE tenant_id = $1 AND id = $2`, c.tenant, conv)
	if err := c.disparar(t, conv, nil); err != nil {
		t.Fatal(err)
	}
	if n := len(c.meta.enviados()); n != 1 {
		t.Errorf("enviados = %d, quero só a resposta do turno", n)
	}
	if disparado, motivo := c.retorno(t, conv); disparado || motivo != canceladoForaDaIA.texto {
		t.Errorf("disparado = %v, motivo = %q", disparado, motivo)
	}
}
