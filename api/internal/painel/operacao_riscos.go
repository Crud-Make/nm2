package painel

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Limites dos riscos que não estão na atenção dos processos (spec 110).
const (
	cargaMinima      = 10 // tarefas abertas a partir das quais a carga de alguém pode ser risco
	vezesDaMedia     = 2  // vezes a média das outras pessoas ativas
	uteisSemResposta = 1  // dias úteis que o cliente espera antes de virar risco
)

func (l *leituraDaOperacao) verRiscos(ctx context.Context) {
	p := l.lerPrazosEAudiencias(ctx, diasDoPrazoPerto, diasDaAudienciaPerto)
	donosLidos := !l.semDonos
	var ts []tarefa.Aberta
	temTarefas := l.tentar(ctx, leituraTarefas, func(ctx context.Context) (err error) {
		ts, err = l.tarefas(ctx, pgtype.UUID{})
		return err
	})
	if donosLidos {
		l.juntar("prazo fatal sem responsável", "prazo de processo ou tarefa vencido ou nas próximas 48 h, sem ninguém ativo que responda",
			riscoPrazoSemResponsavel(p.prazos, p.donos, ts, l.agora, l.hoje), maxItensPorParte, leituraPrazos, leituraTarefas)
	}
	l.juntar("prazo vencido", "prazo de processo não cumprido antes de hoje e "+regraAtrasada,
		riscoPrazoVencido(p.prazos, p.donos, ts, l.agora, l.hoje), maxItensPorParte, leituraPrazos, leituraTarefas)
	if l.admin() && temTarefas {
		l.juntar("carga muito acima das outras pessoas",
			fmt.Sprintf("%d tarefas abertas ou mais e pelo menos %d vezes a média das outras pessoas ativas", cargaMinima, vezesDaMedia),
			riscoCarga(ts, l.equipe), maxItensPorParte)
	}
	l.tentar(ctx, leituraSemResposta, func(ctx context.Context) error {
		es, err := conversa.SemRespostaInteira(ctx, l.Banco, l.quem.TenantID)
		if err != nil {
			return err
		}
		l.juntar("cliente sem resposta", "a última mensagem é do cliente há mais de um dia útil; quem pediu para não receber mensagem fica fora",
			riscoSemResposta(es, l.agora), maxItensPorParte)
		return nil
	})
	l.juntar("processo parado", "processo ativo sem movimentação há 30 dias ou mais", riscoParado(l.lerAtivos(ctx), p.donos, l.hoje), maxItensPorParte, leituraAtivos)
	l.tentar(ctx, "documentos das pastas", func(ctx context.Context) error {
		ds, err := controladoria.DocumentosFaltando(ctx, l.Banco, l.quem.TenantID, pgtype.UUID{})
		if err != nil {
			return err
		}
		l.juntar("pasta sem documento perto de audiência", "audiência agendada em até 7 dias e item do barema da pasta ainda pendente",
			riscoSemDocumento(p.audiencias, ds, p.donos), maxItensPorParte, leituraAudiencias)
		return nil
	})
}

func riscoPrazoSemResponsavel(ps []processo.PrazoAte, donos map[pgtype.UUID][]pgtype.UUID, ts []tarefa.Aberta, agora, hoje time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, pz := range ps {
		if len(donos[pz.ProcessoID]) == 0 {
			out = append(out, itemDoPrazo(pz, donos, hoje))
		}
	}
	for _, t := range ts {
		if t.Fatal && len(t.Responsaveis) == 0 {
			tipo := motivoPrazoPerto
			if t.Prazo.Before(agora) {
				tipo = motivoPrazoVencido
			}
			out = append(out, itemDaTarefa(t, agora, tipo))
		}
	}
	return out
}

