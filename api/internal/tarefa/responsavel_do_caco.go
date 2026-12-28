package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// TrocarResponsavelDoCaco põe novo como único responsável e devolve o principal anterior (spec 084, Desfazer). Não olha
// quem pede: a ferramenta do chat chama ConferirVisivel antes; o Desfazer não tem pessoa. novo zero deixa a tarefa sem responsável (é o Desfazer de quem não tinha).
func TrocarResponsavelDoCaco(ctx context.Context, b Transacional, tenant, id, novo pgtype.UUID) (pgtype.UUID, error) {
	var anterior pgtype.UUID
	err := b.QueryRow(ctx, `SELECT responsavel_id FROM tarefas WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&anterior)
	if errors.Is(err, pgx.ErrNoRows) {
		return anterior, ErrNaoEncontrada
	}
	if err != nil {
		return anterior, fmt.Errorf("responsável da tarefa: %w", err)
	}
	ids := []pgtype.UUID{}
	if novo.Valid {
		ids = append(ids, novo)
	}
	return anterior, DefinirResponsaveisPelaAutomacao(ctx, b, tenant, id, ModoSubstituir, ids)
}

// ApagarDoPrazo apaga a tarefa que o assinante criou para o prazo (chave prazo:<id>), no Desfazer do prazo do Caco.
func ApagarDoPrazo(ctx context.Context, b Banco, tenant, prazo pgtype.UUID) error {
	var id pgtype.UUID
	err := b.QueryRow(ctx, `SELECT id FROM tarefas WHERE tenant_id = $1 AND chave_origem = $2`, tenant, ChavePrazo(prazo)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("tarefa do prazo: %w", err)
	}
	if err := Apagar(ctx, b, sessao.Identidade{TenantID: tenant}, id); err != nil && !errors.Is(err, ErrNaoEncontrada) {
		return err
	}
	return nil
}
