package processos

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// prazosPorGrupo corta os que vão vencer e os vencidos em separado: muito vencido em aberto não esconde o de amanhã.
const prazosPorGrupo = 12

// PrazosLidos são os prazos de processo em aberto como o modelo os recebe; as contagens vêm antes da lista porque a voz
// corta o fim. LidoAte vazio é sem limite de data. Responsavel, Periodo e ContinuaEm são só do pedido com filtro.
type PrazosLidos struct {
	LidoAte     string     `json:"lidoAte,omitempty"`
	Responsavel string     `json:"responsavel,omitempty"`
	Periodo     string     `json:"periodo,omitempty"`
	Total       int        `json:"total"`
	Vencidos    int        `json:"vencidos"`
	TemMais     bool       `json:"temMais,omitempty"`
	ContinuaEm  int        `json:"continuaEm,omitempty"`
	Proximo     *PrazoLido `json:"proximoDepoisDeLidoAte,omitempty"`
	// SemResponsavel conta, no pedido de uma pessoa, os de processo sem ninguém, que não entraram no total dela.
	SemResponsavel int         `json:"semResponsavelForaDoTotal,omitempty"`
	Prazos         []PrazoLido `json:"prazos"`

	antes int // quantos saíram nas páginas anteriores
}

// PrazoLido é um prazo em aberto; FaltamDias negativo já venceu, e Concedido é o tamanho do prazo.
type PrazoLido struct {
	ID             string      `json:"id"`
	ProcessoID     pgtype.UUID `json:"-"`
	Numero         string      `json:"numero"`
	ParteContraria string      `json:"parteContraria,omitempty"`
	DataLimite     string      `json:"dataLimite"`
	FaltamDias     int         `json:"faltamDias"`
	Vencimento     string      `json:"vencimento"`
	Concedido      string      `json:"prazoConcedido"`
	oQueE
	Responsaveis []string `json:"responsaveis,omitzero"` // quem responde pelo processo; vazio é ninguém, ausente é não lido
	Link         string   `json:"link"`
}

// LerPrazos lê os prazos em aberto até o dia dado, os que ainda vão vencer primeiro; ate zero lê todos.
func LerPrazos(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, agora, ate time.Time) (PrazosLidos, error) {
	out := PrazosLidos{LidoAte: data(ate), Prazos: []PrazoLido{}}
	if ate.IsZero() {
		ate = semLimite(agora)
	}
	ps, depois, err := processo.PrazosEmAbertoAte(ctx, pool, tenant, ate)
	if err != nil {
		return PrazosLidos{}, err
	}
	hoje := processo.HojeSP(agora)
	if depois != nil {
		p := novoPrazoLido(*depois, hoje)
		out.Proximo = &p
	}
	out.Total = len(ps)
	out.Vencidos = vencidos(ps, hoje)
	for _, grupo := range [][]processo.PrazoAte{ps[out.Vencidos:], ps[:out.Vencidos]} {
		for _, p := range grupo[:min(len(grupo), prazosPorGrupo)] {
			out.Prazos = append(out.Prazos, novoPrazoLido(p, hoje))
		}
	}
	out.TemMais = len(out.Prazos) < out.Total
	return out, nil
}

// semLimite passa de qualquer prazo: nenhum tem mais de 180 dias (migration 0060).
func semLimite(agora time.Time) time.Time { return agora.AddDate(10, 0, 0) }

// vencidos conta os de antes de hoje, que vêm primeiro na consulta.
func vencidos(ps []processo.PrazoAte, hoje time.Time) int {
	n, _ := slices.BinarySearchFunc(ps, hoje, func(p processo.PrazoAte, dia time.Time) int { return p.DataLimite.Compare(dia) })
	return n
}

func novoPrazoLido(p processo.PrazoAte, hoje time.Time) PrazoLido {
	faltam := int(p.DataLimite.Sub(hoje).Hours() / 24)
	l := PrazoLido{ID: p.ID.String(), ProcessoID: p.ProcessoID, Numero: p.Numero, ParteContraria: p.ParteContraria,
		DataLimite: data(p.DataLimite), FaltamDias: faltam, Vencimento: vencimento(faltam),
		Concedido: fmt.Sprintf("%d dias úteis", p.Dias), oQueE: oQueE{p.Tipo, p.Resumo}, Link: "/processos?aberto=" + p.ProcessoID.String()}
	if p.Corrido {
		l.Concedido = fmt.Sprintf("%d dias corridos", p.Dias)
	}
	return l
}

// vencimento repete FaltamDias em palavras: a conferência da resposta (orquestrador) só aceita "N dias" que esteja
// escrito no que foi lido.
func vencimento(faltam int) string {
	switch {
	case faltam < 0:
		return fmt.Sprintf("venceu há %d dia(s)", -faltam)
	case faltam == 0:
		return "vence hoje"
	}
	return fmt.Sprintf("vence em %d dia(s)", faltam)
}

// prazos sem filtro devolve os dois grupos de sempre; com filtro, e na voz, que não fala os dois grupos inteiros, uma página.
func (v *vez) prazos(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var (
		f      filtroDePrazos
		ps     PrazosLidos
		recusa string
		err    error
	)
	if len(ch.Entrada) > 0 && !ler(ch.Entrada, &f) {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: responsavel, de e ate são textos e aPartirDe é um número.")
	}
	if f == (filtroDePrazos{}) && !v.naVoz {
		ps, err = LerPrazos(ctx, v.e.pool, t, v.p.Agora, time.Time{})
	} else if ps, recusa, err = v.prazosDoFiltro(ctx, f); recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	if err == nil {
		err = v.porResponsaveis(ctx, ps.Prazos)
	}
	if v.naVoz {
		ps = ps.caber()
	}
	return equipe.DevolverConteudo(ctx, ch.Nome, t, origemProcessos, ps, err, falhaDeLeitura)
}

// porResponsaveis põe em cada prazo quem responde pelo processo, com uma leitura só para todos.
func (v *vez) porResponsaveis(ctx context.Context, ps []PrazoLido) error {
	if v.e.nomes == nil || len(ps) == 0 {
		return nil
	}
	donos, err := processo.Responsaveis(ctx, v.e.pool, v.p.Quem.TenantID)
	if err != nil {
		return err
	}
	nomes, err := v.e.nomes(ctx, v.p.Quem.TenantID, slices.Concat(slices.Collect(maps.Values(donos))...))
	for i, p := range ps {
		ps[i].Responsaveis = []string{}
		for _, id := range donos[p.ProcessoID] {
			ps[i].Responsaveis = append(ps[i].Responsaveis, nomes[id])
		}
	}
	return err
}
