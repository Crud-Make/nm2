package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// Arquivar tira o criado da escolha e o desliga; as conversas dele voltam ao Atendimento geral; nada é apagado (cenário 6).
func (m *Modulo) Arquivar(ctx context.Context, tenant pgtype.UUID, chave string) (Agente, error) {
	var id pgtype.UUID
	var soltas int64
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		k, err := criadoParaEscrever(ctx, tx, tenant, chave)
		if err != nil {
			return err
		}
		id, err = db.New(tx).ArquivarAgente(ctx, db.ArquivarAgenteParams{TenantID: tenant, ID: k.ID})
		if errors.Is(err, pgx.ErrNoRows) { // outro arquivou entre a leitura e o comando
			return ErrAgenteNaoExiste
		}
		if err != nil {
			return fmt.Errorf("arquivar agente: %w", err)
		}
		soltas, err = conversa.SoltarConversasDoAgente(ctx, tx, tenant, id)
		return err
	})
	if err != nil {
		return Agente{}, err
	}
	slog.InfoContext(ctx, "agente: arquivado", "tenant_id", tenant.String(), "agente_id", id.String(), "conversas_soltas", soltas)
	return m.Ler(ctx, tenant, id)
}
