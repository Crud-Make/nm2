package automacao

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
)

// resultadoDe é o resultado verdadeiro (item 14): sucesso só se todas tiveram sucesso; misto é parcial.
func resultadoDe(acoes []AcaoExecutada) string {
	tem := func(status string) bool {
		return slices.ContainsFunc(acoes, func(a AcaoExecutada) bool { return a.Status == status })
	}
	todas := func(status string) bool {
		return !slices.ContainsFunc(acoes, func(a AcaoExecutada) bool { return a.Status != status })
	}
	switch {
	case tem(statusAguardando):
		return resultadoAguardando
	case todas(acao.Sucesso):
		return acao.Sucesso
	case todas(acao.Pulada):
		return acao.Pulada
	case tem(acao.Sucesso):
		return resultadoParcial
	}
	return acao.Falhou
}

// salvar grava o desfecho; ate não zero é a execução aguardando o horário.
func (m *Modulo) salvar(ctx context.Context, tenantID, id pgtype.UUID, acoes []AcaoExecutada, ate time.Time) error {
	resultado := resultadoDe(acoes)
	if err := m.atualizar(ctx, tenantID, id, resultado, acoes, ate); err != nil {
		return err
	}
	if resultado == resultadoAguardando {
		return nil
	}
	slog.InfoContext(ctx, "automacao.execucao_concluida", "tenant_id", tenantID.String(), "execucao_id", id.String(), "resultado", resultado)
	return nil
}

// salvarProgresso guarda as ações já feitas sem concluir a execução.
func (m *Modulo) salvarProgresso(ctx context.Context, tenantID, id pgtype.UUID, feitas []AcaoExecutada) error {
	return m.atualizar(ctx, tenantID, id, resultadoEmAndamento, feitas, time.Time{})
}

func (m *Modulo) atualizar(ctx context.Context, tenantID, id pgtype.UUID, resultado string, acoes []AcaoExecutada, ate time.Time) error {
	if acoes == nil {
		acoes = []AcaoExecutada{}
	}
	corpo, err := json.Marshal(acoes)
	if err != nil {
		return fmt.Errorf("gravar ações da execução: %w", err)
	}
	_, err = db.New(m.pool).AtualizarExecucao(ctx, db.AtualizarExecucaoParams{
		Resultado: resultado, Acoes: corpo, AguardarAte: pgtype.Timestamptz{Time: ate, Valid: !ate.IsZero()},
		TenantID: tenantID, ID: id,
	})
	if err != nil {
		return fmt.Errorf("gravar execução: %w", err)
	}
	return nil
}
