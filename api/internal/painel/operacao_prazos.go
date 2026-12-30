package painel

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/periodo"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

const (
	motivoAVencer      = "a vencer"
	aVencerPrimeiro    = "; o que ainda vai vencer vem primeiro, do mais próximo ao mais distante, e depois o vencido"
	semLimiteNaPratica = 100 // anos
	soAsProprias       = "só as de quem perguntou: "
	propriasESemDono   = "só as de quem perguntou e as sem responsável: "
)

// verPrazos junta o que vence no período, de uma pessoa ou do escritório: prazo de processo, tarefa e audiência; com período pedido, também a
// agenda dele (spec 116).
func verPrazos(ctx context.Context, l *leituraDaOperacao) {
	l.out.Vazio = "Nenhum prazo de processo nem audiência neste período."
	l.out.Janela = l.periodo.String()
	if l.periodo.De.IsZero() {
		l.out.Janela += ", com o que já venceu"
	}
	l.out.Janela += "; audiência só de agora em diante"
	lerPastas(ctx, l)
	donos := l.lerDonos(ctx)
	var prazos []ItemOperacao
	l.tentar(ctx, leituraPrazos, func(ctx context.Context) error {
		ps, _, err := processo.PrazosEmAbertoAte(ctx, l.Banco, l.quem.TenantID, l.agora.AddDate(semLimiteNaPratica, 0, 0))
		prazos = prazosDoPeriodo(ps, donos, l.hoje, l.periodo)
		dizerFimDeSemana(l, prazosDoPeriodo(ps, donos, l.hoje, l.periodo.FimDeSemanaDepois()))
		return err
	})
	l.juntar("prazos de processo", "prazo não cumprido com data limite no período"+aVencerPrimeiro,
		prazos, maxItensPorParte, leituraPrazos, leituraResponsaveis)
	comPrazo := verTarefasComPrazo(ctx, l)
	l.juntar("audiências", "audiência agendada no período, só de agora em diante, da mais próxima para a mais distante",
		lerAudiencias(ctx, l, donos), maxItensPorParte, leituraAudiencias, leituraResponsaveis)
	if !l.periodo.Vazio() {
		verAgenda(ctx, l, comPrazo)
	}
}

// dizerFimDeSemana avisa do prazo que vence logo depois do período que parou na sexta ou no sábado: quem pede a semana conta com ele.
func dizerFimDeSemana(l *leituraDaOperacao, itens []ItemOperacao) {
	itens = slices.DeleteFunc(itens, func(it ItemOperacao) bool {
		return !doTermo(l, it) || l.pessoa.Valid && !slices.Contains(it.donos, l.pessoa) || l.soSemDono && len(l.ativos(it.donos)) > 0
	})
	if len(itens) > 0 {
		l.out.Janela += "; " + periodo.AvisoDoFimDeSemana(len(itens))
	}
}

// verAgenda traz do período o que o "hoje" também traz: a tarefa marcada, a reunião e o retorno prometido. Quem não é da administração só vê o
// seu, como lá, e o de um colega não sai.
func verAgenda(ctx context.Context, l *leituraDaOperacao, comPrazo []ItemOperacao) {
	soDe, pessoa, semDonos := "", l.pessoa, l.semDonos
	if deColega(l) {
		if l.pessoa.Valid {
			return
		}
		soDe, l.pessoa = soAsProprias, l.quem.UsuarioID
	}
	l.semDonos = false
	defer func() { l.pessoa, l.semDonos = pessoa, semDonos }()
	l.out.Vazio = "Nenhum prazo de processo, tarefa, audiência, reunião nem retorno a cliente neste período."
	retornos := l.periodo
	if retornos.Fim.IsZero() {
		retornos.Fim = l.hoje.AddDate(semLimiteNaPratica, 0, 0)
	}
	marcados := retornos
	if marcados.De.IsZero() {
		marcados.De = l.hoje
		l.out.Janela += "; agenda e reunião só de hoje em diante"
	}
	eventos, reunioes := l.eventosDaAgenda(ctx, marcados)
	l.juntar("tarefas na agenda", soDe+"tarefa não concluída com início no período; a que vence nele está em tarefas com prazo",
		semRepetir(eventos, comPrazo), maxItensPorParte, leituraAgenda)
	l.juntar("reuniões", soDe+"reunião marcada pela conversa ou na agenda, com início no período",
		append(reunioes, l.reunioesMarcadas(ctx, marcados)...), maxItensPorParte, leituraAgenda, leituraReunioes, reunioesCortadas)
	l.verRetornos(ctx, retornos, soDe+"retorno prometido, não feito nem cancelado, com hora no período")
}

