package agente

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 028, cenários 6, 7, 8 e 10: horário, template, falhas e opt-out do disparo.

// comRetorno cria a conversa do cliente com um retorno agendado pelo turno.
func comRetorno(t *testing.T, cliente string, depois ...iateste.Passo) (*cenario, pgtype.UUID) {
	t.Helper()
	roteiro := append([]iateste.Passo{
		iateste.Chamadas(agendar("1", meioDia().Add(48*time.Hour)), enviarTexto("2", "Combinado, te chamo.")), iateste.Texto(""),
	}, depois...)
	c := cenarioDoRetorno(t, roteiro...)
	conv := c.receber(t, cliente, "me chama depois")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	return c, conv
}

func (c *cenario) avisos(t *testing.T, conv pgtype.UUID, tipo, titulo string) int {
	t.Helper()
	var n int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND ref_id = $2 AND tipo = $3
		AND titulo = $4`, c.tenant, conv, tipo, titulo).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func (c *cenario) fecharJanela(t *testing.T, conv pgtype.UUID) {
	t.Helper()
	c.exec(t, `UPDATE conversas SET janela_aberta_ate = now() - interval '1 hour' WHERE tenant_id = $1 AND id = $2`, c.tenant, conv)
}

// Cenário 7: fora da janela, com o template de retorno aprovado, o template sai e o retorno fica disparado.
func TestRetorno_ForaDaJanelaComTemplate(t *testing.T) {
	c, conv := comRetorno(t, "5511900000811")
	c.fecharJanela(t, conv)
	var modelo pgtype.UUID
	err := c.pool.QueryRow(t.Context(), `INSERT INTO templates_whatsapp (tenant_id, waba_id, meta_id, nome, idioma, categoria,
		situacao, componentes, contrato_hash) VALUES ($1, 'waba', 'm1', 'retorno', 'pt_BR', 'utilidade', 'aprovado', '[]', 'h')
		RETURNING id`, c.tenant).Scan(&modelo)
	if err != nil {
		t.Fatal(err)
	}
	template := func(context.Context, pgtype.UUID) (conversa.Modelo, bool, error) {
		return conversa.Modelo{ID: modelo, Nome: "retorno", Idioma: "pt_BR", Situacao: "aprovado", Suportado: true,
			Texto: "Olá! Passando para retomar o que combinamos."}, true, nil
	}
	if err := c.disparar(t, conv, template); err != nil {
		t.Fatal(err)
	}
	want := []string{"Combinado, te chamo.", "Olá! Passando para retomar o que combinamos."}
	if got := c.meta.enviados(); !slices.Equal(got, want) {
		t.Errorf("enviados = %q", got)
	}
	if disparado, motivo := c.retorno(t, conv); !disparado || motivo != "" {
		t.Errorf("disparado = %v, motivo = %q", disparado, motivo)
	}
}

// Cenário 8: o template que falha na última tentativa avisa a Central e o retorno não fica vivo.
func TestRetorno_TemplateFalhaNaUltimaTentativa(t *testing.T) {
	c, conv := comRetorno(t, "5511900000812")
	c.fecharJanela(t, conv)
	quebrado := func(context.Context, pgtype.UUID) (conversa.Modelo, bool, error) {
		return conversa.Modelo{}, false, errors.New("espelho de templates fora")
	}
	if err := c.dispararNa(t, conv, quebrado, tentativas); err == nil {
		t.Fatal("quero o erro para o River registrar a falha")
	}
	if n := c.avisos(t, conv, "agente_falhou", "Retorno combinado não saiu"); n != 1 {
		t.Errorf("avisos = %d, quero 1", n)
	}
	if _, motivo := c.retorno(t, conv); motivo != canceladoFalhou.texto {
		t.Errorf("motivo = %q", motivo)
	}
}

// Cenário 8: o turno do retorno que termina sem mandar nada (o modelo calou) avisa a Central.
func TestRetorno_TurnoSemEnvioAvisa(t *testing.T) {
	c, conv := comRetorno(t, "5511900000813", iateste.Texto(""), iateste.Texto(""))
	if err := c.disparar(t, conv, nil); err != nil {
		t.Fatal(err)
	}
	if n := c.avisos(t, conv, "agente_falhou", "Retorno combinado não saiu"); n != 1 {
		t.Errorf("avisos = %d, quero 1", n)
	}
}

// Cenário 8: o turno do retorno que falha na última tentativa abre o aviso de falha e passa a conversa.
func TestRetorno_TurnoFalhaNaUltimaTentativa(t *testing.T) {
	c, conv := comRetorno(t, "5511900000814", iateste.Falha(errors.New("modelo fora")))
	if err := c.dispararNa(t, conv, nil, tentativas); err == nil {
		t.Fatal("quero o erro da última tentativa")
	}
	if n := c.avisos(t, conv, "agente_falhou", motivoFalhou); n != 1 {
		t.Errorf("avisos de falha = %d, quero 1", n)
	}
	if at, _ := c.atendimento(t, conv); at != "aguardando_humano" {
		t.Errorf("atendimento = %s, quero com a equipe", at)
	}
}

func (c *cenario) bloquear(t *testing.T, conv pgtype.UUID) {
	t.Helper()
	c.exec(t, `UPDATE contatos SET bloqueado_em = now(), bloqueio_motivo = 'pediu_para_parar'
		WHERE tenant_id = $1 AND id = (SELECT contato_id FROM conversas WHERE tenant_id = $1 AND id = $2)`, c.tenant, conv)
}

// Cenário 10: contato bloqueado na hora do disparo cancela com o motivo do opt-out, sem mandar nada.
func TestRetorno_BloqueadoNoDisparo(t *testing.T) {
	c, conv := comRetorno(t, "5511900000815")
	c.bloquear(t, conv)
	if err := c.disparar(t, conv, nil); err != nil {
		t.Fatal(err)
	}
	if n := len(c.meta.enviados()); n != 1 {
		t.Errorf("enviados = %d, quero só a resposta do turno", n)
	}
	if disparado, motivo := c.retorno(t, conv); disparado || motivo != canceladoOptOut.texto {
		t.Errorf("disparado = %v, motivo = %q", disparado, motivo)
	}
}

// Cenário 10: o turno normal de um contato bloqueado cancela o retorno com o motivo do opt-out.
func TestRetorno_BloqueadoNoTurnoNormal(t *testing.T) {
	c, conv := comRetorno(t, "5511900000816")
	c.bloquear(t, conv)
	c.receber(t, "5511900000816", "oi de novo")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if _, motivo := c.retorno(t, conv); motivo != canceladoOptOut.texto {
		t.Errorf("motivo = %q", motivo)
	}
}

// Cenário 6: fora das 8 h às 20 h o job dorme até a abertura, sem gastar tentativa nem marcar o disparo.
func TestRetorno_ForaDoHorarioEspera(t *testing.T) {
	c, conv := comRetorno(t, "5511900000817")
	c.turno.agora = func() time.Time { return meioDia().Add(10 * time.Hour) } // 22 h
	err := c.disparar(t, conv, nil)
	var soneca *rivertype.JobSnoozeError
	if !errors.As(err, &soneca) || soneca.Duration != 10*time.Hour {
		t.Fatalf("erro = %v, quero dormir 10 h até as 8 h", err)
	}
	if disparado, motivo := c.retorno(t, conv); disparado || motivo != "" {
		t.Errorf("disparado = %v, motivo = %q", disparado, motivo)
	}
}
