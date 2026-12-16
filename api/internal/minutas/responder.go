package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// maxTokensChat é o teto de saída de cada resposta do chat (rules/go.md: IA com teto de tokens).
const maxTokensChat = 4000

// motivoRespostaInterno: o erro de banco sobrou depois das tentativas; o advogado manda de novo.
const motivoRespostaInterno motivoFalha = "Erro interno ao responder; mande a mensagem de novo."

// motivoRespostaVazia: a IA devolveu só espaço; respondida vazia pareceria resposta.
const motivoRespostaVazia motivoFalha = "A IA não respondeu; mande a mensagem de novo."

// motivoConversaGrande: o contexto mais a conversa passaram do teto do modelo; a saída é gerar a minuta.
const motivoConversaGrande motivoFalha = "A conversa ficou grande demais; gere a minuta com esta conversa."

// prazoGravarFalha: a falha grava num contexto próprio, para a resposta não ficar presa em respondendo quando o do job
// já venceu.
const prazoGravarFalha = 5 * time.Second

// motivoConversaDescartada: o advogado descartou a conversa antes de a resposta começar; a IA não é chamada.
const motivoConversaDescartada motivoFalha = "A conversa foi descartada."

// instrucoesChat é a regra do chat: as mesmas regras de citação da redação (spec 019, item 6), sem documento.
const instrucoesChat = `Você conversa com um advogado brasileiro sobre o caso do cliente dele, usando só o contexto abaixo.
Regras:
- Use só os fatos do contexto. Não invente fato, data, valor ou parte.
- Cite lei, súmula ou julgado SOMENTE se o texto exato vier do contexto (pedido, modelo ou documentos). Qualquer outra
  fundamentação vira a marcação [CONFERIR: tema] para o advogado pesquisar.
` + regraMarcadores + `
- Responda em texto, em Markdown simples; não redija a peça inteira (para isso o advogado gera a minuta).`

// instrucaoTamanhoChat é a regra de extensão da resposta (item 8; o chat começa Curto).
func instrucaoTamanhoChat(tamanho string) string {
	if tamanho == TamanhoLongo {
		return "- Extensão: desenvolvida, fundamentando com os fatos do caso."
	}
	return "- Extensão: curta e direta."
}

// Responder escreve a resposta da mensagem com o contexto da geração (a mesma tarja e a mesma restauração) e o
// histórico respondido; mensagem fora de respondendo (job repetido) não faz nada. Erro devolvido é do banco.
func (m *Modulo) Responder(ctx context.Context, tenant, minutaID, mensagemID pgtype.UUID) error {
	q := db.New(m.pool)
	r, err := q.AcharMensagem(ctx, db.AcharMensagemParams{TenantID: tenant, ID: mensagemID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && r.Estado != MensagemRespondendo) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("achar mensagem: %w", err)
	}
	mi, err := q.AcharMinuta(ctx, db.AcharMinutaParams{TenantID: tenant, ID: minutaID})
	if err != nil {
		return fmt.Errorf("achar minuta: %w", err)
	}
	if mi.Estado == EstadoDescartada {
		return m.falharResposta(ctx, tenant, minutaID, mensagemID, motivoConversaDescartada, ia.Uso{})
	}
	c, p, err := m.prepararChat(ctx, mi, r)
	var doc *No // chat do documento (item 22): a minuta ou análise pronta
	if err == nil && mi.Modo != ModoChat {
		doc, err = m.juntarDocumento(ctx, mi, c, &p)
	}
	if motivo, ok := errors.AsType[motivoFalha](err); ok {
		if motivo == motivoContextoGrande {
			motivo = motivoConversaGrande
		}
		return m.falharResposta(ctx, tenant, minutaID, mensagemID, motivo, ia.Uso{})
	}
	if err != nil {
		return err
	}
	resp, err := m.modelo.Conversar(ctx, p) // fora de transação; o ia.Anthropic põe o prazo de 120 s
	m.gastarIA(ctx, mi.TenantID, resp.Uso)
	return m.fecharResposta(ctx, mi, mensagemID, c, doc, resp, err)
}

