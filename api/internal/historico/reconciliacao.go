package historico

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Reconciliar cruza por ID a fotografia com as tarefas importadas e o acervo (spec 094, cenários 27 e 28). Só admin;
// só lê: nenhuma tabela muda. Não audita e não confere a chave (quem chama faz).
func (m *Modulo) Reconciliar(ctx context.Context, quem sessao.Identidade, foto pgtype.UUID, categoria, cursor string, tamanho int) (Reconciliacao, error) {
	if !categoriaValida(categoria) {
		return Reconciliacao{}, ErrPedidoInvalido{"categoria desconhecida"}
	}
	tamanho = max(1, min(tamanho, 100))
	q := db.New(m.pool)
	if err := fotografiaDoAdmin(ctx, q, quem, foto); err != nil {
		return Reconciliacao{}, err
	}
	linhas, err := q.RegistrosDaFotografia(ctx, db.RegistrosDaFotografiaParams{TenantID: quem.TenantID, FotografiaID: foto})
	if err != nil {
		return Reconciliacao{}, fmt.Errorf("registros da fotografia: %w", err)
	}
	imp, err := m.fontes.SituacaoNaImportacao(ctx, quem.TenantID, nil)
	if err != nil {
		return Reconciliacao{}, fmt.Errorf("situação na importação: %w", err)
	}
	ac, err := m.fontes.TarefasNoAcervo(ctx, quem.TenantID)
	if err != nil {
		return Reconciliacao{}, fmt.Errorf("tarefas no acervo: %w", err)
	}
	regs := make([]registroReconciliar, 0, len(linhas))
	for _, l := range linhas {
		regs = append(regs, registroReconciliar{IDExterno: l.IDExterno, Titulo: reconNulavel(l.Titulo),
			Status: reconNulavel(l.StatusHistorico), Lista: reconNulavel(l.Lista)})
	}
	return paginarReconciliacao(categorizar(regs, imp, ac), foto, categoria, cursor, tamanho)
}

func reconNulavel(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}
