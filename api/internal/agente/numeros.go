package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// maxNumerosDoAgente é o maxItems do contrato (schema NumerosDoAgente).
const maxNumerosDoAgente = 50

// Numeros é onde o criado atende: Todos = qualquer número e o Instagram (cenário 7); senão os da lista e,
// com Instagram, também o Instagram.
type Numeros struct {
	Todos     bool
	Numeros   []pgtype.UUID // ids de GET /v1/whatsapp/numeros
	Instagram bool
}

type numerosJSON struct {
	Todos     *bool          `json:"todos"`
	Numeros   *[]pgtype.UUID `json:"numeros"`
	Instagram *bool          `json:"instagram"`
}

func (n Numeros) paraJSON() numerosJSON {
	ns := n.Numeros
	if ns == nil {
		ns = []pgtype.UUID{}
	}
	return numerosJSON{Todos: &n.Todos, Numeros: &ns, Instagram: &n.Instagram}
}

// DefinirNumeros troca onde o criado ativo atende; número que não é do escritório é 400 e nada muda (cenário 7).
func (m *Modulo) DefinirNumeros(ctx context.Context, tenant pgtype.UUID, chave string, n Numeros) (Agente, error) {
	if len(n.Numeros) > maxNumerosDoAgente {
		return Agente{}, &ErroCampo{"numeros", fmt.Sprintf("até %d", maxNumerosDoAgente)}
	}
	var id pgtype.UUID
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		k, err := criadoParaEscrever(ctx, tx, tenant, chave)
		if err != nil {
			return err
		}
		id, err = db.New(tx).DefinirNumeros(ctx, db.DefinirNumerosParams{TenantID: tenant, ID: k.ID,
			TodosOsNumeros: n.Todos, AtendeInstagram: n.Instagram, Numeros: n.Numeros})
		if errors.Is(err, pgx.ErrNoRows) { // o agente acabou de ser conferido: sobra número fora do escritório
			return &ErroCampo{"numeros", "há número que não é do escritório"}
		}
		if err != nil {
			return fmt.Errorf("definir números: %w", err)
		}
		return nil
	})
	if err != nil {
		return Agente{}, err
	}
	return m.Ler(ctx, tenant, id)
}
