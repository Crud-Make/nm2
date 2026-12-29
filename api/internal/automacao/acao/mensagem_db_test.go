package acao

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
)

// Item 9: cada guarda, na ordem, pula a mensagem com o próprio motivo e nada sai para a Meta.
func TestMandarMensagem_Guardas(t *testing.T) {
	casos := []struct {
		nome, motivo string
		preparar     func(t *testing.T, a ambiente)
	}{
		{"bloqueado", MotivoContatoBloqueado, func(t *testing.T, a ambiente) {
			a.sql(t, `UPDATE contatos SET bloqueado_em = now(), bloqueio_motivo = 'pediu_para_parar' WHERE id = $1`, a.contato)
		}},
		{"sem número", MotivoSemNumero, func(t *testing.T, a ambiente) {
			a.sql(t, `UPDATE contatos SET id_externo = '' WHERE id = $1`, a.contato)
		}},
		{"humano atendendo", MotivoHumanoAtendendo, func(t *testing.T, a ambiente) {
			a.sql(t, `WITH u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
				VALUES ($1, uuidv7()::text || '@x.com', 'Ana', 'atendente', 'x') RETURNING id)
				UPDATE conversas SET atendimento = 'humano', assumida_por = (SELECT id FROM u) WHERE id = $2`, a.tenant, a.conversa)
		}},
		{"reunião em 24 h", MotivoReuniaoProxima, func(t *testing.T, a ambiente) {
			a.sql(t, `INSERT INTO reunioes (tenant_id, conversa_id, evento_google_id, inicio, fim, marcada_por, chave_idempotencia)
				VALUES ($1, $2, 'ev', now() + interval '3 hours', now() + interval '4 hours', 'ia', uuidv7())`, a.tenant, a.conversa)
		}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAmbiente(t)
			c.preparar(t, a)
			esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "Oi"}), Pulada, c.motivo)
			if a.meta.quantos() != 0 {
				t.Errorf("a Meta recebeu %d mensagens, quero 0", a.meta.quantos())
			}
		})
	}
}

// Itens 7 e 11: na janela sai o texto com o nome; a segunda mensagem ao mesmo contato em 24 h é pulada.
func TestMandarMensagem_JanelaELimite(t *testing.T) {
	a := novoAmbiente(t)
	esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "Oi {{primeiro_nome}} ({{nome}})"}), Sucesso, "")
	if a.meta.quantos() != 1 || a.meta.envios[0].Texto != "Oi Maria (Maria Silva)" || a.meta.envios[0].Template != nil {
		t.Fatalf("envios = %+v", a.meta.envios)
	}
	a.conferirDaAutomacao(t)
	esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "De novo"}), Pulada, MotivoLimite24h)
	if a.meta.quantos() != 1 {
		t.Errorf("a Meta recebeu %d mensagens, quero 1", a.meta.quantos())
	}
}

// Item 7 e cenário de falha: fora da janela só template aprovado; sem template ou reprovado falha com motivo.
func TestMandarMensagem_ForaDaJanela(t *testing.T) {
	a := novoAmbiente(t)
	a.sql(t, `UPDATE conversas SET janela_aberta_ate = now() - interval '1 hour' WHERE id = $1`, a.conversa)
	esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "Oi"}), Falhou, MotivoSemTemplate)
	reprovado := a.novoModelo(t, "recusado")
	esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "Oi", TemplateID: reprovado}), Falhou, MotivoTemplateNaoAprovado)
	pedeOutro := a.novoModelo(t, "aprovado", "1")
	esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "Oi", TemplateID: pedeOutro}), Falhou, MotivoTemplateIncompativel)
	if a.meta.quantos() != 0 {
		t.Fatalf("a Meta recebeu %d mensagens, quero 0", a.meta.quantos())
	}
	aprovado := a.novoModelo(t, "aprovado", "primeiro_nome")
	esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "Oi", TemplateID: aprovado}), Sucesso, "")
	if a.meta.quantos() != 1 || a.meta.envios[0].Template == nil {
		t.Errorf("envios = %+v, quero o template", a.meta.envios)
	}
	a.conferirDaAutomacao(t)
}

// conferirDaAutomacao: a mensagem que saiu fica marcada como da automação, para a caixa mostrar quem mandou.
func (a ambiente) conferirDaAutomacao(t *testing.T) {
	t.Helper()
	var daAutomacao bool
	err := a.ex.pool.QueryRow(t.Context(), `SELECT da_automacao FROM mensagens
		WHERE tenant_id = $1 AND conversa_id = $2 AND direcao = 'saida'`, a.tenant, a.conversa).Scan(&daAutomacao)
	if err != nil || !daAutomacao {
		t.Errorf("da_automacao = %v, %v; quero true", daAutomacao, err)
	}
}

