package acao

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// maxDiasUteis é o teto do prazoDiasUteis do triar (spec 055-L1).
const maxDiasUteis = 60

var criterios = []string{tarefa.CriterioMenosCarga, tarefa.CriterioRodizio}

// triar preenche o que está vazio na tarefa pela regra escrita (spec 055-L1); o rodízio continua de quem a execução
// anterior da mesma regra escolheu.
func (e *Executor) triar(ctx context.Context, c Contexto, a Config) (Resultado, error) {
	tr := tarefa.Triagem{Candidatos: a.Candidatos, Criterio: a.Criterio, Prioridade: a.Prioridade,
		Hoje: time.Now().In(tarefa.FusoSP)}
	if a.PrazoDiasUteis != nil {
		tr.PrazoDiasUteis = *a.PrazoDiasUteis
	}
	if a.Criterio == tarefa.CriterioRodizio {
		ultimo, err := db.New(e.pool).UltimoEscolhidoDaRegra(ctx, db.UltimoEscolhidoDaRegraParams{
			TenantID: c.TenantID, RegraID: c.RegraID, ExecucaoID: c.ExecucaoID})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Resultado{}, fmt.Errorf("último escolhido da regra: %w", err)
		}
		tr.Ultimo = ultimo
	}
	escolhido, err := tarefa.TriarPelaAutomacao(ctx, e.pool, c.TenantID, c.TarefaID, tr)
	if errors.Is(err, tarefa.ErrSemCandidato) {
		return Resultado{Status: Pulada, Motivo: MotivoSemCandidato}, nil
	}
	if motivo := motivoDaTarefa(err); motivo != "" {
		return Resultado{Status: Pulada, Motivo: motivo}, nil
	}
	if err != nil {
		return Resultado{}, fmt.Errorf("ação %s: %w", a.Tipo, err)
	}
	return Resultado{Status: Sucesso, Escolhido: escolhido}, nil
}

// validarTriagem confere ao salvar: 1 a 20 candidatos distintos e ativos neste escritório, o critério, e a prioridade
// e o prazo quando vêm.
func (e *Executor) validarTriagem(ctx context.Context, tenantID pgtype.UUID, a Config) error {
	n := len(a.Candidatos)
	unicos := slices.Compact(slices.SortedFunc(slices.Values(a.Candidatos), compararUUID))
	if n == 0 || n > maxResponsaveis || len(unicos) != n || slices.Contains(unicos, pgtype.UUID{}) {
		return &ErrInvalida{"candidatos", "escolha de 1 a 20 pessoas"}
	}
	if !slices.Contains(criterios, a.Criterio) {
		return &ErrInvalida{"criterio", "escolha menos carga ou rodízio"}
	}
	if a.Prioridade != "" && !slices.Contains(prioridades, a.Prioridade) {
		return &ErrInvalida{"prioridade", "escolha a prioridade"}
	}
	if p := a.PrazoDiasUteis; p != nil && (*p < 1 || *p > maxDiasUteis) {
		return &ErrInvalida{"prazoDiasUteis", "escolha de 1 a 60 dias úteis"}
	}
	fora, err := tarefa.ForaDaEquipe(ctx, e.pool, tenantID, a.Candidatos)
	if err != nil {
		return err
	}
	if len(fora) > 0 {
		return &ErrInvalida{"candidatos", "pessoa não encontrada na equipe"}
	}
	return nil
}