// fecharResposta trata o que a IA devolveu: erro conhecido ou texto vazio vira falhou; o resto vira respondida, com as
// alterações propostas quando há documento.
func (m *Modulo) fecharResposta(ctx context.Context, mi db.Minuta, mensagemID pgtype.UUID, c contextoGeracao, doc *No, resp ia.Resposta, err error) error {
	if motivo, ok := motivoIA(err); ok {
		return m.falharResposta(ctx, mi.TenantID, mi.ID, mensagemID, motivo, resp.Uso)
	}
	if err != nil {
		return fmt.Errorf("chamar modelo no chat: %w", err)
	}
	if strings.TrimSpace(resp.Texto) == "" {
		return m.falharResposta(ctx, mi.TenantID, mi.ID, mensagemID, motivoRespostaVazia, resp.Uso)
	}
	if doc == nil {
		return m.gravarResposta(ctx, mi, mensagemID, c.anon.devolver(resp.Texto), resp.Uso, nil)
	}
	texto, alteracoes := lerRespostaDocumento(c.anon, doc, resp.Texto)
	return m.gravarResposta(ctx, mi, mensagemID, texto, resp.Uso, alteracoes)
}

// prepararChat lê a conversa e monta o contexto e a chamada; a falha da tarja ou do contexto vem como motivoFalha.
func (m *Modulo) prepararChat(ctx context.Context, mi db.Minuta, r db.MensagensConversaMinutum) (contextoGeracao, ia.Pedido, error) {
	msgs, err := db.New(m.pool).ListarMensagensConversa(ctx, db.ListarMensagensConversaParams{TenantID: mi.TenantID, ConversaID: r.ConversaID})
	if err != nil {
		return contextoGeracao{}, ia.Pedido{}, fmt.Errorf("listar mensagens: %w", err)
	}
	c, err := m.montarContexto(ctx, mi)
	if err != nil {
		return contextoGeracao{}, ia.Pedido{}, err
	}
	p, err := pedidoChat(c, mi.Tamanho, msgs, r.ID)
	return c, p, err
}

// pedidoChat monta a chamada: o contexto tarjado no sistema, os pares respondidos e a mensagem nova, também tarjados.
// O chat é sempre Rápido (item 7).
func pedidoChat(c contextoGeracao, tamanho string, msgs []db.MensagensConversaMinutum, respostaID pgtype.UUID) (ia.Pedido, error) {
	var sistema strings.Builder
	sistema.WriteString(instrucoesChat + "\n" + instrucaoTamanhoChat(tamanho) + "\n")
	sistema.WriteString(c.caso)
	secao(&sistema, "Modelo de peça do escritório", c.estrutura)
	secao(&sistema, regraLegislacao, c.legislacao)
	sistema.WriteString(orientacoes(c.insumos))
	hist := historicoTarjado(c.anon, paresRespondidos(msgs))
	nova, err := c.anon.tarjarGuardado(perguntaDe(msgs, respostaID), "a mensagem do advogado")
	if err != nil {
		return ia.Pedido{}, motivoFalha(err.Error())
	}
	hist = append(hist, ia.Mensagem{Papel: ia.PapelUsuario, Texto: nova})
	total := sistema.Len()
	for _, h := range hist {
		total += len(h.Texto)
	}
	if total > maxCharsContexto {
		return ia.Pedido{}, motivoConversaGrande
	}
	pf := perfilDe(EsforcoRapido)
	return ia.Pedido{Modelo: pf.modelo, Esforco: pf.esforco, Estavel: sistema.String(), MaxTokens: maxTokensChat, Mensagens: hist}, nil
}

// historicoTarjado tarja cada par; o par que a guarda barra (dado pessoal sobrou) sai do histórico em vez de derrubar a
// conversa inteira.
func historicoTarjado(anon *anonimizador, pares []par) []ia.Mensagem {
	var hist []ia.Mensagem
	for _, p := range pares {
		pergunta, err1 := anon.tarjarGuardado(p.pergunta, "a conversa")
		resposta, err2 := anon.tarjarGuardado(p.resposta, "a conversa")
		if err1 != nil || err2 != nil {
			continue
		}
		hist = append(hist, ia.Mensagem{Papel: ia.PapelUsuario, Texto: pergunta}, ia.Mensagem{Papel: ia.PapelAssistente, Texto: resposta})
	}
	return hist
}