func riscoPrazoVencido(ps []processo.PrazoAte, donos map[pgtype.UUID][]pgtype.UUID, ts []tarefa.Aberta, agora, hoje time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, pz := range ps {
		if diasEntre(hoje, pz.DataLimite) < 0 {
			it := itemDoPrazo(pz, donos, hoje)
			it.tipos = []string{"prazo de processo"}
			out = append(out, it)
		}
	}
	for _, it := range tarefasAte(ts, agora, agora) {
		it.tipos = []string{"tarefa"}
		out = append(out, it)
	}
	return out
}

// riscoCarga compara cada pessoa com a média das outras ativas, contando quem não tem tarefa nenhuma.
func riscoCarga(ts []tarefa.Aberta, equipe []usuario.Pessoa) []ItemOperacao {
	abertas, soma := map[pgtype.UUID]int{}, 0
	for _, t := range ts {
		for _, u := range t.Responsaveis {
			abertas[u]++
			soma++
		}
	}
	outras := len(equipe) - 1
	if outras < 1 {
		return nil
	}
	var out []ItemOperacao
	for _, p := range equipe {
		n := abertas[p.ID]
		if n < cargaMinima || n*outras < vezesDaMedia*(soma-n) {
			continue
		}
		media := strings.Replace(fmt.Sprintf("%.1f", float64(soma-n)/float64(outras)), ".", ",", 1)
		out = append(out, ItemOperacao{Nome: p.Nome, Motivos: []string{fmt.Sprintf("%d tarefas abertas; a média das outras %d pessoas é %s", n, outras, media)},
			Link: "/tarefas", donos: []pgtype.UUID{p.ID}, peso: -n})
	}
	return out
}

func riscoSemResposta(es []conversa.Espera, agora time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, e := range es {
		if e.Bloqueado || !limiteDaResposta(e.Quando).Before(agora) {
			continue
		}
		it := itemDaEspera(e)
		it.Quando, it.Tempo = e.Quando.In(fusoSP).Format(formatoHora), haQuanto(agora, e.Quando)
		it.Motivos = []string{"sem resposta há mais de um dia útil"}
		out = append(out, it)
	}
	return out
}

// limiteDaResposta é a mesma hora do próximo dia útil; mensagem de dia sem expediente conta do começo do dia útil seguinte.
func limiteDaResposta(desde time.Time) time.Time {
	d := desde.In(fusoSP)
	if !processo.DiaUtil(d) {
		d = proximoUtil(instanteSP(d))
	}
	for range uteisSemResposta {
		d = proximoUtil(d)
	}
	return d
}

func proximoUtil(d time.Time) time.Time {
	d = d.AddDate(0, 0, 1)
	for !processo.DiaUtil(d) {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

func riscoParado(ps []processo.Processo, donos map[pgtype.UUID][]pgtype.UUID, hoje time.Time) []ItemOperacao {
	var out []ItemOperacao
	for _, p := range ps {
		if p.Situacao == processo.Ativo && p.DiasParado >= diasDoProcessoParado {
			it := itemParado(p, donos, hoje)
			it.tipos = nil
			out = append(out, it)
		}
	}
	return out
}

func riscoSemDocumento(as []audiencia.Audiencia, ds []controladoria.DocumentoFaltando, donos map[pgtype.UUID][]pgtype.UUID) []ItemOperacao {
	faltam := make(map[string]controladoria.DocumentoFaltando, len(ds))
	for _, d := range ds {
		faltam[d.ClienteID.String()] = d
	}
	var out []ItemOperacao
	for _, a := range as {
		d, ok := faltam[a.Cliente.ID]
		if !ok {
			continue
		}
		it := itemDaAudiencia(a, donos)
		it.tipos, it.donos = nil, append(it.donos, d.AdvogadoID, d.EstagiarioID)
		it.Motivos = append(it.Motivos, tituloDocumentos(d.Rotulos))
		it.Link = "/controladoria/" + a.Cliente.ID + "?aba=barema"
		out = append(out, it)
	}
	return out
}
