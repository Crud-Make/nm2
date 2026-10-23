package temporeal

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// Cenário 23 da spec 001: o aviso chega às telas do escritório e as de outro não recebem nada.
func TestAviso_MensagemNovaSoChegaAoTenantDela(t *testing.T) {
	c := novoCenario(t)
	a, b := c.novoTenant(t), c.novoTenant(t)
	avisosA, cancelarA := c.hub.Assinar(a)
	defer cancelarA()
	avisosB, cancelarB := c.hub.Assinar(b)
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
	avisos, cancelar := c.hub.Assinar(tenant)
	defer cancelar()

	c.recebida(t, tenant, contato, "wamid.1")
	receber(t, avisos)
	c.recebida(t, tenant, contato, "wamid.1")
	nadaChega(t, avisos)
}

func TestAviso_StatusSoAvisaQuandoMuda(t *testing.T) {
	c := novoCenario(t)
	tenant := c.novoTenant(t)
	avisos, cancelar := c.hub.Assinar(tenant)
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
		t.Fatalf("esperava o aviso de status da mesma conversa; veio %+v", a)
	}
	c.confirmar(t, avancar)
	nadaChega(t, avisos)
}

func TestAssinar_CancelarParaDeReceber(t *testing.T) {
	c := novoCenario(t)
	tenant := c.novoTenant(t)
	avisos, cancelar := c.hub.Assinar(tenant)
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

func TestHub_AssinanteLentoNaoTravaOsOutros(t *testing.T) {
	c := novoCenario(t)
	tenant := c.novoTenant(t)
	lento, cancelarLento := c.hub.Assinar(tenant)
	defer cancelarLento()
	rapido, cancelarRapido := c.hub.Assinar(tenant)
	defer cancelarRapido()

	for range tamanhoDoBuffer + 5 {
		c.avisarCru(t, Aviso{TenantID: tenant, ConversaID: c.novoTenant(t), Tipo: conversa.AvisoMensagemNova})
		receber(t, rapido)
	}
	if len(lento) != tamanhoDoBuffer {
		t.Fatalf("o lento devia ficar com o buffer cheio (%d) e o resto descartado; ficou com %d", tamanhoDoBuffer, len(lento))
	}
}

func TestHub_ReconectaQuandoAConexaoCai(t *testing.T) {
	c := novoCenario(t)
	var derrubadas int
	err := c.pool.QueryRow(t.Context(),
		`SELECT count(pg_terminate_backend(pid)) FROM pg_stat_activity WHERE application_name = $1`,
		nomeDaConexao).Scan(&derrubadas)
	if err != nil || derrubadas == 0 {
		t.Fatalf("derrubar a conexão do LISTEN: %d derrubadas, erro %v", derrubadas, err)
	}
	c.aquecer(t)
}
