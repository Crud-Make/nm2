package orquestrador

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// fechar grava numa transação o pedido fechado, a proposta (se houver), a resposta no chat e o evento. Roda mesmo com
// o job cancelado, com prazo próprio; pedido já fechado por outra tentativa não ganha segunda resposta.
func (n *Interno) fechar(ctx context.Context, p db.PedidosAgenteInterno, s saida) error {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoFechar)
	defer cancelar()
	fechou := false
	err := pgx.BeginFunc(ctx, n.pool, func(tx pgx.Tx) error {
		linhas, err := db.New(tx).FecharPedidoInterno(ctx, db.FecharPedidoInternoParams{TenantID: p.TenantID, ID: p.ID,
			Dominio: pgtype.Text{String: s.dominio, Valid: s.dominio != ""}, Resultado: s.resultado,
			Ferramentas: append([]string{}, s.ferramentas...), CustoCentavos: int32(math.Ceil(s.custo))})
		if err != nil {
			return fmt.Errorf("fechar pedido do agente interno: %w", err)
		}
		if linhas == 0 {
			return nil
		}
		fechou = true
		return responderPedido(ctx, tx, p, s)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "agente_interno.decidiu", "tenant_id", p.TenantID.String(), "pedido_id", p.ID.String(),
		"dominio", s.dominio, "resultado", s.resultado, "ferramentas", len(s.ferramentas), "respondeu", fechou)
	return nil
}

// responderPedido grava o cartão, a mensagem do agente e o evento da pergunta.
func responderPedido(ctx context.Context, tx pgx.Tx, p db.PedidosAgenteInterno, s saida) error {
	propostaID, err := gravarProposta(ctx, tx, p, s)
	if err != nil {
		return err
	}
	resposta, err := chat.ResponderComoAgente(ctx, tx, p.TenantID, p.ConversaID, s.texto, propostaID)
	if err != nil {
		return fmt.Errorf("responder no chat: %w", err)
	}
	dados := eventos.Dados{"pedidoId": p.ID.String(), "usuarioId": p.UsuarioID.String(), "resultado": s.resultado}
	if s.dominio != "" {
		dados["tipo"] = s.dominio // o domínio é o tipo da pergunta (spec 057, Valor e medição)
	}
	dados["respostaId"] = resposta.ID // o job de memória lê a troca até aqui (spec 078)
	if s.entrada != "" {
		dados["entrada"] = s.entrada
	}
	return eventos.Publicar(ctx, tx, p.TenantID, eventos.Evento{Nome: EventoPerguntaInterna, Chave: p.ID.String(),
		Dados: dados.ComID("conversaId", p.ConversaID).ComID("propostaId", propostaID)})
}

// gravarProposta grava o cartão: aberta quando falta dado, já aceita quando o agente criou a tarefa.
func gravarProposta(ctx context.Context, tx pgx.Tx, p db.PedidosAgenteInterno, s saida) (pgtype.UUID, error) {
	params := db.CriarPropostaInternaParams{TenantID: p.TenantID, PedidoID: p.ID, UsuarioID: p.UsuarioID,
		ConversaID: p.ConversaID, Tipo: tipoTarefa}
	var r rascunho
	switch {
	case s.acao != nil:
		return criarProposta(ctx, tx, propostaDeAcao(params, *s.acao))
	case s.tarefa.Valid:
		t, err := tarefa.Ver(ctx, tx, p.TenantID, s.tarefa)
		if err != nil {
			return pgtype.UUID{}, fmt.Errorf("ler tarefa criada pelo agente: %w", err)
		}
		r = rascunhoDaTarefa(t)
		params.Status, params.TarefaID, params.Faltando = internaAceita, s.tarefa, []string{}
	case s.proposta != nil:
		r = rascunhoDe(s.proposta.Rascunho)
		params.Status, params.Faltando = internaAberta, s.proposta.Faltando
	default:
		return pgtype.UUID{}, nil
	}
	bruto, err := json.Marshal(r)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("rascunho: %w", err)
	}
	params.Rascunho = bruto
	return criarProposta(ctx, tx, params)
}

// propostaDeAcao é o cartão aberto da ação (spec 063): o rascunho guarda os Dados para o dono executar no aceite.
func propostaDeAcao(params db.CriarPropostaInternaParams, a equipe.Acao) db.CriarPropostaInternaParams {
	params.Status, params.Faltando, params.Tipo, params.Resumo = internaAberta, []string{}, a.Tipo, a.Resumo
	params.Rascunho = a.Dados
	if len(a.Dados) == 0 {
		params.Rascunho = []byte("{}")
	}
	params.HashConteudo = pgtype.Text{String: hashConteudo(a.Tipo, a.Resumo, params.Rascunho), Valid: true}
	return params
}

func criarProposta(ctx context.Context, tx pgx.Tx, params db.CriarPropostaInternaParams) (pgtype.UUID, error) {
	prop, err := db.New(tx).CriarPropostaInterna(ctx, params)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("criar proposta do agente interno: %w", err)
	}
	return prop.ID, nil
}

func rascunhoDaTarefa(t tarefa.Tarefa) rascunho {
	r := rascunho{Descricao: t.Descricao, Prazo: t.Prazo, Prioridade: t.Prioridade, ListaID: t.ListaID}
	if t.Responsavel != nil {
		r.ResponsavelID = t.Responsavel.ID
	}
	return r
}
