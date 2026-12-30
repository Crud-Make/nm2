package painel

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

const reunioesCortadas = "reuniões além das 50 primeiras do dia"

func (l *leituraDaOperacao) verHoje(ctx context.Context) {
	amanha := l.hoje.AddDate(0, 0, 1)
	p := l.lerPrazosEAudiencias(ctx, 0, 0)
	prazos := make([]ItemOperacao, len(p.prazos))
	for i, pz := range p.prazos {
		prazos[i] = itemDoPrazo(pz, p.donos, l.hoje)
		if prazos[i].tipos[0] == motivoPrazoPerto {
			prazos[i].tipos[0] = "vence hoje"
		}
	}
	l.juntar("prazos de processo", "prazo não cumprido com data limite hoje ou antes", prazos, maxItensPorParte, leituraPrazos, leituraResponsaveis)
	audiencias := make([]ItemOperacao, len(p.audiencias))
	for i, a := range p.audiencias {
		audiencias[i] = itemDaAudiencia(a, p.donos)
		audiencias[i].tipos = nil
	}
	l.juntar("audiências de hoje", "audiência agendada para hoje", audiencias, maxItensPorParte, leituraAudiencias, leituraResponsaveis)
	l.semDonos = false // daqui em diante o responsável vem na própria leitura

	var tarefas []ItemOperacao
	comPrazo := map[string]bool{}
	l.tentar(ctx, leituraTarefas, func(ctx context.Context) error {
		ts, err := l.tarefas(ctx, l.pessoa)
		tarefas = tarefasAte(ts, l.agora, amanha)
		for _, it := range tarefas {
			comPrazo[it.Link] = true
		}
		return err
	})
	eventos, reunioes := l.eventosDeHoje(ctx)
	for _, it := range eventos {
		if !comPrazo[it.Link] {
			tarefas = append(tarefas, it)
		}
	}
	reunioes = append(reunioes, l.reunioesDeHoje(ctx)...)
	l.juntar("tarefas", "tarefa não concluída com prazo hoje ou vencido, ou marcada na agenda para hoje", tarefas, maxItensPorParte, leituraTarefas, leituraAgenda)
	l.juntar("reuniões de hoje", "reunião marcada pela conversa ou na agenda, com início hoje", reunioes, maxItensPorParte, leituraAgenda, leituraReunioes, reunioesCortadas)
	l.verRetornos(ctx)
}

// eventosDeHoje são as tarefas com início hoje na agenda, as reuniões à parte; a de espaço privado sem acesso não vem.
func (l *leituraDaOperacao) eventosDeHoje(ctx context.Context) (eventos, reunioes []ItemOperacao) {
	l.tentar(ctx, leituraAgenda, func(ctx context.Context) error {
		f := tarefa.Filtros{De: instante(l.hoje), Ate: instante(l.hoje.AddDate(0, 0, 1))}
		lidas := int64(0)
		for pagina := int32(1); ; pagina++ {
			pg, err := tarefa.Listar(ctx, l.Banco, l.quem, f, pagina)
			if err != nil {
				return err
			}
			clientes := make([]pgtype.UUID, len(pg.Itens))
			for i, t := range pg.Itens {
				clientes[i] = idDe(t.ClienteID)
			}
			nomes, err := controladoria.NomesDeClientes(ctx, l.Banco, l.quem.TenantID, clientes)
			if err != nil {
				return err
			}
			for i, t := range pg.Itens {
				if t.ConcluidaEm != nil || t.ArquivadaEm != nil {
					continue
				}
				if it := itemDoEvento(t, nomes[clientes[i]]); t.Tipo == "reuniao" {
					reunioes = append(reunioes, it)
				} else {
					eventos = append(eventos, it)
				}
			}
			if lidas += int64(len(pg.Itens)); len(pg.Itens) == 0 || lidas >= pg.Total {
				return nil
			}
		}
	})
	return eventos, reunioes
}

func itemDoEvento(t tarefa.Tarefa, cliente string) ItemOperacao {
	it := ItemOperacao{Nome: t.Descricao, Cliente: cliente, Motivos: []string{"marcada para hoje"}, tipos: []string{"marcada para hoje"},
		Link: "/tarefas?aberto=" + t.ID, cliente: idDe(t.ClienteID)}
	if t.Inicio != nil {
		it.ordem, it.Quando = *t.Inicio, t.Inicio.In(fusoSP).Format(formatoHora)
	}
	if t.Responsavel != nil {
		it.donos = append(it.donos, idDe(t.Responsavel.ID))
	}
	for _, r := range t.Responsaveis {
		it.donos = append(it.donos, idDe(r.ID))
	}
	return it
}

func (l *leituraDaOperacao) reunioesDeHoje(ctx context.Context) (out []ItemOperacao) {
	l.tentar(ctx, leituraReunioes, func(ctx context.Context) error {
		rs, err := l.Reunioes(ctx, l.quem.TenantID, l.hoje, l.hoje.AddDate(0, 0, 1))
		for _, r := range rs {
			out = append(out, ItemOperacao{Nome: "Reunião com " + r.Cliente, Cliente: r.Cliente, Motivos: []string{"reunião hoje"},
				tipos: []string{"reunião hoje"}, Quando: r.Inicio.In(fusoSP).Format(formatoHora), ordem: r.Inicio,
				Link: "/caixa?aba=todas&conversa=" + r.ConversaID.String(), donos: []pgtype.UUID{r.Responsavel}})
		}
		if len(rs) == agenda.MaxReunioesDoPeriodo {
			l.out.NaoResponderam = append(l.out.NaoResponderam, reunioesCortadas)
		}
		return err
	})
	return out
}

func (l *leituraDaOperacao) verRetornos(ctx context.Context) {
	l.tentar(ctx, "retornos", func(ctx context.Context) error {
		es, err := l.Retornos(ctx, l.quem.TenantID, l.hoje.AddDate(0, 0, 1))
		if err != nil {
			return err
		}
		itens := make([]ItemOperacao, len(es))
		for i, e := range es {
			it := itemDaEspera(e)
			it.Quando, it.Motivos, it.tipos = e.Quando.In(fusoSP).Format(formatoHora), []string{"retorno prometido para hoje"}, []string{"para hoje"}
			if e.Quando.Before(l.agora) {
				it.Motivos, it.tipos, it.Tempo = []string{"retorno prometido e ainda não feito"}, []string{"vencido"}, haQuanto(l.agora, e.Quando)
			}
			itens[i] = it
		}
		l.juntar("retornos a clientes", "retorno prometido, não feito nem cancelado, com hora até o fim de hoje", itens, maxItensPorParte)
		return nil
	})
}
