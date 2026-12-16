package agente

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/chat"
)

// CacoMovimentacaoDoEmail registra em caco_acoes a movimentação que o e-mail gerou (o Desfazer apaga ela e o prazo)
// e avisa o responsável no chat. A chave (id do Gmail + processo) faz a leitura repetida não avisar de novo.
func CacoMovimentacaoDoEmail(pool *pgxpool.Pool, nomes chat.Nomes) func(ctx context.Context, a caco.Alvo, mov pgtype.UUID, chave, resumo string) error {
	registrar, avisar := CacoRegistrar(pool), CacoAvisar(pool, nomes)
	return func(ctx context.Context, a caco.Alvo, mov pgtype.UUID, chave, resumo string) error {
		var rodada pgtype.UUID
		_, _ = rand.Read(rodada.Bytes[:])
		rodada.Valid = true
		id, novo, err := registrar(ctx, a, rodada, caco.Acao{Tipo: "movimentacao_email", Alvo: mov.String(), Resumo: resumo}, chave)
		if err != nil || !novo {
			return err
		}
		if err := db.New(pool).GravarCacoCriado(ctx, db.GravarCacoCriadoParams{TenantID: a.Tenant, ID: id, CriadoID: mov}); err != nil {
			return fmt.Errorf("caco movimentação do e-mail: %w", err)
		}
		return avisar(ctx, a, id, resumo)
	}
}
