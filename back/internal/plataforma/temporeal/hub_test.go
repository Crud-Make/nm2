package temporeal

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// Cenário 23 da spec 001: o aviso chega às telas do escritório e as de outro não recebem nada.
func TestAviso_MensagemNovaSoChegaAoTenantDela(t *testing.T) {
	c := novoCenario(t)
	a, b := c.novoTenant(t), c.novoTenant(t)
	avisosA, cancelarA := c.hub.Assinar(a, pgtype.UUID{})
	defer cancelarA()
	avisosB, cancelarB := c.hub.Assinar(b, pgtype.UUID{})
	defer cancelarB()

	c.recebida(t, a, c.novoContato(t, a), "wamid.1")

	aviso := receber(t, avisosA)
	if aviso.TenantID != a || !aviso.ConversaID.Valid || aviso.Tipo != conversa.AvisoMensagemNova {
		t.Fatalf("aviso errado: %+v", aviso)
	}
	nadaChega(t, avisosB)
}

func TestAviso_ReentregaNaoAvisaDeNovo(t *testing.T) {
	c := novoCenario(t)
	tenant := c.novoTenant(t)
	contato := c.novoContato(t, tenant)
	avisos, cancelar := c.hub.Assinar(tenant, pgtype.UUID{})
	defer cancelar()

	c.recebida(t, tenant, contato, "wamid.1")
	receber(t, avisos)
	c.recebida(t, tenant, contato, "wamid.1")
	nadaChega(t, avisos)
}

func TestAviso_StatusSoAvisaQuandoMuda(t *testing.T) {
	c := novoCenario(t)
	tenant := c.novoTenant(t)
	avisos, cancelar := c.hub.Assinar(tenant, pgtype.UUID{})
	defer cancelar()
	c.confirmar(t, func(tx pgx.Tx) error {
		return conversa.RegistrarSaida(t.Context(), tx, conversa.Mensagem{
			TenantID: tenant, ContatoID: c.novoContato(t, tenant), Canal: "whatsapp", IDExterno: "wamid.s",
			Tipo: "text", Previa: "Oi", Conteudo: []byte(`{}`), EnviadaEm: time.Now(),
		})
	})
	nova := receber(t, avisos)

	avancar := func(tx pgx.Tx) error {
		_, err := conversa.AvancarStatus(t.Context(), tx, conversa.Avanco{
			TenantID: tenant, Canal: "whatsapp", IDExterno: "wamid.s", Status: conversa.Entregue,
		})
		return err
	}
	c.confirmar(t, avancar)
	if a := receber(t, avisos); a.Tipo != conversa.AvisoMensagemAtualizada || a.ConversaID != nova.ConversaID {
		t.Fatalf("aviso = %+v, quero o de status da mesma conversa", a)
	}
	c.confirmar(t, avancar)
	nadaChega(t, avisos)
}

func TestAssinar_CancelarParaDeReceber(t *testing.T) {
	c := novoCenario(t)
	tenant := c.novoTenant(t)
	avisos, cancelar := c.hub.Assinar(tenant, pgtype.UUID{})
	cancelar()
	cancelar()

	c.avisarCru(t, Aviso{TenantID: tenant, ConversaID: tenant, Tipo: conversa.AvisoMensagemNova})
	select {
	case a, aberto := <-avisos:
		if aberto {
			t.Fatalf("assinatura cancelada recebeu %+v", a)
		}
	case <-time.After(prazo):
		t.Fatal("cancelar devia fechar o canal")
	}
}

func TestHub_AssinanteLentoPerdeAConexaoSemTravarOsOutros(t *testing.T) {
	c := novoCenario(t)
	tenant := c.novoTenant(t)
	lento, cancelarLento := c.hub.Assinar(tenant, pgtype.UUID{})
	defer cancelarLento()
	rapido, cancelarRapido := c.hub.Assinar(tenant, pgtype.UUID{})
	defer cancelarRapido()

	for range tamanhoDoBuffer + 1 {
		c.avisarCru(t, Aviso{TenantID: tenant, ConversaID: c.novoTenant(t), Tipo: conversa.AvisoMensagemNova})
		receber(t, rapido)
	}
	if recebidos := esvaziarAteFechar(t, lento); recebidos != tamanhoDoBuffer {
		t.Fatalf("o lento devia receber o buffer cheio (%d) e ter o canal fechado; recebeu %d", tamanhoDoBuffer, recebidos)
	}
	c.avisarCru(t, Aviso{TenantID: tenant, ConversaID: tenant, Tipo: conversa.AvisoMensagemNova})
	receber(t, rapido)
}

// esvaziarAteFechar conta o que ficou no canal e falha se o hub não o fechar no prazo.
func esvaziarAteFechar(t *testing.T, avisos <-chan Aviso) int {
	t.Helper()
	var recebidos int
	for {
		select {
		case _, aberto := <-avisos:
			if !aberto {
				return recebidos
			}
			recebidos++
		case <-time.After(prazo):
			t.Fatalf("o hub devia fechar o canal do assinante lento; ficou aberto com %d recebidos", recebidos)
		}
	}
}

// Cenário 20: o aviso da queda se perdeu, então a assinatura de antes fecha e a tela relê ao reconectar.
func TestHub_ReconectaQuandoAConexaoCai(t *testing.T) {
	c := novoCenario(t)
	antes, cancelarAntes := c.hub.Assinar(c.novoTenant(t), pgtype.UUID{})
	defer cancelarAntes()
	var derrubadas int
	err := c.pool.QueryRow(t.Context(),
		`SELECT count(pg_terminate_backend(pid)) FROM pg_stat_activity WHERE application_name = $1`,
		nomeDaConexao).Scan(&derrubadas)
	if err != nil || derrubadas == 0 {
		t.Fatalf("derrubar a conexão do LISTEN: %d derrubadas, erro %v", derrubadas, err)
	}
	if recebidos := esvaziarAteFechar(t, antes); recebidos != 0 {
		t.Fatalf("a assinatura de antes da queda recebeu %d avisos", recebidos)
	}
	c.aquecer(t)
}
