package reuniaovenda

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// GravarTranscricao grava o texto (colado ou .txt/.vtt), como a entrevista.
func GravarTranscricao(ctx context.Context, b Banco, tenant, id pgtype.UUID, texto string) (Reuniao, error) {
	if strings.TrimSpace(texto) == "" || len(texto) > transcricaoMaxima {
		return Reuniao{}, ErrInvalido
	}
	r, err := ler(b.QueryRow(ctx, `UPDATE reunioes_venda SET transcricao = $3 WHERE tenant_id = $1 AND id = $2 RETURNING `+colunas,
		tenant, id, texto))
	if err != nil && !errors.Is(err, ErrNaoEncontrada) {
		return r, fmt.Errorf("gravar transcrição da reunião: %w", err)
	}
	return r, err
}
