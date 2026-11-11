package webhook

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// porPagina é o tamanho da página; a query traz um a mais para saber se há próxima.
const porPagina = 50

// Entrega é uma linha do histórico: o que saiu, quando e o que o destino respondeu.
type Entrega struct {
	ID               pgtype.UUID
	IDEntrega        pgtype.UUID
	Evento           string
	CriadaEm         time.Time
	EntregueEm       time.Time
	Status           string
	Tentativas       int
	UltimoStatusHTTP int
	UltimoErro       string
}

// ListarEntregas devolve a página do histórico do destino, a mais recente primeiro; o cursor é o id da última vista.
func (m *Modulo) ListarEntregas(ctx context.Context, tenantID, destinoID, cursor pgtype.UUID) ([]Entrega, pgtype.UUID, error) {
	q := db.New(m.pool)
	if err := m.conferirDono(ctx, tenantID, destinoID); err != nil {
		return nil, pgtype.UUID{}, err
	}
	p := db.ListarEntregasWebhookParams{TenantID: tenantID, DestinoID: destinoID}
	if cursor.Valid {
		c, err := q.EntregaWebhook(ctx, db.EntregaWebhookParams{TenantID: tenantID, ID: cursor})
		if err != nil {
			return nil, pgtype.UUID{}, ErrNaoEncontrado
		}
		p.AntesEm, p.AntesID = c.CriadaEm, c.ID
	}
	linhas, err := q.ListarEntregasWebhook(ctx, p)
	if err != nil {
		return nil, pgtype.UUID{}, fmt.Errorf("listar entregas: %w", err)
	}
	var proximo pgtype.UUID
	if len(linhas) > porPagina {
		linhas, proximo = linhas[:porPagina], linhas[porPagina-1].ID
	}
	itens := make([]Entrega, len(linhas))
	for i, l := range linhas {
		itens[i] = Entrega{
			ID: l.ID, IDEntrega: l.IDEntrega, Evento: l.Evento, CriadaEm: l.CriadaEm.Time, EntregueEm: l.EntregueEm.Time,
			Status: l.Status, Tentativas: int(l.Tentativas), UltimoStatusHTTP: int(l.UltimoStatusHttp.Int32), UltimoErro: l.UltimoErro.String,
		}
	}
	return itens, proximo, nil
}
