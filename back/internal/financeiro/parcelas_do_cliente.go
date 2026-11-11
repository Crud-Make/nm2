package financeiro

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
)

// ParcelaDoCliente é o schema ParcelaDoCliente: o que a ferramenta consultar_parcelas entrega ao agente (038-D). Só a
// parcela em aberto do próprio cliente; sem observação, quem baixou nem honorário de outro contato.
type ParcelaDoCliente struct {
	Parcela    string `json:"parcela"`    // "2 de 5" ou "única"
	Valor      string `json:"valor"`      // "R$ 1.500,00"
	Vencimento string `json:"vencimento"` // "10/09/2026"
	Situacao   string `json:"situacao"`   // "vence hoje", "venceu em 10/09 e segue em aberto"
}

// ParcelasDoCliente lê as parcelas em aberto do contato, as mais antigas primeiro (até 20).
func ParcelasDoCliente(ctx context.Context, b Banco, tenant, contato pgtype.UUID, agora time.Time) ([]ParcelaDoCliente, error) {
	linhas, err := db.New(b).ParcelasDoContato(ctx, db.ParcelasDoContatoParams{TenantID: tenant, ContatoID: contato})
	if err != nil {
		return nil, fmt.Errorf("ler parcelas do contato: %w", err)
	}
	hoje := hojeSP(agora)
	saida := make([]ParcelaDoCliente, 0, len(linhas))
	for _, l := range linhas {
		saida = append(saida, ParcelaDoCliente{
			Parcela: rotuloDaParcela(l.Numero, l.TotalParcelas), Valor: reais(l.ValorCentavos), Vencimento: l.Vencimento.Time.Format("02/01/2006"),
			Situacao: situacaoDoVencimento(l.Vencimento.Time, hoje),
		})
	}
	return saida, nil
}
