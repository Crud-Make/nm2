package chat

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
)

// Fala é uma mensagem da conversa com o agente, sem autor nem id (o agente só vê o texto).
type Fala struct {
	DoAgente bool
	Texto    string
}

// errHistoricoVazio é pedir zero falas: erro de quem chama, não da conversa.
var errHistoricoVazio = errors.New("histórico precisa de ao menos uma fala")

// Historico devolve até n falas da conversa do tipo agente, em ordem de envio, terminando na mensagem ate.
// Conversa de outro tenant ou de outro tipo, ou ate fora dela, devolve ErrNaoEncontrada.
func Historico(ctx context.Context, b Banco, tenant, conversa, ate pgtype.UUID, n int) ([]Fala, error) {
	if n < 1 {
		return nil, errHistoricoVazio
	}
	if err := soNoAgente(ctx, b, tenant, conversa); err != nil {
		return nil, err
	}
	linhas, err := db.New(b).HistoricoDoAgente(ctx, db.HistoricoDoAgenteParams{TenantID: tenant, ConversaID: conversa, Ate: ate, Limite: int32(min(n, porPagina))})
	if err != nil {
		return nil, fmt.Errorf("histórico da conversa do agente: %w", err)
	}
	if len(linhas) == 0 {
		return nil, ErrNaoEncontrada
	}
	falas := make([]Fala, 0, len(linhas))
	for _, l := range slices.Backward(linhas) {
		falas = append(falas, Fala{DoAgente: l.DoAgente, Texto: l.Texto})
	}
	return falas, nil
}
