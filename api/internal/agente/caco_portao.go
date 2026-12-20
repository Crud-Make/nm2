package agente

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
)

// PortaoDoCaco lê o teto e a suspensão do Caco no tenant para o despacho de ferramentas (spec 092), num só lugar para
// o chat, o anexo e a voz. Falha de leitura fica no mais fechado: teto 2 e, se a suspensão não leu, suspenso.
func PortaoDoCaco(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, dominio string) *equipe.Portao {
	p := &equipe.Portao{Dominio: dominio, Teto: equipe.TetoPadrao}
	suspenso, err := CacoSuspenso(ctx, pool, tenant)
	if err != nil {
		suspenso = true
		slog.ErrorContext(ctx, "caco.portao", "tenant_id", tenant.String(), "etapa", "suspensao", "erro", err)
	}
	p.Suspenso = suspenso
	if teto, err := CacoTetoNivel(ctx, pool, tenant); err == nil {
		p.Teto = int(teto)
	} else {
		slog.ErrorContext(ctx, "caco.portao", "tenant_id", tenant.String(), "etapa", "teto", "erro", err)
	}
	return p
}
