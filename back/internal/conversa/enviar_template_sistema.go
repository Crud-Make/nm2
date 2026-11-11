package conversa

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
)

// ErrPrimeiraMensagem explica em português por que o sistema não mandou o template; vira o motivo da conversa.
type ErrPrimeiraMensagem struct{ Motivo string }

func (e *ErrPrimeiraMensagem) Error() string { return e.Motivo }

// EnviarTemplateDoSistema manda o template aprovado a quem acabou de chegar (captação, spec 011), sem atendente.
// As conferências são as do envio humano menos o "assumiu": bloqueio (sem confirmar), aprovado, suportado e
// variáveis completas. A chave de idempotência evita mandar duas vezes a mesma chegada.
func (m *Modulo) EnviarTemplateDoSistema(ctx context.Context, tenantID, conversaID, templateID, chave pgtype.UUID, valores map[string]string) error {
	c, err := VerConversa(ctx, m.pool, tenantID, conversaID)
	if err != nil {
		return err
	}
	if c.Canal != "whatsapp" {
		return &ErrPrimeiraMensagem{"Template só existe no WhatsApp"}
	}
	err = contato.ConferirBloqueio(ctx, m.pool, tenantID, c.ContatoID, pgtype.UUID{}, false)
	if errors.Is(err, contato.ErrBloqueado) {
		return &ErrPrimeiraMensagem{"Cliente pediu para não receber mensagens"}
	}
	if err != nil {
		return fmt.Errorf("conferir bloqueio: %w", err)
	}
	modelo, err := m.modelos.Modelo(ctx, tenantID, templateID)
	if errors.Is(err, ErrModeloNaoEncontrado) {
		return &ErrPrimeiraMensagem{"Template da fonte não encontrado"}
	}
	if err != nil {
		return fmt.Errorf("buscar template: %w", err)
	}
	if motivo := recusaDoModelo(modelo, valores); motivo != "" {
		return &ErrPrimeiraMensagem{motivo}
	}
	p := Pedido{
		TenantID: tenantID, ConversaID: conversaID, Chave: chave, DoSistema: true,
		Template: &PedidoTemplate{Modelo: modelo, Valores: valores}, Texto: preencher(modelo.Texto, valores),
	}
	if _, err := m.Enviar(ctx, p); err != nil {
		return fmt.Errorf("enviar template do sistema: %w", err)
	}
	return nil
}

func recusaDoModelo(m Modelo, valores map[string]string) string {
	switch {
	case m.Situacao != "aprovado":
		return "O template da fonte não está aprovado na Meta"
	case !m.Suportado:
		return "O template da fonte ainda não é suportado"
	}
	if falta := faltando(m, valores); len(falta) > 0 {
		return "Faltam dados do lead para o template: " + strings.Join(falta, ", ")
	}
	return ""
}
