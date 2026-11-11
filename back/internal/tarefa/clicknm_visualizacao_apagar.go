package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ApagarVisualizacao apaga a visualização; a Minhas tarefas e a padrão ficam (422), e a trava da árvore impede que
// a padrão mude entre a conferência e o DELETE.
func ApagarVisualizacao(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID) error {
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := travarArvore(ctx, q, quem.TenantID); err != nil {
			return err
		}
		v, err := buscarVisualizacao(ctx, q, quem, id)
		if err != nil {
			return err
		}
		switch {
		case !podeEditar(v, quem):
			return proibido()
		case v.Minhas:
			return regra422(tituloMinhasFica)
		case v.Padrao:
			return regra422(tituloPadraoFica)
		}
		n, err := q.ApagarVisualizacao(ctx, db.ApagarVisualizacaoParams{TenantID: quem.TenantID, ID: id,
			UsuarioID: quem.UsuarioID, VeTodos: podeVerPrivado(quem.Papel)})
		if err != nil {
			return fmt.Errorf("apagar visualização: %w", err)
		}
		if n == 0 {
			return proibido()
		}
		return nil
	})
}
