package processos

import (
	"context"
	"fmt"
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
// corta o fim. LidoAte vazio é sem limite de data.
type PrazosLidos struct {
	LidoAte  string      `json:"lidoAte,omitempty"`
	Total    int         `json:"total"`
	Vencidos int         `json:"vencidos"`
	TemMais  bool        `json:"temMais,omitempty"`
	Prazos   []PrazoLido `json:"prazos"`
}

// PrazoLido é um prazo em aberto; FaltamDias negativo já venceu, e Concedido é o tamanho do prazo.
type PrazoLido struct {
	ID             string `json:"id"`
	ProcessoID     string `json:"-"`
	Numero         string `json:"numero"`
	ParteContraria string `json:"parteContraria,omitempty"`
	DataLimite     string `json:"dataLimite"`
	FaltamDias     int    `json:"faltamDias"`
	Vencimento     string `json:"vencimento"`
	Concedido      string `json:"prazoConcedido"`
	oQueE
	Link string `json:"link"`
}

// LerPrazos lê os prazos em aberto até o dia dado, os que ainda vão vencer primeiro; ate zero lê todos.
func LerPrazos(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, agora, ate time.Time) (PrazosLidos, error) {
	out := PrazosLidos{LidoAte: data(ate), Prazos: []PrazoLido{}}
	if ate.IsZero() {
		ate = agora.AddDate(10, 0, 0) // nenhum prazo passa de 180 dias (migration 0060)
	}
	ps, err := processo.PrazosEmAbertoAte(ctx, pool, tenant, ate)
	if err != nil {
		return PrazosLidos{}, err
	}
	hoje := processo.HojeSP(agora)
	out.Total = len(ps)
	out.Vencidos, _ = slices.BinarySearchFunc(ps, hoje, func(p processo.PrazoAte, dia time.Time) int { return p.DataLimite.Compare(dia) })
	for _, grupo := range [][]processo.PrazoAte{ps[out.Vencidos:], ps[:out.Vencidos]} {
		for _, p := range grupo[:min(len(grupo), prazosPorGrupo)] {
			out.Prazos = append(out.Prazos, novoPrazoLido(p, hoje))
		}
	}
	out.TemMais = len(out.Prazos) < out.Total
	return out, nil
}

func novoPrazoLido(p processo.PrazoAte, hoje time.Time) PrazoLido {
	faltam := int(p.DataLimite.Sub(hoje).Hours() / 24)
	l := PrazoLido{ID: p.ID.String(), ProcessoID: p.ProcessoID.String(), Numero: p.Numero, ParteContraria: p.ParteContraria,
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

func (v *vez) prazos(ctx context.Context) ia.Resultado {
	ps, err := LerPrazos(ctx, v.e.pool, v.p.Quem.TenantID, v.p.Agora, time.Time{})
	return equipe.Devolver(ctx, LerPrazosEmAberto.Nome, v.p.Quem.TenantID, ps, err, falhaDeLeitura)
}
