package midia

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia/internal/db"
)

// DasMensagens devolve a mídia de cada mensagem da página do histórico numa consulta só; a chave é o id da mensagem.
func (m *Modulo) DasMensagens(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]Info, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	linhas, err := db.New(m.pool).MidiasDasMensagens(ctx, db.MidiasDasMensagensParams{TenantID: tenant, MensagemIds: ids})
	if err != nil {
		return nil, fmt.Errorf("mídias das mensagens: %w", err)
	}
	infos := make(map[pgtype.UUID]Info, len(linhas))
	for _, l := range linhas {
		infos[l.MensagemID] = Info{
			Disponivel: l.Estado == estadoDisponivel, Mime: l.Mime, NomeArquivo: l.NomeArquivo.String,
			Legenda: l.Legenda, Tamanho: l.Tamanho.Int64, Voz: l.Voz,
		}
	}
	return infos, nil
}
