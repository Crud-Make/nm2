package automacao

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func (a *motor) ligadaHa(t *testing.T, regra pgtype.UUID, intervalo string) {
	t.Helper()
	if _, err := a.pool.Exec(t.Context(), `UPDATE regras_automacao SET ligada_em = now() - $2::interval WHERE id = $1`, regra, intervalo); err != nil {
		t.Fatal(err)
	}
}

// paradaHa cria a conversa cuja última mensagem é do escritório, há tantas horas.
func (a *motor) paradaHa(t *testing.T, horas time.Duration) pgtype.UUID {
	t.Helper()
	conversa := a.novaConversa(t, a.tenantA, time.Now().Add(-horas*time.Hour))
	a.saida(t, conversa, horas)
	return conversa
}

func (a *motor) saida(t *testing.T, conversa pgtype.UUID, horas time.Duration) {
	t.Helper()
	_, err := a.pool.Exec(t.Context(), `WITH m AS (INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
			VALUES ($1, $2, 'whatsapp', uuidv7()::text, 'saida', 'text', '{}', 'enviada', $3))
		UPDATE conversas SET ultima_mensagem_em = $3 WHERE id = $2`, a.tenantA, conversa, time.Now().Add(-horas*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
}

func (a *motor) varrerAgora(t *testing.T) {
	t.Helper()
	if err := a.m.varrer(t.Context(), time.Now()); err != nil {
		t.Fatal(err)
	}
}

// Spec 018, item 5: ligar a regra não cobra as conversas que já estavam paradas; só as que pararam depois.
func TestSemRespostaContaDeQuandoARegraFoiLigada(t *testing.T) {
	a := novoMotor(t)
	a.paradaHa(t, 72)
	regra := a.criar(t, semRespostaJSON)
	a.varrerAgora(t)
	if n := len(a.execucoes(t, regra)); n != 0 {
		t.Fatalf("ligar a regra disparou para %d conversas antigas", n)
	}
	a.ligadaHa(t, regra, "60 hours")
	a.paradaHa(t, 50)
	a.varrerAgora(t)
	if n := len(a.execucoes(t, regra)); n != 1 {
		t.Errorf("execuções = %d, quero só a da conversa que parou com a regra ligada", n)
	}
}

// Pausar e ligar recomeça a conta; ligar a que já está ligada não mexe.
func TestLigarGravaDesdeQuando(t *testing.T) {
	a := novoMotor(t)
	regra := a.criar(t, semRespostaJSON)
	a.ligadaHa(t, regra, "60 hours")
	desde := func() string {
		return a.campo(t, `SELECT (ligada_em < now() - interval '59 hours')::text FROM regras_automacao WHERE id = $1`, regra)
	}
	mudar := func(acao string) {
		t.Helper()
		if w := a.chamar(t, "POST", "/v1/automacoes/"+regra.String()+"/"+acao, "admin-a", ""); w.Code >= 300 {
			t.Fatalf("%s: %d %s", acao, w.Code, w.Body)
		}
	}
	mudar("ligar")
	if got := desde(); got != "true" {
		t.Errorf("ligar a já ligada mudou desde quando: %s", got)
	}
	mudar("pausar")
	mudar("ligar")
	if got := desde(); got != "false" {
		t.Errorf("ligar de novo não recomeçou a conta: %s", got)
	}
}

// A execução que esperou não cobra a conversa que andou nesse meio tempo, e diz por quê.
func TestSemRespostaConfereAAncoraAntesDeMandar(t *testing.T) {
	a := novoMotor(t)
	parada, andou := a.paradaHa(t, 72), a.paradaHa(t, 72)
	regra := a.criar(t, semRespostaJSON)
	a.ligadaHa(t, regra, "100 hours")
	a.varrerAgora(t)
	a.saida(t, andou, 1)
	for _, id := range a.execucoes(t, regra) {
		if _, err := a.m.executar(t.Context(), a.tenantA, id, a.meioDia); err != nil {
			t.Fatal(err)
		}
	}
	lido := func(conversa pgtype.UUID) string {
		return a.campo(t, `SELECT resultado || ' ' || acoes::text FROM execucoes_automacao WHERE regra_id = $1 AND conversa_id = $2`, regra, conversa)
	}
	if got := lido(parada); !strings.HasPrefix(got, "sucesso") {
		t.Errorf("conversa parada: %s, quero sucesso", got)
	}
	if got := lido(andou); !strings.HasPrefix(got, "pulada") || !strings.Contains(got, motivoConversaAndou) {
		t.Errorf("conversa que andou: %s, quero pulada com o motivo", got)
	}
	if n := a.acoes.quantas(); n != 1 {
		t.Errorf("ações = %d, quero 1", n)
	}
}
