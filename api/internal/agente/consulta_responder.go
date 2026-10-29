package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// As três respostas da equipe (cenário 5), com o estado em que cada uma deixa a consulta.
const (
	AcaoResolvi          = "resolvi"
	AcaoPrecisoDoCliente = "preciso_do_cliente"
	AcaoAssumir          = "assumir"
)

var estadoDaAcao = map[string]string{
	AcaoResolvi: ConsultaResolvida, AcaoPrecisoDoCliente: ConsultaAguardandoCliente, AcaoAssumir: ConsultaAssumida,
}

// respostaMaxima é o maxLength do texto da resposta no contrato, em caracteres.
const respostaMaxima = 4000

// PedidoResposta é a resposta de alguém da equipe a uma consulta.
type PedidoResposta struct {
	Tenant, Consulta, Usuario pgtype.UUID
	Acao, Texto               string
}

func (p *PedidoResposta) validar() error {
	p.Texto = strings.TrimSpace(p.Texto)
	if _, ok := estadoDaAcao[p.Acao]; !ok {
		return &ErroCampo{Campo: "acao", Motivo: "deve ser resolvi, preciso_do_cliente ou assumir"}
	}
	if n := utf8.RuneCountInString(p.Texto); n == 0 || n > respostaMaxima {
		return &ErroCampo{Campo: "texto", Motivo: "deve ter de 1 a 4000 caracteres"}
	}
	return nil
}

// ResponderConsulta muda o estado, grava o evento e, na mesma transação, enfileira o turno que leva a resposta ao
// cliente ou passa a conversa a quem respondeu (cenários 5 e 6). Fora de aguardando_equipe: ErrConsultaForaDoEstado.
func ResponderConsulta(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], p PedidoResposta) (Consulta, error) {
	if err := p.validar(); err != nil {
		return Consulta{}, err
	}
	var c Consulta
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		linha, err := q.ResponderConsulta(ctx, db.ResponderConsultaParams{StatusNovo: estadoDaAcao[p.Acao], TenantID: p.Tenant, ID: p.Consulta})
		if errors.Is(err, pgx.ErrNoRows) {
			return porQueNaoResponde(ctx, tx, p)
		}
		if err != nil {
			return fmt.Errorf("responder consulta: %w", err)
		}
		evento, err := q.InserirEventoConsulta(ctx, db.InserirEventoConsultaParams{
			TenantID: p.Tenant, ConsultaID: p.Consulta, Tipo: EventoRespondida, Quem: QuemEquipe, UsuarioID: p.Usuario,
			Acao: pgtype.Text{String: p.Acao, Valid: true}, Texto: pgtype.Text{String: p.Texto, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("evento da resposta: %w", err)
		}
		if err := seguirResposta(ctx, tx, fila, p, linha.ConversaID, evento); err != nil {
			return err
		}
		if err := aviso.Resolver(ctx, tx, p.Tenant, aviso.ConsultaEquipe, linha.ConversaID); err != nil {
			return fmt.Errorf("resolver aviso da consulta: %w", err)
		}
		c, err = consultaComEventos(ctx, q, linha)
		return err
	})
	if err != nil {
		return Consulta{}, err
	}
	// Sem o texto no log: a equipe pode ter escrito nele dado do cliente.
	slog.InfoContext(ctx, EventoConsultaRespondida, "tenant_id", p.Tenant.String(), "conversa_id", c.ConversaID.String(),
		"consulta_id", c.ID.String(), "acao", p.Acao, "quem", QuemEquipe)
	return c, nil
}

// seguirResposta: assumir passa a conversa a quem respondeu, pelo mesmo caminho do Assumir da caixa (o retorno
// agendado cai junto); as outras enfileiram o turno do agente (cenário 7).
func seguirResposta(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], p PedidoResposta, conv, evento pgtype.UUID) error {
	if p.Acao == AcaoAssumir {
		if _, err := conversa.Assumir(ctx, tx, p.Tenant, conv, p.Usuario); err != nil {
			return err
		}
		return CancelarAoAssumir(ctx, tx, p.Tenant, conv, p.Usuario)
	}
	args := RespondidaArgs{TenantID: p.Tenant.String(), ConversaID: conv.String(), EventoID: evento.String()}
	if _, err := fila.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("enfileirar turno da resposta: %w", err)
	}
	return nil
}

// porQueNaoResponde separa a consulta que não existe no escritório (404) da que não espera a equipe (409).
func porQueNaoResponde(ctx context.Context, b DBTX, p PedidoResposta) error {
	if err := consultaDoTenant(ctx, b, p.Tenant, p.Consulta); err != nil {
		return err
	}
	return ErrConsultaForaDoEstado
}

// consultaDoTenant: a consulta de outro escritório não existe (404, nunca 403).
func consultaDoTenant(ctx context.Context, b DBTX, tenant, id pgtype.UUID) error {
	_, err := db.New(b).VerConsulta(ctx, db.VerConsultaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrConsultaNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("ver consulta: %w", err)
	}
	return nil
}
