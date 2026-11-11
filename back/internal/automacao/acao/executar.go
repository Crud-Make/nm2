package acao

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// Executar roda uma ação; erro devolvido é falha de infraestrutura (o motor tenta de novo).
// Cada ação usa a própria transação curta; a chamada à Meta acontece fora de qualquer transação.
func (e *Executor) Executar(ctx context.Context, c Contexto, a Config) (Resultado, error) {
	if motivo := motivoDoAlvo(c, a.Tipo); motivo != "" {
		return Resultado{Status: Pulada, Motivo: motivo}, nil
	}
	var r Resultado
	var err error
	switch a.Tipo {
	case MandarMensagem:
		return e.mandarMensagem(ctx, c, a)
	case PorEtiqueta:
		r, err = e.emTransacao(ctx, func(tx pgx.Tx) (Resultado, error) { return porEtiqueta(ctx, tx, c, a.Etiquetas) })
	case DeixarNota:
		r, err = e.emTransacao(ctx, func(tx pgx.Tx) (Resultado, error) { return deixarNota(ctx, tx, c, a.Nota) })
	case PassarHumano:
		r, err = e.emTransacao(ctx, func(tx pgx.Tx) (Resultado, error) { return passarHumano(ctx, tx, c, a.Motivo) })
	case AvisarSistema:
		r, err = e.emTransacao(ctx, func(tx pgx.Tx) (Resultado, error) { return avisarSistema(ctx, tx, c, a) })
	case MudarStatus, DefinirResponsavel, DefinirPrioridade, Comentar, MoverLista, PorTag, TirarTag, MandarParaSprintAtual:
		return e.executarNaTarefa(ctx, c, a)
	case Triar:
		return e.triar(ctx, c, a)
	default:
		return Resultado{Status: Falhou, Motivo: MotivoTipoDesconhecido}, nil
	}
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return Resultado{Status: Pulada, Motivo: MotivoSemConversa}, nil
	}
	return r, err
}

func (e *Executor) emTransacao(ctx context.Context, f func(pgx.Tx) (Resultado, error)) (Resultado, error) {
	var r Resultado
	err := pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) (err error) {
		r, err = f(tx)
		return err
	})
	return r, err
}

// porEtiqueta mescla as etiquetas da regra com as da conversa, sem duplicar.
func porEtiqueta(ctx context.Context, tx pgx.Tx, c Contexto, novas []string) (Resultado, error) {
	atual, err := conversa.VerConversa(ctx, tx, c.TenantID, c.ConversaID)
	if err != nil {
		return Resultado{}, err
	}
	todas := atual.Etiquetas
	for _, n := range novas {
		n = strings.TrimSpace(n)
		if !slices.ContainsFunc(todas, func(t string) bool { return strings.EqualFold(t, n) }) {
			todas = append(todas, n)
		}
	}
	_, err = conversa.DefinirEtiquetas(ctx, tx, c.TenantID, c.ConversaID, todas)
	if errors.Is(err, conversa.ErrEtiquetasInvalidas) {
		return Resultado{Status: Falhou, Motivo: MotivoEtiquetasDemais}, nil
	}
	if err != nil {
		return Resultado{}, fmt.Errorf("pôr etiqueta: %w", err)
	}
	return Resultado{Status: Sucesso}, nil
}

// deixarNota grava a nota interna com a regra como origem.
func deixarNota(ctx context.Context, tx pgx.Tx, c Contexto, nota string) (Resultado, error) {
	if err := conversa.CriarNotaDoSistema(ctx, tx, c.TenantID, c.ConversaID, "Automação: "+c.RegraNome, nota); err != nil {
		return Resultado{}, fmt.Errorf("deixar nota: %w", err)
	}
	return Resultado{Status: Sucesso}, nil
}

// passarHumano põe a conversa em "Precisa de você" com o motivo da regra.
func passarHumano(ctx context.Context, tx pgx.Tx, c Contexto, motivo string) (Resultado, error) {
	passou, err := conversa.PassarAoHumano(ctx, tx, c.TenantID, c.ConversaID, motivo)
	if err != nil {
		return Resultado{}, err
	}
	if !passou {
		return Resultado{Status: Pulada, Motivo: MotivoJaComHumano}, nil
	}
	return Resultado{Status: Sucesso}, nil
}

// avisarSistema entrega ao destino da regra só ids públicos (spec 017, item 8); a execução identifica o fato.
func avisarSistema(ctx context.Context, tx pgx.Tx, c Contexto, a Config) (Resultado, error) {
	f := webhook.Fato{Chave: c.ExecucaoID.String(), Dados: dadosDoAviso(c)}
	err := webhook.EmitirParaDestino(ctx, tx, c.TenantID, a.DestinoID, webhook.AutomacaoAcionada, f)
	switch {
	case errors.Is(err, webhook.ErrNaoEncontrado):
		return Resultado{Status: Pulada, Motivo: MotivoDestinoApagado}, nil
	case errors.Is(err, webhook.ErrDestinoPausado):
		return Resultado{Status: Pulada, Motivo: MotivoDestinoPausado}, nil
	case err != nil:
		return Resultado{}, err
	}
	return Resultado{Status: Sucesso}, nil
}

// dadosDoAviso leva o id do alvo: conversaId na regra de conversa (o corpo de antes da spec 055), tarefaId na de tarefa.
func dadosDoAviso(c Contexto) map[string]any {
	dados := map[string]any{"regraId": c.RegraID.String(), "regraNome": c.RegraNome}
	if c.alvo() == gatilho.AlvoTarefa {
		dados["tarefaId"] = c.TarefaID.String()
		return dados
	}
	dados["conversaId"] = c.ConversaID.String()
	return dados
}
