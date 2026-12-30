package painel

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

const regraAtrasada = "tarefa não concluída nem arquivada com prazo antes de agora, contada uma vez mesmo com mais de um responsável"

const diasDaTarefaParada = 15 // aberta sem movimento nela nem nas subtarefas há 15 dias ou mais (specs 115, item 14a, e 116, item 23)

// pesoDaPrioridade tem só as prioritárias; o número entre as duas é da urgente sem prazo.
var pesoDaPrioridade = map[string]int{"urgente": 0, "alta": 2}

func (l *leituraDaOperacao) verAtrasadas(ctx context.Context) {
	l.tentar(ctx, leituraTarefas, func(ctx context.Context) error {
		ts, err := l.tarefas(ctx, l.pessoa)
		if err != nil {
			return err
		}
		l.juntar("tarefas atrasadas", regraAtrasada, tarefasAte(ts, l.agora, l.agora), maxItensOperacao)
		return nil
	})
}

func (l *leituraDaOperacao) verPrioritarias(ctx context.Context) {
	l.out.Vazio = "Nenhuma tarefa aberta com prioridade urgente ou alta."
	l.tentar(ctx, leituraTarefas, func(ctx context.Context) error {
		ts, err := l.tarefas(ctx, l.pessoa)
		if err != nil {
			return err
		}
		l.juntar("tarefas prioritárias", "tarefa não concluída nem arquivada com prioridade urgente ou alta, a urgente primeiro e, entre iguais, "+
			"a de prazo mais perto; quando é o prazo, e a que vem sem ele não tem prazo", prioritarias(ts, l.agora), maxItensOperacao)
		return nil
	})
}

func (l *leituraDaOperacao) verParadas(ctx context.Context) {
	l.out.Vazio = fmt.Sprintf("Nenhuma tarefa aberta parada há %d dias ou mais.", diasDaTarefaParada)
	l.tentar(ctx, leituraTarefas, func(ctx context.Context) error {
		ts, err := l.tarefas(ctx, l.pessoa)
		if err != nil {
			return err
		}
		l.juntar("tarefas paradas", fmt.Sprintf("tarefa não concluída nem arquivada, sem movimento há %d dias ou mais, a mais parada primeiro. "+
			"Movimento é comentário, mudança, anexo, item de checklist marcado ou subtarefa nova, nela ou nas subtarefas de qualquer "+
			"nível; o que a importação grava sozinha não conta", diasDaTarefaParada), paradas(ts, l.agora), maxItensOperacao)
		return nil
	})
}

// tarefas lê as abertas pela leitura das pendências do painel (spec 096); quem não é admin só lê as próprias.
func (l *leituraDaOperacao) tarefas(ctx context.Context, usuario pgtype.UUID) ([]tarefa.Aberta, error) {
	if !l.admin() {
		usuario = l.quem.UsuarioID
	}
	ts, err := tarefa.AbertasComResponsaveis(ctx, l.Banco, l.quem, usuario, l.agora)
	for i := range ts {
		ts[i].Responsaveis = l.ativos(ts[i].Responsaveis)
	}
	return ts, err
}

// tarefasAte são as com prazo antes de ate; vencida é a com prazo antes de agora, como no painel.
func tarefasAte(ts []tarefa.Aberta, agora, ate time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, t := range ts {
		if t.Prazo == nil || !t.Prazo.Before(ate) {
			continue
		}
		tipo := "vence hoje"
		if t.Prazo.Before(agora) {
			tipo = "prazo vencido"
		}
		out = append(out, itemDaTarefa(t, agora, tipo))
	}
	return out
}

func prioritarias(ts []tarefa.Aberta, agora time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, t := range ts {
		peso, ok := pesoDaPrioridade[t.Prioridade]
		if !ok {
			continue
		}
		it := itemDaTarefa(t, agora, "prioridade "+t.Prioridade)
		it.peso = peso
		switch {
		case t.Prazo == nil:
			it.peso++
		case t.Prazo.Before(agora):
			it.Motivos, it.tipos = append(it.Motivos, motivoPrazoVencido), append(it.tipos, motivoPrazoVencido)
		}
		out = append(out, it)
	}
	return out
}

// paradas conta dias de calendário em São Paulo, como o processo parado.
func paradas(ts []tarefa.Aberta, agora time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, t := range ts {
		movida := t.MovidaEm.In(fusoSP)
		dias := diasEntre(movida, agora.In(fusoSP))
		if dias < diasDaTarefaParada {
			continue
		}
		it := itemDaTarefa(t, agora, "sem movimento nela nem nas subtarefas")
		it.tipos, it.ordem = nil, t.MovidaEm
		it.Quando, it.Tempo = "desde "+movida.Format(formatoDia), fmt.Sprintf("há %d dias", dias)
		out = append(out, it)
	}
	return out
}

func itemDaTarefa(t tarefa.Aberta, agora time.Time, tipo string) ItemOperacao {
	it := ItemOperacao{Nome: t.Descricao, Cliente: t.ClienteNome, Motivos: []string{tipo}, tipos: []string{tipo},
		Link: "/tarefas?aberto=" + t.ID.String(), donos: t.Responsaveis, cliente: t.ClienteID}
	if t.Prazo != nil {
		it.ordem, it.Quando = *t.Prazo, t.Prazo.In(fusoSP).Format(formatoHora)
		if t.Prazo.Before(agora) {
			it.Tempo = atraso(agora, *t.Prazo)
		}
	}
	return it
}

// atraso conta os dias civis de São Paulo desde o vencimento.
func atraso(agora, venceu time.Time) string {
	switch n := diasEntre(venceu.In(fusoSP), agora.In(fusoSP)); n {
	case 0:
		return "venceu hoje"
	case 1:
		return "1 dia de atraso"
	default:
		return fmt.Sprintf("%d dias de atraso", n)
	}
}
