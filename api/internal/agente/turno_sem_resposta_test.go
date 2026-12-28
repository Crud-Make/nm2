package agente

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// saida grava uma mensagem do escritório na conversa, agora.
func (c *cenario) saida(t *testing.T, conv pgtype.UUID, autor string, daAutomacao bool) {
	t.Helper()
	c.exec(t, `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em, autor, da_automacao)
		SELECT tenant_id, id, canal, uuidv7()::text, 'saida', 'text', '{"text":{"body":"do escritório"}}', 'enviada', clock_timestamp(), $3, $4
		FROM conversas WHERE tenant_id = $1 AND id = $2`, c.tenant, conv, autor, daAutomacao)
}

func (c *cenario) conferir(t *testing.T, conv pgtype.UUID, enviados []string, resultado string) {
	t.Helper()
	if got := c.meta.enviados(); !slices.Equal(got, enviados) {
		t.Errorf("enviados = %q, quero %q", got, enviados)
	}
	if r := c.turnos(t, conv); len(r) == 0 || r[len(r)-1].resultado != resultado {
		t.Errorf("registro = %+v, quero o último %s", r, resultado)
	}
}

// Cenário 5: a mensagem automática depois da pergunta não é resposta; a de uma pessoa da equipe é.
func TestTurno_SoAEquipeOuAIARespondem(t *testing.T) {
	t.Run("automática", func(t *testing.T) {
		c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
		conv := c.receber(t, "5511900000101", "vocês cuidam de inventário?")
		c.saida(t, conv, "ia", true)
		if err := c.rodar(t, conv, 1); err != nil {
			t.Fatal(err)
		}
		c.conferir(t, conv, []string{"Olá!"}, resultadoRespondeu)
		if ps := c.modelo.Pedidos(); len(ps) == 0 || ps[0].Mensagens[len(ps[0].Mensagens)-1].Papel != ia.PapelUsuario {
			t.Errorf("o pedido ao modelo não termina no cliente: %+v", ps)
		}
	})
	t.Run("equipe", func(t *testing.T) {
		c := novoCenario(t)
		conv := c.receber(t, "5511900000102", "oi")
		c.saida(t, conv, "humano", false)
		if err := c.rodar(t, conv, 1); err != nil {
			t.Fatal(err)
		}
		c.conferir(t, conv, nil, resultadoFiltrado)
	})
}

// modeloNaVez roda o efeito antes da chamada de número vez.
type modeloNaVez struct {
	ia.Modelo
	vez    int
	efeito func()
}

func (m *modeloNaVez) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	if m.vez--; m.vez == 0 {
		m.efeito()
	}
	return m.Modelo.Conversar(ctx, p)
}

// O cliente escreve entre a primeira e a segunda mensagem do turno: a dele tem o turno dela, e ninguém recebe repetido.
func TestTurno_MensagemNoMeioDosEnviosTemResposta(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "um")), iateste.Chamadas(enviarTexto("2", "dois")), iateste.Texto(""),
		iateste.Chamadas(enviarTexto("3", "três")), iateste.Texto(""))
	const cliente = "5511900000103"
	conv := c.receber(t, cliente, "oi")
	c.turno.Modelo = &modeloNaVez{Modelo: c.modelo, vez: 2, efeito: func() { c.receber(t, cliente, "e o prazo?") }}
	for range 3 { // o 3º job não acha nada a responder
		if err := c.rodar(t, conv, 1); err != nil {
			t.Fatal(err)
		}
	}
	c.conferir(t, conv, []string{"um", "dois", "três"}, resultadoRespondeu)
}

// Cenário 11: o canal recusou tudo; a conversa vai para a fila com o motivo, sem aviso pelo canal que recusou.
func TestTurno_TodosOsEnviosRecusadosPassa(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
	c.meta.erros = []error{errors.New("canal fora do ar")}
	conv := c.receber(t, "5511900000104", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	c.conferir(t, conv, nil, resultadoPassou)
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != fimCanalRecusou.texto {
		t.Errorf("atendimento = %s (%s), quero na fila com o motivo do canal", at, motivo)
	}
}

func TestTurno_UmEnvioSaiuSegueComAIA(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "um")), iateste.Chamadas(enviarTexto("2", "dois")), iateste.Texto(""))
	c.meta.erros = []error{nil, errors.New("canal fora do ar")}
	conv := c.receber(t, "5511900000105", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	c.conferir(t, conv, []string{"um"}, resultadoRespondeu)
	if at, _ := c.atendimento(t, conv); at != "ia" {
		t.Errorf("atendimento = %s, quero ia", at)
	}
}

// O aviso da passagem saiu e o processo caiu antes de passar: a tentativa seguinte termina, sem avisar de novo.
func TestTurno_PassagemInterrompidaTermina(t *testing.T) {
	c := novoCenario(t, iateste.Falha(ia.ErrIndisponivel))
	conv := c.receber(t, "5511900000106", "oi")
	if err := c.rodar(t, conv, 1); err == nil {
		t.Fatal("a 1ª tentativa devia pedir repetição")
	}
	var turno pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `SELECT id FROM turnos_agente WHERE conversa_id = $1`, conv).Scan(&turno); err != nil {
		t.Fatal(err)
	}
	if _, err := c.turno.Conversas.EnviarDoAgente(t.Context(), conversa.PedidoDoAgente{
		Tenant: c.tenant, Conversa: conv, Chave: chaveDoTurno(turno, "aviso"), Texto: "Vou te passar para a equipe.",
	}); err != nil {
		t.Fatal(err)
	}
	if err := c.rodar(t, conv, 2); err != nil {
		t.Fatal(err)
	}
	c.conferir(t, conv, []string{"Vou te passar para a equipe."}, resultadoPassou)
	if at, _ := c.atendimento(t, conv); at != "aguardando_humano" {
		t.Errorf("atendimento = %s, quero na fila", at)
	}
}

// Spec 068: pelo QR code o agente responde com a instância conectada e cala com a equipe no celular nas últimas 24 h.
func TestTurno_QRCode(t *testing.T) {
	casos := map[string]struct {
		estado, usado, resultado string
		enviados                 []string
	}{
		"conectada":                {"conectado", "", resultadoRespondeu, []string{"Olá!"}},
		"desconectada":             {"desconectado", "", resultadoFiltrado, nil},
		"equipe no celular há 1 h": {"conectado", "1 hour", resultadoFiltrado, nil},
		"celular há 25 h":          {"conectado", "25 hours", resultadoRespondeu, []string{"Olá!"}},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
			conv := c.receber(t, "5511900000107", "oi")
			c.exec(t, `INSERT INTO evolution_instancias (tenant_id, nome_instancia, segredo_webhook, estado) VALUES ($1, 'nm2-' || $2, $2, $3)`,
				c.tenant, aleatorio(t), caso.estado)
			c.exec(t, `UPDATE conversas SET canal = 'evolution', canal_whatsapp_id = NULL WHERE id = $1`, conv)
			c.exec(t, `UPDATE mensagens SET canal = 'evolution', conteudo = '{"text":"oi"}' WHERE conversa_id = $1`, conv)
			if caso.usado != "" {
				c.exec(t, `INSERT INTO evolution_uso_celular (tenant_id, telefone, usado_em) VALUES ($1, '551100000107', now() - $2::interval)`, c.tenant, caso.usado)
			}
			if err := c.rodar(t, conv, 1); err != nil {
				t.Fatal(err)
			}
			c.conferir(t, conv, caso.enviados, caso.resultado)
		})
	}
}
