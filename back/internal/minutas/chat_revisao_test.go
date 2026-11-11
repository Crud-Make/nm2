package minutas

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 056-A2 e item 15: a minuta que sai de um chat sigiloso nasce sigilosa e outro advogado não a vê.
func TestMinutaDeOrigemSigilosaHerdaSigilo(t *testing.T) {
	e := novoAmbiente(t)
	chat := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea200", map[string]any{"sigilosa": true})
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea201", map[string]any{"origemId": chat.ID})
	if !m.Sigilosa {
		t.Fatalf("derivada de origem sigilosa nasceu aberta: %+v", m)
	}
	outro := e.uuid(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'outro', 'atendente', 'h') RETURNING id`, e.a.tenant)
	var id pgtype.UUID
	_ = id.Scan(m.ID)
	if _, err := e.m.Ver(t.Context(), Quem{TenantID: e.a.tenant, UsuarioID: outro}, id); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("outro advogado vê a derivada: %v", err)
	}
}

// O job tem prazo acima do da IA, e a falha grava mesmo com o contexto do job já vencido.
func TestRespondedorPrazoEFalhaComContextoVencido(t *testing.T) {
	if (&Respondedor{}).Timeout(nil) <= ia.PrazoChamada {
		t.Fatal("o prazo do job corta a chamada da IA")
	}
	if (&Gerador{}).Timeout(nil) <= 3*ia.PrazoChamada {
		t.Fatal("o prazo do job de geração corta as três etapas da IA")
	}
	e := novoAmbiente(t)
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea210", nil)
	resposta := e.conversa(t, m.ID, "sessao-a", http.StatusOK).Mensagens[1]
	var minuta, msg pgtype.UUID
	_, _ = minuta.Scan(m.ID), msg.Scan(resposta.ID)
	vencido, cancelar := context.WithCancel(t.Context())
	cancelar()
	if err := e.m.falharResposta(vencido, e.a.tenant, minuta, msg, motivoRespostaInterno, ia.Uso{}); err != nil {
		t.Fatalf("falhar com contexto vencido: %v", err)
	}
	if c := e.conversa(t, m.ID, "sessao-a", http.StatusOK); c.Respondendo || c.Mensagens[1].Estado != MensagemFalhou {
		t.Fatalf("resposta presa: %+v", c)
	}
}

// Resposta vazia da IA vira falhou, não respondida em branco.
func TestChatRespostaVaziaFalha(t *testing.T) {
	e := novoAmbiente(t, iateste.Texto("  \n"))
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea220", nil)
	e.responderChat(t, m.ID)
	c := e.conversa(t, m.ID, "sessao-a", http.StatusOK)
	if f := c.Mensagens[1]; f.Estado != MensagemFalhou || f.MotivoFalha != string(motivoRespostaVazia) {
		t.Fatalf("resposta vazia = %+v", f)
	}
	if n := e.contar(t, `SELECT count(*) FROM eventos WHERE nome = 'minuta.chat.v1' AND tenant_id = $1`, e.a.tenant); n != 0 {
		t.Errorf("resposta vazia publicou minuta.chat.v1: %d", n)
	}
}

// O par em que a guarda acha dado pessoal sai do histórico; os outros seguem.
func TestHistoricoPulaParBarrado(t *testing.T) {
	pares := []par{{"CPF 123.456.789-00 da parte?", "Ok."}, {"E o prazo?", "15 dias."}}
	hist := historicoTarjado(novoAnonimizador(nomeCliente), pares)
	if len(hist) != 2 || hist[0].Texto != "E o prazo?" || hist[1].Texto != "15 dias." {
		t.Fatalf("histórico = %+v", hist)
	}
}

// O contexto grande demais no chat dá o motivo do chat (gerar a minuta), não o de escolher menos documentos.
func TestChatContextoGrandeDemais(t *testing.T) {
	e := novoAmbiente(t)
	doc := e.documento(t, e.a, "pronto", strings.Repeat("Cláusula do contrato. ", maxCharsContexto/20))
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea230", map[string]any{"documentoIds": []string{doc.String()}})
	e.responderChat(t, m.ID)
	if f := e.conversa(t, m.ID, "sessao-a", http.StatusOK).Mensagens[1]; f.Estado != MensagemFalhou || f.MotivoFalha != string(motivoConversaGrande) {
		t.Fatalf("contexto grande = %+v", f)
	}
	c := contextoGeracao{caso: strings.Repeat("a", maxCharsContexto), anon: novoAnonimizador(nomeCliente)}
	if _, err := pedidoChat(c, TamanhoCurto, nil, pgtype.UUID{}); !errors.Is(err, motivoConversaGrande) {
		t.Errorf("conversa longa demais = %v", err)
	}
}
