package acao

import (
	"context"
	"errors"
	"fmt"

	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// executarNaTarefa roda a ação de tarefa pelas escritas do módulo tarefa (spec 055-E2); o alvo que não vale mais
// deixa a ação pulada com o motivo, sem gastar a tentativa do motor.
func (e *Executor) executarNaTarefa(ctx context.Context, c Contexto, a Config) (Resultado, error) {
	err := e.escreverNaTarefa(ctx, c, a)
	if motivo := motivoDaTarefa(err); motivo != "" {
		return Resultado{Status: Pulada, Motivo: motivo}, nil
	}
	if err != nil {
		return Resultado{}, fmt.Errorf("ação %s: %w", a.Tipo, err)
	}
	return Resultado{Status: Sucesso}, nil
}

func (e *Executor) escreverNaTarefa(ctx context.Context, c Contexto, a Config) error {
	t, id := c.TenantID, c.TarefaID
	switch a.Tipo {
	case MudarStatus:
		return tarefa.MudarStatusPelaAutomacao(ctx, e.pool, t, id, a.StatusID)
	case DefinirResponsavel:
		return tarefa.DefinirResponsaveisPelaAutomacao(ctx, e.pool, t, id, a.Modo, a.UsuarioIDs)
	case DefinirPrioridade:
		return tarefa.DefinirPrioridadePelaAutomacao(ctx, e.pool, t, id, a.Prioridade)
	case Comentar:
		return tarefa.ComentarPelaAutomacao(ctx, e.pool, t, id, c.RegraNome, a.Texto)
	case MoverLista:
		return tarefa.MoverListaPelaAutomacao(ctx, e.pool, t, id, a.ListaID)
	case MandarParaSprintAtual:
		return tarefa.MandarParaSprintAtualPelaAutomacao(ctx, e.pool, t, id, a.PastaID)
	}
	return tarefa.MarcarTagPelaAutomacao(ctx, e.pool, t, id, a.TagID, a.Tipo == PorTag)
}

// motivoDaTarefa traduz o erro da escrita em motivo de ação pulada; vazio é sucesso ou falha de infraestrutura.
func motivoDaTarefa(err error) string {
	_, regra := errors.AsType[*tarefa.ErrRegraClickNM](err)
	_, vinculo := errors.AsType[*tarefa.ErrVinculo](err)
	switch {
	case err == nil:
		return ""
	case errors.Is(err, tarefa.ErrNaoEncontrada):
		return MotivoSemTarefa
	case errors.Is(err, tarefa.ErrStatusForaDaLista):
		return MotivoStatusForaDaLista
	case errors.Is(err, tarefa.ErrForaDaEquipe):
		return MotivoForaDaEquipe
	case errors.Is(err, tarefa.ErrNoNaoEncontrado):
		return MotivoListaSumiu
	case errors.Is(err, tarefa.ErrSemSprintAtual):
		return MotivoSemSprintAtual
	case errors.Is(err, tarefa.ErrTagForaDoEspaco):
		return MotivoTagForaDoEspaco
	case regra || vinculo:
		return MotivoTarefaRecusou
	}
	return ""
}
