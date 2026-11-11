package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Baixar dá baixa manual na parcela aberta, grava quem baixou e publica parcela.baixada.v1 (item 7); o honorário
// vira quitado quando não sobra parcela aberta.
func Baixar(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID) (Honorario, error) {
	return mudarParcela(ctx, b, quem.TenantID, id, func(ctx context.Context, tx pgx.Tx, q *db.Queries) error {
		pago, err := q.BaixarParcela(ctx, db.BaixarParcelaParams{TenantID: quem.TenantID, ID: id, BaixadoPor: quem.UsuarioID})
		if errors.Is(err, pgx.ErrNoRows) {
			return situacaoBarrada(ctx, q, quem.TenantID, id, map[string]string{
				"paga": "Esta parcela já foi baixada", "cancelada": "Esta parcela foi cancelada",
			})
		}
		if err != nil {
			return fmt.Errorf("baixar parcela: %w", err)
		}
		// desfazer e baixar de novo é outra baixa: a chave leva o instante
		chave := id.String() + "|" + pago.Time.UTC().Format("2006-01-02T15:04:05.000000Z")
		dados := eventos.Dados{"parcelaId": id.String(), "origem": "manual"}.ComID("baixadoPorId", quem.UsuarioID)
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoParcelaBaixada, Chave: chave, Dados: dados})
	})
}

func baixarHTTP(b Transacional) http.HandlerFunc { return parcelaHTTP(b, "baixar parcela", Baixar) }
