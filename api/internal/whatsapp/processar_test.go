package whatsapp

import (
	"errors"
	"sync"
	"testing"

	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
)

// Cenários da spec 001 cobertos aqui (fatia B): 3, 6, 7, 8, 9, 10, 11, 12 e 14.

func TestProcessar_MensagemNormal(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, corpoMeta(t, valorMensagem(c.numero, msg{waID: "5511999990001", nome: "Ana", wamid: "wamid.1", ts: 1000, texto: "Olá"})))
	quero := estado{contatos: 1, conversas: 1, mensagens: 1, naoLidas: 1, previa: "Olá", ultima: 1000}
	if obtido := c.estadoDe(t, "5511999990001"); obtido != quero {
		t.Errorf("estado = %+v, quero %+v", obtido, quero)
	}
}

func TestProcessar_RepetidaNaoDuplica(t *testing.T) {
	c := novoCenario(t)
	corpo := corpoMeta(t, valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "Olá"}))
	c.processarCorpo(t, corpo)
	c.processarCorpo(t, corpo)
	quero := estado{contatos: 1, conversas: 1, mensagens: 1, naoLidas: 1, previa: "Olá", ultima: 1000}
	if obtido := c.estadoDe(t, "5511999990001"); obtido != quero {
		t.Errorf("estado após reentrega = %+v, quero %+v", obtido, quero)
	}
}

func TestProcessar_CorridaNaoDuplica(t *testing.T) {
	c := novoCenario(t)
	corpo := corpoMeta(t, valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "Olá"}))
	ids := []string{c.gravarWebhook(t, corpo), c.gravarWebhook(t, corpo)}
	var wg sync.WaitGroup
	erros := make([]error, len(ids))
	for i, id := range ids {
		wg.Go(func() { erros[i] = processar(t.Context(), c.pool, c.fila, id) })
	}
	wg.Wait()
	if err := errors.Join(erros...); err != nil {
		t.Fatal(err)
	}
	quero := estado{contatos: 1, conversas: 1, mensagens: 1, naoLidas: 1, previa: "Olá", ultima: 1000}
	if obtido := c.estadoDe(t, "5511999990001"); obtido != quero {
		t.Errorf("estado após corrida = %+v, quero %+v", obtido, quero)
	}
}

func TestProcessar_IsolamentoEntreEscritorios(t *testing.T) {
	a, b := novoCenario(t), novoCenario(t)
	a.processarCorpo(t, corpoMeta(t, valorMensagem(a.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "para A"})))
	b.processarCorpo(t, corpoMeta(t, valorMensagem(b.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "para B"})))
	queroA := estado{contatos: 1, conversas: 1, mensagens: 1, naoLidas: 1, previa: "para A", ultima: 1000}
	queroB := queroA
	queroB.previa = "para B"
	if obtido := a.estadoDe(t, "5511999990001"); obtido != queroA {
		t.Errorf("estado de A = %+v, quero %+v", obtido, queroA)
	}
	if obtido := b.estadoDe(t, "5511999990001"); obtido != queroB {
		t.Errorf("estado de B = %+v, quero %+v", obtido, queroB)
	}
}

func TestProcessar_LoteComVariosContatos(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, corpoMeta(t,
		valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "um"}),
		valorStatus(c.numero, st{wamid: "wamid.desconhecido", status: "delivered", ts: 1001}),
		valorMensagem(c.numero, msg{waID: "5511999990002", wamid: "wamid.2", ts: 1002, texto: "dois"}),
	))
	for waID, quero := range map[string]estado{
		"5511999990001": {contatos: 1, conversas: 1, mensagens: 1, naoLidas: 1, previa: "um", ultima: 1000},
		"5511999990002": {contatos: 1, conversas: 1, mensagens: 1, naoLidas: 1, previa: "dois", ultima: 1002},
	} {
		if obtido := c.estadoDe(t, waID); obtido != quero {
			t.Errorf("estado de %s = %+v, quero %+v", waID, obtido, quero)
		}
	}
}

func TestProcessar_ForaDeOrdemVaiPeloTimestamp(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, corpoMeta(t, valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.2", ts: 2000, texto: "segunda"})))
	c.processarCorpo(t, corpoMeta(t, valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "primeira"})))
	quero := estado{contatos: 1, conversas: 1, mensagens: 2, naoLidas: 2, previa: "segunda", ultima: 2000}
	if obtido := c.estadoDe(t, "5511999990001"); obtido != quero {
		t.Errorf("estado = %+v, quero %+v", obtido, quero)
	}
}

func TestProcessar_TipoDesconhecidoNaoTrava(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, corpoMeta(t,
		valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, tipo: "unsupported"}),
		valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.2", ts: 1001, tipo: "tipo_novo_da_meta"}),
		valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.3", ts: 1002, texto: "depois"}),
	))
	for _, wamid := range []string{"wamid.1", "wamid.2"} {
		if tipo, _ := c.mensagem(t, wamid); tipo != "nao_suportada" {
			t.Errorf("tipo de %s = %q, quero %q", wamid, tipo, "nao_suportada")
		}
	}
	if tipo, _ := c.mensagem(t, "wamid.3"); tipo != "text" {
		t.Errorf("tipo de wamid.3 = %q, quero %q", tipo, "text")
	}
}

