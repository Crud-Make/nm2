package reunioes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Erros de ExecutarAcao.
var (
	ErrSemPermissao = errors.New("sem permissão para a agenda")
	ErrDados        = errors.New("dados da ação inválidos")
)

// ExecutarAcao roda a ação aceita no cartão com a identidade de quem aceitou: papel e dados conferidos de novo.
func (a *Agente) ExecutarAcao(ctx context.Context, quem sessao.Identidade, ac equipe.Acao) (string, error) {
	if !pode(quem) {
		return "", ErrSemPermissao
	}
	switch ac.Tipo {
	case TipoMarcar:
		return a.marcar(ctx, quem, ac.Dados)
	case TipoDesmarcar:
		return a.desmarcar(ctx, quem, ac.Dados)
	}
	return "", fmt.Errorf("ação desconhecida %q", ac.Tipo)
}

func (a *Agente) marcar(ctx context.Context, quem sessao.Identidade, b json.RawMessage) (string, error) {
	var d dadosMarcar
	if json.Unmarshal(b, &d) != nil || !d.ConversaID.Valid || !d.Chave.Valid || d.Inicio.IsZero() {
		return "", ErrDados
	}
	_, err := a.agenda.Marcar(ctx, agenda.PedidoMarcar{TenantID: quem.TenantID, ConversaID: d.ConversaID, Inicio: d.Inicio, Chave: d.Chave})
	if err != nil {
		return "", fmt.Errorf("marcar reunião: %w", err)
	}
	return fmt.Sprintf("Reunião com %s marcada para %s.", d.Cliente, quando(d.Inicio)), nil
}

func (a *Agente) desmarcar(ctx context.Context, quem sessao.Identidade, b json.RawMessage) (string, error) {
	var d dadosDesmarcar
	if json.Unmarshal(b, &d) != nil || !d.ReuniaoID.Valid {
		return "", ErrDados
	}
	if _, err := a.agenda.Desmarcar(ctx, quem.TenantID, d.ReuniaoID); err != nil {
		return "", fmt.Errorf("desmarcar reunião: %w", err)
	}
	return fmt.Sprintf("Reunião com %s de %s desmarcada.", d.Cliente, quando(d.Inicio)), nil
}