// verTarefasComPrazo lê também as de todos na visão de uma pessoa, para contar as que não são de ninguém.
func verTarefasComPrazo(ctx context.Context, l *leituraDaOperacao) (itens []ItemOperacao) {
	regra, sai := regraDasTarefas(l, "tarefa não concluída nem arquivada com prazo no período"+aVencerPrimeiro)
	if !sai {
		return nil
	}
	l.out.Vazio = "Nenhum prazo de processo, tarefa com prazo nem audiência neste período."
	semDonos := l.semDonos
	l.semDonos = false // a tarefa traz os próprios responsáveis; a audiência, que vem depois, não
	l.tentar(ctx, leituraTarefas, func(ctx context.Context) error {
		ts, err := l.tarefas(ctx)
		if err == nil {
			itens = tarefasDoPeriodo(ts, l.agora, l.periodo)
			l.juntar("tarefas com prazo", regra, itens, maxItensPorParte)
		}
		return err
	})
	l.semDonos = semDonos
	return itens
}

// deColega diz que há tarefa que quem pergunta não vê: a dos colegas é só da administração (spec 097).
func deColega(l *leituraDaOperacao) bool { return !l.admin() && l.pessoa != l.quem.UsuarioID }

// regraDasTarefas avisa na visão que faltam as dos colegas. sai é falso para quem pede a de um colega: viria só a que ele
// divide com quem pergunta, como se fosse tudo.
func regraDasTarefas(l *leituraDaOperacao, regra string) (_ string, sai bool) {
	if l.soSemDono || !deColega(l) {
		return regra, true
	}
	oQue := "as tarefas"
	if !l.periodo.Vazio() {
		oQue = "as tarefas e a agenda"
	}
	l.out.Visao += ", menos " + oQue + " dos colegas, que só a administração vê"
	return propriasESemDono + regra, !l.pessoa.Valid
}

func prazosDoPeriodo(ps []processo.PrazoAte, donos map[pgtype.UUID][]pgtype.UUID, hoje time.Time, dias periodo.Dias) (out []ItemOperacao) {
	for _, pz := range ps {
		if !dias.TemDia(pz.DataLimite) {
			continue
		}
		it := itemDoPrazo(pz, donos, hoje)
		if it.tipos[0] == motivoPrazoVencido {
			it.peso = 1
		} else {
			it.tipos[0] = motivoAVencer
		}
		out = append(out, it)
	}
	return out
}

func tarefasDoPeriodo(ts []tarefa.Aberta, agora time.Time, dias periodo.Dias) (out []ItemOperacao) {
	for _, t := range ts {
		if t.Prazo == nil || !dias.Tem(*t.Prazo) {
			continue
		}
		it := itemDaTarefa(t, agora, motivoAVencer)
		if t.Prazo.Before(agora) {
			it = itemDaTarefa(t, agora, motivoPrazoVencido)
			it.peso = 1
		}
		out = append(out, it)
	}
	return out
}

// lerAudiencias lê as agendadas do período; a que já passou não entra nem quando o período começa antes de agora.
func lerAudiencias(ctx context.Context, l *leituraDaOperacao, donos map[pgtype.UUID][]pgtype.UUID) (itens []ItemOperacao) {
	de, ate := l.agora, l.periodo.Fim
	if l.periodo.De.After(de) {
		de = l.periodo.De
	}
	if ate.IsZero() {
		ate = l.agora.AddDate(semLimiteNaPratica, 0, 0)
	}
	l.tentar(ctx, leituraAudiencias, func(ctx context.Context) error {
		as, err := audiencia.AgendadasEntre(ctx, l.Banco, l.quem.TenantID, de, ate)
		for _, a := range as {
			it := itemDaAudiencia(a, donos)
			it.tipos = nil
			itens = append(itens, it)
		}
		return err
	})
	return itens
}
