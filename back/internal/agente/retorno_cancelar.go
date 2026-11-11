package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Motivos do cancelamento que o sistema grava (cenário 10); o código vai ao log, o texto à tela.
var (
	canceladoEquipe    = motivo{"equipe_assumiu", "A equipe assumiu a conversa"}
	canceladoForaDaIA  = motivo{"fora_da_ia", "A conversa estava com a equipe na hora do retorno"}
	canceladoOptOut    = motivo{"opt_out", "O cliente pediu para não receber mensagens"}
	canceladoDesligado = motivo{"agente_desligado", "O atendimento automático estava desligado na hora do retorno"}
	canceladoCanal     = motivo{"canal_desconectado", "O canal da conversa estava desconectado na hora do retorno"}
	canceladoTemplate  = motivo{"falta_template", "Fora da janela de 24 horas e sem o template de retorno"}
	canceladoFalhou    = motivo{"falhou", "O envio falhou em todas as tentativas"}
	canceladoPedido    = motivo{"pedido", ""} // a equipe ou o agente escreveu o motivo
)

// CancelarRetorno cancela o vivo gravando quem e por quê (cenários 9 e 12); sem vivo, ou o disparo ganhou, ErrSemRetorno.
func CancelarRetorno(ctx context.Context, b Transacional, tenant, conv, usuario pgtype.UUID, texto string) (Retorno, error) {
	if texto == "" || utf8.RuneCountInString(texto) > motivoMaximo {
		return Retorno{}, &ErroCampo{"motivo", "informe o motivo, até 500 caracteres"}
	}
	r, err := cancelar(ctx, b, tenant, conv, usuario, motivo{canceladoPedido.codigo, texto})
	if errors.Is(err, pgx.ErrNoRows) {
		return Retorno{}, ErrSemRetorno
	}
	return r, err
}

// CancelarAoAssumir roda no assumir da caixa: cancela o retorno (028, cenário 10) e fecha a consulta aberta (021).
func CancelarAoAssumir(ctx context.Context, tx pgx.Tx, tenant, conv, usuario pgtype.UUID) error {
	if err := cancelarDaConversa(ctx, tx, tenant, conv, usuario, canceladoEquipe); err != nil {
		return err
	}
	return fecharConsultaDaConversa(ctx, tx, db.FecharConsultasDaConversaParams{
		StatusNovo: ConsultaAssumida, TenantID: tenant, ConversaID: conv, Quem: QuemEquipe, UsuarioID: usuario, Texto: fechouAoAssumir,
	})
}

// CancelarPorOptOut roda no pedido para parar: cancela o retorno e a consulta aberta; desbloquear não revive nenhum.
func CancelarPorOptOut(ctx context.Context, tx pgx.Tx, tenant, conv pgtype.UUID) error {
	if err := cancelarDaConversa(ctx, tx, tenant, conv, pgtype.UUID{}, canceladoOptOut); err != nil {
		return err
	}
	return fecharConsultaDaConversa(ctx, tx, db.FecharConsultasDaConversaParams{
		StatusNovo: ConsultaCancelada, TenantID: tenant, ConversaID: conv, Quem: QuemSistema, Texto: fechouOptOut,
	})
}

// cancelarPeloSistema cancela sem usuário; sem vivo não é erro.
func cancelarPeloSistema(ctx context.Context, b Transacional, tenant, conv pgtype.UUID, m motivo) error {
	return cancelarDaConversa(ctx, b, tenant, conv, pgtype.UUID{}, m)
}

// cancelarDaConversa cancela o vivo, se houver; um evento por retorno cancelado.
func cancelarDaConversa(ctx context.Context, b Transacional, tenant, conv, usuario pgtype.UUID, m motivo) error {
	var cancelados []db.CancelarRetornosDaConversaRow
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		cancelados, err = db.New(tx).CancelarRetornosDaConversa(ctx, db.CancelarRetornosDaConversaParams{
			Motivo: m.texto, CanceladoPorUsuario: usuario, TenantID: tenant, ConversaID: conv,
		})
		if err != nil {
			return fmt.Errorf("cancelar retorno da conversa: %w", err)
		}
		for _, c := range cancelados {
			if err := publicarRetornoCancelado(ctx, tx, tenant, conv, c.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, c := range cancelados {
		logCancelado(ctx, tenant, conv, c.ID, m, usuario)
	}
	return nil
}

// cancelar é o UPDATE condicional: perde a corrida para o disparo sem erro (pgx.ErrNoRows para quem chama).
func cancelar(ctx context.Context, b Transacional, tenant, conv, usuario pgtype.UUID, m motivo) (Retorno, error) {
	var r db.Retorno
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		r, err = db.New(tx).CancelarRetorno(ctx, db.CancelarRetornoParams{
			Motivo: m.texto, CanceladoPorUsuario: usuario, TenantID: tenant, ConversaID: conv,
		})
		if err != nil {
			return err
		}
		return publicarRetornoCancelado(ctx, tx, tenant, conv, r.ID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Retorno{}, err
	}
	if err != nil {
		return Retorno{}, fmt.Errorf("cancelar retorno: %w", err)
	}
	logCancelado(ctx, tenant, conv, r.ID, m, usuario)
	return retornoDe(r), nil
}

func logCancelado(ctx context.Context, tenant, conv, retorno pgtype.UUID, m motivo, usuario pgtype.UUID) {
	slog.InfoContext(ctx, EventoRetornoCancelado, "tenant_id", tenant.String(), "conversa_id", conv.String(),
		"retorno_id", retorno.String(), "motivo", m.codigo, "por", quemFez(usuario))
}