// Sucesso só com a Meta aceitando; recusa falha e devolve a vez ao contato; Meta fora é erro (o motor tenta de novo).
func TestMandarMensagem_FalhaDaMeta(t *testing.T) {
	a := novoAmbiente(t)
	a.meta.erro = &meta.ErroEnvio{Codigo: 131026, Status: 400}
	esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "Oi"}), Falhou, MotivoMetaRecusou)
	a.meta.erro = meta.ErrSemCredencial
	esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "Oi"}), Falhou, MotivoNumeroDesconectado)
	a.meta.erro = errMetaFora
	c := a.contexto(t)
	if _, err := a.ex.Executar(t.Context(), c, Config{Tipo: MandarMensagem, Texto: "Oi"}); err == nil {
		t.Fatal("Meta fora deu sucesso, quero erro para o retry")
	}
	a.meta.erro = nil
	r, err := a.ex.Executar(t.Context(), c, Config{Tipo: MandarMensagem, Texto: "Oi"})
	if err != nil {
		t.Fatal(err)
	}
	esperar(t, r, Sucesso, "")
}

// Item 17: a execução do escritório B não alcança a conversa do A.
func TestMandarMensagem_IsolamentoDeTenant(t *testing.T) {
	a, b := novoAmbiente(t), novoAmbiente(t)
	c := b.contexto(t)
	c.ConversaID = a.conversa
	for _, tipo := range []Config{{Tipo: MandarMensagem, Texto: "Oi"}, {Tipo: DeixarNota, Nota: "x"}, {Tipo: PorEtiqueta, Etiquetas: []string{"x"}}} {
		r, err := b.ex.Executar(t.Context(), c, tipo)
		if err != nil {
			t.Fatal(err)
		}
		esperar(t, r, Pulada, MotivoSemConversa)
	}
	if a.meta.quantos()+b.meta.quantos() != 0 {
		t.Error("mensagem saiu para conversa de outro escritório")
	}
}

// Item 15a: sem a confirmação da Meta a mensagem pode ter saído. A ação falha com o motivo, a conversa diz para
// conferir, e a vez das 24 h fica gasta: nem o motor nem outra regra manda de novo.
func TestMandarMensagem_SemConfirmacaoNaoRepete(t *testing.T) {
	casos := map[string]error{
		"prazo estourado":     &url.Error{Op: "Post", Err: context.DeadlineExceeded},
		"conexão caiu depois": &url.Error{Op: "Post", Err: &net.OpError{Op: "read", Err: errors.New("connection reset by peer")}},
		"5xx sem código":      &meta.ErroEnvio{Status: 502},
		"resposta sem id":     fmt.Errorf("enviar: %w", conversa.ErrSemConfirmacao),
	}
	for nome, erro := range casos {
		t.Run(nome, func(t *testing.T) {
			a := novoAmbiente(t)
			a.meta.erro = erro
			c := a.contexto(t)
			r, err := a.ex.Executar(t.Context(), c, Config{Tipo: MandarMensagem, Texto: "Oi"})
			if err != nil {
				t.Fatalf("erro = %v: o motor mandaria de novo", err)
			}
			esperar(t, r, Falhou, MotivoSemConfirmacao)
			var gravado string
			if err := a.ex.pool.QueryRow(t.Context(), `SELECT erro_motivo FROM mensagens WHERE tenant_id = $1 AND conversa_id = $2`,
				a.tenant, a.conversa).Scan(&gravado); err != nil || gravado != conversa.MotivoSemConfirmacao {
				t.Errorf("motivo na conversa = %q (%v)", gravado, err)
			}
			a.meta.erro = nil
			esperar(t, a.executar(t, Config{Tipo: MandarMensagem, Texto: "Oi"}), Pulada, MotivoLimite24h)
		})
	}
}

// Item 15: é certo que não saiu (não conectou, ou recusa passageira da Meta): o motor tenta de novo e a mensagem sai.
func TestMandarMensagem_CertoQueNaoSaiuTentaDeNovo(t *testing.T) {
	casos := map[string]error{
		"não conectou":      errMetaFora,
		"limite por minuto": &meta.ErroEnvio{Codigo: 130429, Status: 429},
		"serviço fora":      &meta.ErroEnvio{Codigo: 131016, Status: 503},
	}
	for nome, erro := range casos {
		t.Run(nome, func(t *testing.T) {
			a := novoAmbiente(t)
			a.meta.erro = erro
			c := a.contexto(t)
			if r, err := a.ex.Executar(t.Context(), c, Config{Tipo: MandarMensagem, Texto: "Oi"}); err == nil {
				t.Fatalf("resultado = %+v, quero erro para o motor tentar de novo", r)
			}
			a.meta.erro = nil
			r, err := a.ex.Executar(t.Context(), c, Config{Tipo: MandarMensagem, Texto: "Oi"})
			if err != nil {
				t.Fatal(err)
			}
			esperar(t, r, Sucesso, "")
		})
	}
}
