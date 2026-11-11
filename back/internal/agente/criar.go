package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// indiceNomeUnico é o único de nome entre os criados ativos (migration 0066).
const indiceNomeUnico = "uq_agentes_nome"

// Criar cria o agente desligado, com a versão 1 publicada das instruções do nicho; até 20 ativos (cenários 1 e 8).
func (m *Modulo) Criar(ctx context.Context, tenant pgtype.UUID, c Cadastro) (Agente, error) {
	c, err := c.validado()
	if err != nil {
		return Agente{}, err
	}
	var id pgtype.UUID
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.TravarCriados(ctx, tenant); err != nil {
			return fmt.Errorf("travar criados: %w", err)
		}
		id, err = q.CriarAgente(ctx, db.CriarAgenteParams{TenantID: tenant, Nome: c.Nome, Assunto: c.Assunto,
			Exemplos: c.Exemplos, Instrucoes: m.nicho.Criado, PalavrasPassagem: []string{}, MaxCriados: maxCriados})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLimiteDeAgentes
		}
		if err != nil {
			return fmt.Errorf("criar agente: %w", nomeEmUso(err))
		}
		return nil
	})
	if err != nil {
		return Agente{}, err
	}
	slog.InfoContext(ctx, "agente: criado", "tenant_id", tenant.String(), "agente_id", id.String())
	return m.Ler(ctx, tenant, id)
}