func TestProcessar_CorpoIlegivelCancelaOJob(t *testing.T) {
	c := novoCenario(t)
	err := processar(t.Context(), c.pool, c.fila, c.gravarWebhook(t, "{não é json"))
	var cancelado *rivertype.JobCancelError
	if !errors.As(err, &cancelado) {
		t.Errorf("processar corpo ilegível = %v, quero JobCancelError (DLQ sem retentar)", err)
	}
}

func TestProcessar_NumeroDeOutroEscritorioVaiParaQuarentena(t *testing.T) {
	c := novoCenario(t)
	id := c.processarCorpo(t, corpoMeta(t, valorMensagem("numero-de-outro", msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "x"})))
	if e := c.estadoDe(t, "5511999990001"); e.mensagens != 0 {
		t.Fatalf("mensagem de outro número entrou na caixa de entrada: %+v", e)
	}
	var motivo *string
	if err := c.pool.QueryRow(t.Context(), "SELECT quarentena FROM webhooks_whatsapp WHERE id = $1", id).Scan(&motivo); err != nil {
		t.Fatal(err)
	}
	if motivo == nil {
		t.Fatal("o webhook devia estar em quarentena")
	}
}

// outroNumero cadastra mais um número no escritório do cenário, com o próprio token de webhook.
func (c cenario) outroNumero(t *testing.T) cenario {
	t.Helper()
	outro := c
	outro.numero, outro.token = aleatorio(t), aleatorio(t)
	_, err := c.pool.Exec(t.Context(), `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		SELECT tenant_id, 'waba', $2, $3, $3 FROM canais_whatsapp WHERE phone_number_id = $1`,
		c.numero, outro.numero, meta.HashToken(outro.token))
	if err != nil {
		t.Fatalf("criar outro número: %v", err)
	}
	return outro
}

// conversaNoNumero conta as mensagens do cliente na conversa daquele número.
func (c cenario) conversaNoNumero(t *testing.T, waID string) (mensagens int) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `SELECT count(m.id) FROM canais_whatsapp ca
		JOIN conversas cv ON cv.tenant_id = ca.tenant_id AND cv.canal_whatsapp_id = ca.id
		JOIN contatos ct ON ct.id = cv.contato_id AND ct.id_externo = $2
		JOIN mensagens m ON m.conversa_id = cv.id
		WHERE ca.phone_number_id = $1`, c.numero, waID).Scan(&mensagens)
	if err != nil {
		t.Fatal(err)
	}
	return mensagens
}

// Spec 012, item 13: o mesmo cliente escrevendo para dois números do escritório são duas conversas.
func TestProcessar_DoisNumerosSaoDuasConversas(t *testing.T) {
	um := novoCenario(t)
	dois := um.outroNumero(t)
	corpoUm := corpoMeta(t, valorMensagem(um.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "no um"}))
	um.processarCorpo(t, corpoUm)
	dois.processarCorpo(t, corpoMeta(t, valorMensagem(dois.numero, msg{waID: "5511999990001", wamid: "wamid.2", ts: 1001, texto: "no dois"})))
	um.processarCorpo(t, corpoUm) // reentrega
	if e := um.estadoDe(t, "5511999990001"); e.contatos != 1 || e.conversas != 2 || e.mensagens != 2 {
		t.Errorf("estado = %+v, quero 1 contato, 2 conversas e 2 mensagens", e)
	}
	if n1, n2 := um.conversaNoNumero(t, "5511999990001"), dois.conversaNoNumero(t, "5511999990001"); n1 != 1 || n2 != 1 {
		t.Errorf("mensagens por número = %d e %d, quero 1 e 1", n1, n2)
	}
}

// Spec 011, item 4a: o lead do formulário (com o 9) que escreve é o mesmo contato, agora com o número que a Meta informou.
func TestProcessar_LeadDoFormularioEOMesmoContato(t *testing.T) {
	c := novoCenario(t)
	_, err := c.pool.Exec(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		SELECT tenant_id, 'whatsapp', '5571987654321', 'Ana' FROM canais_whatsapp WHERE phone_number_id = $1`, c.numero)
	if err != nil {
		t.Fatal(err)
	}
	c.processarCorpo(t, corpoMeta(t, valorMensagem(c.numero, msg{waID: "557187654321", wamid: "wamid.1", ts: 1000, texto: "Olá"})))
	quero := estado{contatos: 1, conversas: 1, mensagens: 1, naoLidas: 1, previa: "Olá", ultima: 1000}
	if obtido := c.estadoDe(t, "557187654321"); obtido != quero {
		t.Errorf("estado = %+v, quero %+v", obtido, quero)
	}
	if obtido := c.estadoDe(t, "5571987654321"); obtido.contatos != 0 {
		t.Errorf("sobrou o contato com o 9: %+v", obtido)
	}
}
