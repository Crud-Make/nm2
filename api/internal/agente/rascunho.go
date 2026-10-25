package agente

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// SalvarRascunho cria o rascunho ou troca o que existe; a publicada segue atendendo (cenário 27). Dois salvando, vale o último.
func (m *Modulo) SalvarRascunho(ctx context.Context, tenant, usuario pgtype.UUID, papel, instrucoes string, ps []string) (Agente, error) {
	if err := conferirPapel(papel); err != nil {
		return Agente{}, err
	}
	instrucoes, ps, err := m.validarRascunho(papel, instrucoes, ps)
	if err != nil {
		return Agente{}, err
	}
	err = m.comAgenteTravado(ctx, tenant, papel, func(q *db.Queries, agente pgtype.UUID) error {
		_, err := q.SalvarRascunho(ctx, db.SalvarRascunhoParams{
			Instrucoes: instrucoes, PalavrasPassagem: ps, CriadaPor: usuario, TenantID: tenant, AgenteID: agente,
		})
		if err != nil {
			return fmt.Errorf("salvar rascunho: %w", err)
		}
		return nil
	})
	if err != nil {
		return Agente{}, err
	}
	return m.Ler(ctx, tenant, papel)
}

// comAgenteTravado abre a transação com a linha do agente travada como primeiro comando: quem chega depois espera e
// já lê o que o primeiro gravou (Read Committed tira foto nova a cada comando).
func (m *Modulo) comAgenteTravado(ctx context.Context, tenant pgtype.UUID, papel string, f func(*db.Queries, pgtype.UUID) error) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := GarantirPapeis(ctx, tx, tenant, m.nicho); err != nil {
			return err
		}
		q := db.New(tx)
		a, err := q.TravarAgente(ctx, db.TravarAgenteParams{TenantID: tenant, Papel: papel})
		if err != nil {
			return fmt.Errorf("travar agente: %w", err)
		}
		return f(q, a.ID)
	})
}
