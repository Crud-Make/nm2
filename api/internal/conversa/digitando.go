package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// Digitador é o canal que mostra "digitando" ao cliente; o enviador que não implementa (Instagram) não mostra nada.
type Digitador interface {
	// Digitando marca a mensagem recebida como lida e mostra "digitando" por até 25 s ou até a resposta.
	Digitando(ctx context.Context, tenantID, canalWhatsappID pgtype.UUID, mensagemIDExterno string) error
}

// MostrarDigitando mostra "digitando" pela última mensagem do cliente enquanto o agente pensa (spec 018, cenário 10).
// Canal sem "digitando" ou conversa sem entrada: nada a fazer.
func (m *Modulo) MostrarDigitando(ctx context.Context, tenant, conversa pgtype.UUID) error {
	c, err := ContextoDoAgente(ctx, m.pool, tenant, conversa)
	if err != nil {
		return err
	}
	d, ok := m.enviadores[c.Canal].(Digitador)
	if !ok || c.ultimaEntradaIDExterno == "" {
		return nil
	}
	if err := d.Digitando(ctx, tenant, c.canalWhatsappID, c.ultimaEntradaIDExterno); err != nil {
		return fmt.Errorf("mostrar digitando: %w", err)
	}
	return nil
}
