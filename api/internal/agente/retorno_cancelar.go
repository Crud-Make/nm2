package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// Motivos do cancelamento que o sistema grava (cenário 10); o código vai ao log, o texto à tela.
var (
	canceladoEquipe    = motivo{"equipe_assumiu", "A equipe assumiu a conversa"}
	canceladoForaDaIA  = motivo{"fora_da_ia", "A conversa estava com a equipe na hora do retorno"}
	canceladoOptOut    = motivo{"opt_out", "O cliente pediu para não receber mensagens"}
	canceladoDesligado = motivo{"agente_desligado", "O atendimento automático estava desligado na hora do retorno"}
	canceladoCanal     = motivo{"canal_desconectado", "O canal da conversa estava desconectado na hora do retorno"}
	canceladoTemplate  = motivo{"falta_template", "Fora da janela de 24 horas e sem o template de retorno"}
	canceladoPedido    = motivo{"pedido", ""} // a equipe ou o agente escreveu o motivo
)

// CancelarRetorno cancela o vivo gravando quem e por quê (cenários 9 e 12); sem vivo, ou o disparo ganhou, ErrSemRetorno.
func CancelarRetorno(ctx context.Context, b DBTX, tenant, conv, usuario pgtype.UUID, texto string) (Retorno, error) {
	if texto == "" || len([]rune(texto)) > motivoMaximo {
		return Retorno{}, &ErroCampo{"motivo", "informe o motivo, até 500 caracteres"}
	}
	r, err := cancelar(ctx, b, tenant, conv, usuario, motivo{canceladoPedido.codigo, texto})
	if errors.Is(err, pgx.ErrNoRows) {
		return Retorno{}, ErrSemRetorno
	}
	return r, err
}

// CancelarAoAssumir é chamado pela caixa quando alguém da equipe assume a conversa (cenário 10): devolver à IA depois
// não revive o retorno. Sem retorno vivo, não faz nada.
func (m *Modulo) CancelarAoAssumir(ctx context.Context, tenant, conv, usuario pgtype.UUID) error {
	_, err := cancelar(ctx, m.pool, tenant, conv, usuario, canceladoEquipe)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}

// cancelarPeloSistema cancela sem usuário; sem vivo não é erro.
func cancelarPeloSistema(ctx context.Context, b DBTX, tenant, conv pgtype.UUID, m motivo) error {
	_, err := cancelar(ctx, b, tenant, conv, pgtype.UUID{}, m)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}

// cancelar é o UPDATE condicional: perde a corrida para o disparo sem erro (pgx.ErrNoRows para quem chama).
func cancelar(ctx context.Context, b DBTX, tenant, conv, usuario pgtype.UUID, m motivo) (Retorno, error) {
	r, err := db.New(b).CancelarRetorno(ctx, db.CancelarRetornoParams{
		Motivo: m.texto, CanceladoPorUsuario: usuario, TenantID: tenant, ConversaID: conv,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Retorno{}, err
	}
	if err != nil {
		return Retorno{}, fmt.Errorf("cancelar retorno: %w", err)
	}
	slog.InfoContext(ctx, EventoRetornoCancelado, "tenant_id", tenant.String(), "conversa_id", conv.String(),
		"retorno_id", r.ID.String(), "motivo", m.codigo, "por", quemFez(usuario))
	return retornoDe(r), nil
}
