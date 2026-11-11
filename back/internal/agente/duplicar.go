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

// prefixoCopia nomeia a cópia (spec 029, cenário 5).
const prefixoCopia = "Cópia de "

// CopiarMaterial liga ao agente novo as fontes de conhecimento do de origem, na transação do duplicar (módulo conhecimento).
type CopiarMaterial func(ctx context.Context, tx pgx.Tx, tenant, de, para pgtype.UUID) error

// Duplicar copia instruções publicadas, palavras, cadastro, números e material; nasce desligado (cenário 5).
func (m *Modulo) Duplicar(ctx context.Context, tenant pgtype.UUID, chave string) (Agente, error) {
	var id pgtype.UUID
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.TravarCriados(ctx, tenant); err != nil {
			return fmt.Errorf("travar criados: %w", err)
		}
		origem, err := criadoParaEscrever(ctx, tx, tenant, chave)
		if err != nil {
			return err
		}
		if err := travarCriado(ctx, q, tenant, origem.ID); err != nil {
			return err
		}
		id, err = q.DuplicarAgente(ctx, db.DuplicarAgenteParams{TenantID: tenant, ID: origem.ID,
			Nome: nomeDaCopia(origem.Nome), MaxCriados: maxCriados})
		if errors.Is(err, pgx.ErrNoRows) { // a origem está travada e ativa: sobra o limite
			return ErrLimiteDeAgentes
		}
		if err != nil {
			return fmt.Errorf("duplicar agente: %w", nomeEmUso(err))
		}
		if err := m.copiarMaterial(ctx, tx, tenant, origem.ID, id); err != nil {
			return fmt.Errorf("copiar material: %w", err)
		}
		return nil
	})
	if err != nil {
		return Agente{}, err
	}
	slog.InfoContext(ctx, "agente: duplicado", "tenant_id", tenant.String(), "agente_id", id.String())
	return m.Ler(ctx, tenant, id)
}

// nomeDaCopia corta o fim do nome para caber nos 60 caracteres do cadastro.
func nomeDaCopia(nome string) string {
	r := []rune(prefixoCopia + nome)
	if len(r) > maxNomeAgente {
		r = r[:maxNomeAgente]
	}
	return string(r)
}
