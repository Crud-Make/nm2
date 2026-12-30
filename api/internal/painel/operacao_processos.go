package painel

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Limites da atenção e dos riscos (spec 110).
const (
	diasDoPrazoPerto     = 1  // próximas 48 h: hoje ou amanhã, o cartão dos prazos da tela
	diasDaAudienciaPerto = 7  // de hoje até o sétimo dia
	diasDoProcessoParado = 30 // ativo sem movimentação há 30 dias ou mais, como o painel e o Bom dia
)

const (
	motivoPrazoVencido   = "prazo vencido"
	motivoPrazoPerto     = "prazo nas próximas 48 h"
	motivoAudiencia      = "audiência nos próximos 7 dias"
	motivoParado         = "parado há 30 dias ou mais"
	motivoSemResponsavel = "sem responsável"
)

// processosLidos é o que atenção, hoje e riscos leem dos processos; o que falhou fica vazio e já foi dito.
type processosLidos struct {
	prazos     []processo.PrazoAte
	ativos     []processo.Processo
	audiencias []audiencia.Audiencia
	donos      map[pgtype.UUID][]pgtype.UUID
}

func (l *leituraDaOperacao) verProcessos(ctx context.Context) {
	p := l.lerPrazosEAudiencias(ctx, diasDoPrazoPerto, diasDaAudienciaPerto)
	p.ativos = l.lerAtivos(ctx)
	l.juntar("processos que precisam de atenção",
		"prazo vencido, hoje ou amanhã; audiência agendada em até 7 dias; ativo parado há 30 dias ou mais; ativo sem advogado, "+
			"estagiário nem responsável da caixa. Cada processo aparece uma vez, com todos os motivos",
		processosEmAtencao(p, l.hoje, !l.semDonos), maxItensOperacao, leituraPrazos, leituraAudiencias, leituraResponsaveis, leituraAtivos)
}

// lerPrazosEAudiencias lê os prazos em aberto até hoje mais diasPrazo, as audiências de hoje até o fim do dia
// diasAudiencia e os responsáveis.
func (l *leituraDaOperacao) lerPrazosEAudiencias(ctx context.Context, diasPrazo, diasAudiencia int) (p processosLidos) {
	t := l.quem.TenantID
	l.out.Janela = fmt.Sprintf("prazo de processo só até %s e audiência só até %s; o que vem depois não foi lido",
		l.hoje.AddDate(0, 0, diasPrazo).Format(formatoDia), l.hoje.AddDate(0, 0, diasAudiencia).Format(formatoDia))
	lerPastas(ctx, l)
	l.tentar(ctx, leituraPrazos, func(ctx context.Context) error {
		prazos, depois, err := processo.PrazosEmAbertoAte(ctx, l.Banco, t, l.hoje.AddDate(0, 0, diasPrazo))
		if p.prazos = prazos; depois != nil && doTermo(l, itemDoPrazo(*depois, nil, l.hoje)) {
			l.out.Janela += fmt.Sprintf(", fora o próximo prazo de processo: vence em %s (em %d dias), no processo %s",
				depois.DataLimite.Format(formatoDia), diasEntre(l.hoje, depois.DataLimite), depois.Numero)
		}
		return err
	})
	l.tentar(ctx, leituraAudiencias, func(ctx context.Context) (err error) {
		p.audiencias, err = audiencia.AgendadasEntre(ctx, l.Banco, t, l.hoje, l.hoje.AddDate(0, 0, diasAudiencia+1))
		return err
	})
	p.donos = l.lerDonos(ctx)
	return p
}

func (l *leituraDaOperacao) lerDonos(ctx context.Context) (donos map[pgtype.UUID][]pgtype.UUID) {
	l.semDonos = !l.tentar(ctx, leituraResponsaveis, func(ctx context.Context) (err error) {
		donos, err = processo.Responsaveis(ctx, l.Banco, l.quem.TenantID)
		return err
	})
	return donos
}

// verAudiencias lê as próximas como o filtro da tela: agendada e de agora em diante (spec 115, item 14); com período, só as dele.
func (l *leituraDaOperacao) verAudiencias(ctx context.Context) {
	l.out.Vazio = "Nenhuma audiência agendada de agora em diante."
	if !l.periodo.Vazio() {
		l.out.Vazio = "Nenhuma audiência agendada neste período, de agora em diante."
		l.out.Janela = l.periodo.String() + "; só de agora em diante"
	}
	itens := lerAudiencias(ctx, l, l.lerDonos(ctx))
	l.juntar("próximas audiências", "audiência agendada de agora em diante, "+l.periodo.String()+", da mais próxima para a mais distante",
		itens, maxItensOperacao, leituraAudiencias, leituraResponsaveis)
}

func (l *leituraDaOperacao) lerAtivos(ctx context.Context) (ps []processo.Processo) {
	l.tentar(ctx, leituraAtivos, func(ctx context.Context) (err error) {
		ps, err = processo.ListarTodos(ctx, l.Banco, l.quem.TenantID, processo.Filtro{Situacao: processo.Ativo})
		return err
	})
	return ps
}

