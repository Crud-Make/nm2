package whatsapp

import (
	"errors"
	"sync"
	"testing"

	"github.com/riverqueue/river/rivertype"
)

// Cenários da spec 001 cobertos aqui (fatia B): 3, 6, 7, 8, 9, 10, 11, 12 e 14.

func TestProcessar_MensagemNormal(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, notificacao(t, valorMensagem(c.numero, msg{waID: "5511999990001", nome: "Ana", wamid: "wamid.1", ts: 1000, texto: "Olá"})))
	e := c.estadoDe(t, "5511999990001")
	if e.contatos != 1 || e.conversas != 1 || e.mensagens != 1 || e.naoLidas != 1 || e.previa != "Olá" {
		t.Fatalf("esperava 1 contato, 1 conversa, 1 mensagem não lida com prévia Olá; veio %+v", e)
	}
}

func TestProcessar_RepetidaNaoDuplica(t *testing.T) {
	c := novoCenario(t)
	corpo := notificacao(t, valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "Olá"}))
	c.processarCorpo(t, corpo)
	c.processarCorpo(t, corpo)
	if e := c.estadoDe(t, "5511999990001"); e.mensagens != 1 || e.naoLidas != 1 {
		t.Fatalf("a reentrega duplicou: %+v", e)
	}
}

func TestProcessar_CorridaNaoDuplica(t *testing.T) {
	c := novoCenario(t)
	corpo := notificacao(t, valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "Olá"}))
	ids := []string{c.gravarWebhook(t, corpo), c.gravarWebhook(t, corpo)}
	var wg sync.WaitGroup
	erros := make([]error, len(ids))
	for i, id := range ids {
		wg.Go(func() { erros[i] = processar(t.Context(), c.pool, id) })
	}
	wg.Wait()
	if err := errors.Join(erros...); err != nil {
		t.Fatal(err)
	}
	if e := c.estadoDe(t, "5511999990001"); e.mensagens != 1 || e.naoLidas != 1 || e.contatos != 1 {
		t.Fatalf("duas entregas simultâneas duplicaram: %+v", e)
	}
}

func TestProcessar_IsolamentoEntreEscritorios(t *testing.T) {
	a, b := novoCenario(t), novoCenario(t)
	a.processarCorpo(t, notificacao(t, valorMensagem(a.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "para A"})))
	b.processarCorpo(t, notificacao(t, valorMensagem(b.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "para B"})))
	ea, eb := a.estadoDe(t, "5511999990001"), b.estadoDe(t, "5511999990001")
	if ea.mensagens != 1 || eb.mensagens != 1 || ea.previa != "para A" || eb.previa != "para B" {
		t.Fatalf("um escritório enxergou o outro: A=%+v B=%+v", ea, eb)
	}
}

func TestProcessar_LoteComVariosContatos(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, notificacao(t,
		valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "um"}),
		valorStatus(c.numero, st{wamid: "wamid.desconhecido", status: "delivered", ts: 1001}),
		valorMensagem(c.numero, msg{waID: "5511999990002", wamid: "wamid.2", ts: 1002, texto: "dois"}),
	))
	if e1, e2 := c.estadoDe(t, "5511999990001"), c.estadoDe(t, "5511999990002"); e1.mensagens != 1 || e2.mensagens != 1 {
		t.Fatalf("o lote não processou todos os itens: %+v %+v", e1, e2)
	}
}

func TestProcessar_ForaDeOrdemVaiPeloTimestamp(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, notificacao(t, valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.2", ts: 2000, texto: "segunda"})))
	c.processarCorpo(t, notificacao(t, valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "primeira"})))
	e := c.estadoDe(t, "5511999990001")
	if e.previa != "segunda" || e.ultima.Time.Unix() != 2000 {
		t.Fatalf("a prévia e a última mensagem deviam ser as de timestamp maior; veio %+v", e)
	}
}

func TestProcessar_TipoDesconhecidoNaoTrava(t *testing.T) {
	c := novoCenario(t)
	c.processarCorpo(t, notificacao(t,
		valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, tipo: "unsupported"}),
		valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.2", ts: 1001, tipo: "tipo_novo_da_meta"}),
		valorMensagem(c.numero, msg{waID: "5511999990001", wamid: "wamid.3", ts: 1002, texto: "depois"}),
	))
	for _, wamid := range []string{"wamid.1", "wamid.2"} {
		if tipo, _ := c.mensagem(t, wamid); tipo != "nao_suportada" {
			t.Fatalf("%s: esperava tipo nao_suportada, veio %q", wamid, tipo)
		}
	}
	if tipo, _ := c.mensagem(t, "wamid.3"); tipo != "text" {
		t.Fatalf("a mensagem seguinte não entrou normal: %q", tipo)
	}
}

func TestProcessar_CorpoIlegivelCancelaOJob(t *testing.T) {
	c := novoCenario(t)
	err := processar(t.Context(), c.pool, c.gravarWebhook(t, "{não é json"))
	var cancelado *rivertype.JobCancelError
	if !errors.As(err, &cancelado) {
		t.Fatalf("corpo ilegível devia cancelar o job (vai para a DLQ sem retentar); veio %v", err)
	}
}

func TestProcessar_NumeroDeOutroEscritorioVaiParaQuarentena(t *testing.T) {
	c := novoCenario(t)
	id := c.processarCorpo(t, notificacao(t, valorMensagem("numero-de-outro", msg{waID: "5511999990001", wamid: "wamid.1", ts: 1000, texto: "x"})))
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