// perguntaDe é a mensagem do advogado logo antes da resposta.
func perguntaDe(msgs []db.MensagensConversaMinutum, respostaID pgtype.UUID) string {
	var pergunta string
	for _, x := range msgs {
		if x.ID == respostaID {
			break
		}
		if x.Papel == PapelUsuario {
			pergunta = x.Texto
		}
	}
	return pergunta
}

// gravarResposta põe a resposta em respondida com as alterações propostas, soma tokens e custo na minuta e publica
// minuta.chat.v1 (só ids), numa transação; a chave do evento é a resposta, então o retry não repete.
func (m *Modulo) gravarResposta(ctx context.Context, mi db.Minuta, mensagemID pgtype.UUID, texto string, uso ia.Uso, alteracoes []alteracaoProposta) error {
	entrada, saida := int32(uso.Entrada+uso.CacheLida+uso.CacheEscrita), int32(uso.Saida) //nolint:gosec // tokens de uma chamada cabem em int32
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.ResponderMensagem(ctx, db.ResponderMensagemParams{
			TenantID: mi.TenantID, ID: mensagemID, Texto: texto, TokensEntrada: entrada, TokensSaida: saida,
			CustoCentavos: numerico(uso.CustoCentavos), Modelo: uso.Modelo,
		})
		if err != nil {
			return fmt.Errorf("gravar resposta: %w", err)
		}
		if n == 0 {
			return nil
		}
		if err := somarNaMinuta(ctx, q, mi.TenantID, mi.ID, entrada, saida, uso.CustoCentavos); err != nil {
			return err
		}
		if err := gravarAlteracoes(ctx, q, mi, mensagemID, alteracoes); err != nil {
			return err
		}
		slog.InfoContext(ctx, string(EventoChat), "tenant_id", mi.TenantID.String(), "minuta_id", mi.ID.String(),
			"mensagem_id", mensagemID.String(), "modelo", uso.Modelo, "tokens_entrada", entrada, "tokens_saida", saida, "custo_centavos", uso.CustoCentavos)
		dados := daMinuta(mi.ID, mi.ContatoID).ComID("mensagemId", mensagemID)
		return publicar(ctx, tx, mi.TenantID, EventoChat, mensagemID.String(), dados)
	})
}

// falharResposta põe a resposta em falhou com o motivo (a conversa segue: o advogado manda de novo) e soma o gasto.
func (m *Modulo) falharResposta(ctx context.Context, tenant, minutaID, mensagemID pgtype.UUID, motivo motivoFalha, uso ia.Uso) error {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravarFalha)
	defer cancelar()
	entrada, saida := int32(uso.Entrada+uso.CacheLida+uso.CacheEscrita), int32(uso.Saida) //nolint:gosec // tokens de uma chamada cabem em int32
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.FalharMensagem(ctx, db.FalharMensagemParams{
			TenantID: tenant, ID: mensagemID, MotivoFalha: string(motivo), TokensEntrada: entrada, TokensSaida: saida,
			CustoCentavos: numerico(uso.CustoCentavos), Modelo: uso.Modelo,
		})
		if err != nil {
			return fmt.Errorf("falhar resposta: %w", err)
		}
		if n == 0 {
			return nil
		}
		slog.WarnContext(ctx, "resposta do chat não gerada", "tenant_id", tenant.String(), "minuta_id", minutaID.String(),
			"mensagem_id", mensagemID.String())
		return somarNaMinuta(ctx, q, tenant, minutaID, entrada, saida, uso.CustoCentavos)
	})
}

func somarNaMinuta(ctx context.Context, q *db.Queries, tenant, minutaID pgtype.UUID, entrada, saida int32, custo float64) error {
	if _, err := q.SomarUsoMinuta(ctx, db.SomarUsoMinutaParams{
		TokensEntrada: entrada, TokensSaida: saida, CustoCentavos: numerico(custo), TenantID: tenant, ID: minutaID,
	}); err != nil {
		return fmt.Errorf("somar uso na minuta: %w", err)
	}
	return nil
}