// processosEmAtencao junta os motivos por processo; donosLidos falso não acusa falta de responsável.
func processosEmAtencao(p processosLidos, hoje time.Time, donosLidos bool) []ItemOperacao {
	var out []ItemOperacao
	posicao := map[string]int{}
	marcar := func(chave string, novo ItemOperacao) {
		i, ok := posicao[chave]
		if !ok {
			posicao[chave] = len(out)
			out = append(out, novo)
			return
		}
		out[i].somarMotivo(novo)
	}
	for _, a := range p.ativos { // primeiro, porque traz o nome do cliente
		id := a.ID.String()
		if a.DiasParado >= diasDoProcessoParado {
			marcar(id, itemParado(a, p.donos, hoje))
		}
		if donosLidos && len(p.donos[a.ID]) == 0 {
			it := itemDoProcesso(a, nil, motivoSemResponsavel, motivoSemResponsavel)
			it.peso = 3
			marcar(id, it)
		}
	}
	for _, pz := range p.prazos {
		marcar(pz.ProcessoID.String(), itemDoPrazo(pz, p.donos, hoje))
	}
	for _, a := range p.audiencias {
		chave := a.ProcessoID
		if chave == "" { // audiência com número escrito à mão, sem processo no cadastro
			chave = "audiencia " + a.ID
		}
		it := itemDaAudiencia(a, p.donos)
		it.Nome = "Audiência de " + a.Cliente.Nome
		if a.NumeroProcesso != "" {
			it.Nome = a.NumeroProcesso
		}
		if a.ProcessoID != "" {
			it.Link = linkDoProcesso(a.ProcessoID)
		}
		marcar(chave, it)
	}
	return out
}

// somarMotivo junta outro motivo do mesmo processo; vale o quando do mais grave.
func (it *ItemOperacao) somarMotivo(o ItemOperacao) {
	it.Motivos = append(it.Motivos, o.Motivos...)
	for _, t := range o.tipos { // dois prazos vencidos do processo contam um processo no motivo
		if !slices.Contains(it.tipos, t) {
			it.tipos = append(it.tipos, t)
		}
	}
	it.donos = append(slices.Clone(it.donos), o.donos...)
	it.achar += " " + o.Cliente + " " + o.achar
	if it.Cliente == "" {
		it.Cliente = o.Cliente
	}
	if it.cliente = cmp.Or(it.cliente, o.cliente); o.cliente.Valid && it.cliente != o.cliente {
		it.cliente.Valid = false // audiências de dois clientes; não volta a ser o nulo, que ganharia o do processo
	}
	if o.peso < it.peso || (o.peso == it.peso && o.ordem.Before(it.ordem)) {
		it.peso, it.ordem, it.Quando, it.Tempo = o.peso, o.ordem, o.Quando, o.Tempo
	}
}

func linkDoProcesso(id string) string { return "/processos?aberto=" + id }

func itemDoProcesso(p processo.Processo, donos []pgtype.UUID, tipo, motivo string) ItemOperacao {
	it := ItemOperacao{Nome: processo.FormatarCNJ(p.NumeroCNJ), Cliente: p.ParteContraria, Motivos: []string{motivo},
		tipos: []string{tipo}, Link: linkDoProcesso(p.ID.String()), donos: donos, achar: p.ParteContraria}
	if p.Cliente != nil && p.Cliente.Nome != "" {
		it.Cliente = p.Cliente.Nome
	} else if it.Cliente != "" {
		it.Cliente = "parte contrária: " + it.Cliente
	}
	return it
}

func itemParado(p processo.Processo, donos map[pgtype.UUID][]pgtype.UUID, hoje time.Time) ItemOperacao {
	it := itemDoProcesso(p, donos[p.ID], motivoParado, fmt.Sprintf("parado há %d dias", p.DiasParado))
	it.peso, it.ordem = 2, hoje.AddDate(0, 0, -p.DiasParado)
	it.Quando, it.Tempo = "desde "+it.ordem.Format(formatoDia), fmt.Sprintf("há %d dias", p.DiasParado)
	return it
}

func itemDoPrazo(pz processo.PrazoAte, donos map[pgtype.UUID][]pgtype.UUID, hoje time.Time) ItemOperacao {
	it := ItemOperacao{Nome: pz.Numero, Cliente: pz.Cliente, tipos: []string{motivoPrazoPerto}, Link: linkDoProcesso(pz.ProcessoID.String()),
		donos: donos[pz.ProcessoID], ordem: pz.DataLimite, Quando: pz.DataLimite.Format(formatoDia), achar: pz.ParteContraria}
	if it.Cliente == "" && pz.ParteContraria != "" {
		it.Cliente = "parte contrária: " + pz.ParteContraria
	}
	switch n := diasEntre(hoje, pz.DataLimite); {
	case n < 0:
		it.tipos[0], it.Tempo = motivoPrazoVencido, atraso(hoje, instanteSP(pz.DataLimite))
		it.Motivos = []string{"prazo vencido em " + it.Quando}
	case n == 0:
		it.Motivos = []string{"prazo vence hoje"}
	default:
		it.Motivos = []string{"prazo vence em " + it.Quando}
	}
	return it
}

func itemDaAudiencia(a audiencia.Audiencia, donos map[pgtype.UUID][]pgtype.UUID) ItemOperacao {
	quando := a.DataHora.In(fusoSP).Format(formatoHora)
	it := ItemOperacao{Nome: "Audiência de " + a.Cliente.Nome, Cliente: a.Cliente.Nome, Motivos: []string{"audiência em " + quando},
		tipos: []string{motivoAudiencia}, Quando: quando, Tipo: audiencia.RotuloDoTipo(a.Tipo), Local: a.Local, Sala: a.Link,
		Link: "/audiencias/" + a.ID, peso: 1, ordem: a.DataHora, achar: a.NumeroProcesso + " " + a.Titulo, cliente: idDe(a.Cliente.ID)}
	for _, p := range []*audiencia.Pessoa{a.Advogado, a.Colaborador} {
		if p != nil {
			it.donos = append(it.donos, idDe(p.ID))
		}
	}
	if len(it.donos) == 0 { // sem ninguém na audiência, responde quem responde pelo processo
		it.donos = donos[idDe(a.ProcessoID)]
	}
	return it
}
