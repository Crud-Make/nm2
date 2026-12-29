package painel

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

const regraAtrasada = "tarefa não concluída nem arquivada com prazo antes de agora, contada uma vez mesmo com mais de um responsável"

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

func itemDaTarefa(t tarefa.Aberta, agora time.Time, tipo string) ItemOperacao {
	it := ItemOperacao{Nome: t.Descricao, Cliente: t.ClienteNome, Motivos: []string{tipo}, tipos: []string{tipo},
		Link: "/tarefas?aberto=" + t.ID.String(), donos: t.Responsaveis}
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
