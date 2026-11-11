package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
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
// A linha do agente fica travada do primeiro comando ao commit: dois pedidos juntos ficam com a lista de um deles.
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
		id = k.ID
		q := db.New(tx)
		if err := travarCriado(ctx, q, tenant, id); err != nil {
			return err
		}
		alheios, err := q.ContarNumerosAlheios(ctx, db.ContarNumerosAlheiosParams{TenantID: tenant, Numeros: n.Numeros})
		if err != nil {
			return fmt.Errorf("conferir números: %w", err)
		}
		if alheios > 0 {
			return &ErroCampo{"numeros", "há número que não é do escritório"}
		}
		return trocarNumeros(ctx, q, tenant, id, n)
	})
	if err != nil {
		return Agente{}, err
	}
	return m.Ler(ctx, tenant, id)
}

func trocarNumeros(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, n Numeros) error {
	err := q.DefinirOndeAtende(ctx, db.DefinirOndeAtendeParams{TenantID: tenant, ID: id, TodosOsNumeros: n.Todos, AtendeInstagram: n.Instagram})
	if err != nil {
		return fmt.Errorf("definir onde atende: %w", err)
	}
	if err := q.ApagarNumerosDoAgente(ctx, db.ApagarNumerosDoAgenteParams{TenantID: tenant, AgenteID: id}); err != nil {
		return fmt.Errorf("apagar números: %w", err)
	}
	if err := q.LigarNumerosAoAgente(ctx, db.LigarNumerosAoAgenteParams{TenantID: tenant, AgenteID: id, Numeros: n.Numeros}); err != nil {
		return fmt.Errorf("ligar números: %w", err)
	}
	return nil
}

// travarCriado trava a linha do criado ativo; arquivado no meio do caminho é 404.
func travarCriado(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID) error {
	_, err := q.TravarCriado(ctx, db.TravarCriadoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrAgenteNaoExiste
	}
	if err != nil {
		return fmt.Errorf("travar agente criado: %w", err)
	}
	return nil
}
