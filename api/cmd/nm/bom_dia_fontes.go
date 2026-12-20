package main

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// fontesBomDia junta as situações do Bom dia nos módulos donos (spec 093): funil, painel (financeiro), processo e contato.
type fontesBomDia struct{ pool *pgxpool.Pool }

// lista é uma situação já contada: total real e até 100 registros.
type lista struct {
	total    int64
	centavos *int64
	itens    []painel.RegistroSituacao
}

func (f fontesBomDia) ler(ctx context.Context, tenant pgtype.UUID, tipo string, agora time.Time) (lista, error) {
	hoje := painel.DiaSP(agora)
	switch tipo {
	case painel.OportunidadesParadas:
		n, ps, err := funil.OportunidadesSemAcompanhamento(ctx, f.pool, tenant, agora)
		return deFunil(n, ps, "/funil-vendas?contato="), err
	case painel.ContratosSemResp:
		n, ps, err := funil.FechadosSemResponsavel(ctx, f.pool, tenant)
		return deFunil(n, ps, "/funil-vendas?contato="), err
	case painel.ValorEmAtraso:
		n, soma, ps, err := painel.ParcelasEmAtraso(ctx, f.pool, tenant, hoje)
		out := lista{total: n, centavos: &soma}
		for _, p := range ps {
			out.itens = append(out.itens, painel.RegistroSituacao{ID: p.ID, Nome: p.Nome, Link: "/financeiro?parcela=" + p.ID.String(),
				Motivo: fmt.Sprintf("venceu em %s", p.Vencimento.Format("02/01/2006"))})
		}
		return out, err
	case painel.ProcessosRevisao:
		n, ps, err := processo.ProcessosParaRevisao(ctx, f.pool, tenant, hoje)
		out := lista{total: n}
		for _, p := range ps {
			out.itens = append(out.itens, painel.RegistroSituacao{ID: p.ID, Nome: p.Numero, Motivo: p.Motivo, Link: "/processos?id=" + p.ID.String()})
		}
		return out, err
	}
	return lista{}, nil // conversão comercial é taxa, não lista de registros
}

func deFunil(n int64, ps []funil.Pendencia, link string) lista {
	out := lista{total: n}
	for _, p := range ps {
		out.itens = append(out.itens, painel.RegistroSituacao{ID: p.ID, Nome: p.Nome, Motivo: p.Motivo, Link: link + p.ID.String()})
	}
	return out
}

// Contar lê as cinco situações; fonte sem dados (funil sem as etapas ou sem contato, nenhum honorário, nenhum processo)
// vai para SemDados e não aparece como zero.
func (f fontesBomDia) Contar(ctx context.Context, tenant pgtype.UUID, agora time.Time) (painel.Contagem, error) {
	var c painel.Contagem
	tem, err := f.temDados(ctx, tenant)
	if err != nil {
		return c, err
	}
	for _, tipo := range painel.TiposBomDia {
		if !tem[tipo] {
			c.SemDados = append(c.SemDados, tipo)
			continue
		}
		s, ok, err := f.situacao(ctx, tenant, tipo, agora)
		if err != nil {
			return c, err
		}
		if ok {
			c.Situacoes = append(c.Situacoes, s)
		}
	}
	return c, nil
}

// temDados diz, por situação, se a fonte dela tem dado no tenant.
func (f fontesBomDia) temDados(ctx context.Context, tenant pgtype.UUID) (map[string]bool, error) {
	temFunil, err := funil.FunilTemDados(ctx, f.pool, tenant)
	if err != nil {
		return nil, err
	}
	temHon, err := financeiro.TemHonorarios(ctx, f.pool, tenant)
	if err != nil {
		return nil, err
	}
	temProc, err := processo.TemProcessos(ctx, f.pool, tenant)
	if err != nil {
		return nil, err
	}
	return map[string]bool{painel.OportunidadesParadas: temFunil, painel.ContratosSemResp: temFunil,
		painel.ConversaoComercial: temFunil, painel.ValorEmAtraso: temHon, painel.ProcessosRevisao: temProc}, nil
}

func (f fontesBomDia) situacao(ctx context.Context, tenant pgtype.UUID, tipo string, agora time.Time) (painel.SituacaoBomDia, bool, error) {
	if tipo == painel.ConversaoComercial {
		return f.conversao(ctx, tenant, agora)
	}
	l, err := f.ler(ctx, tenant, tipo, agora)
	if err != nil {
		return painel.SituacaoBomDia{}, false, err
	}
	s := painel.SituacaoBomDia{Tipo: tipo, Quantidade: int(l.total)}
	if tipo == painel.ValorEmAtraso {
		s.ValorCentavos = l.centavos
	}
	return s, true, nil
}

// conversao compara fecharam/novos dos últimos 7 dias com os 7 anteriores, em pontos percentuais.
func (f fontesBomDia) conversao(ctx context.Context, tenant pgtype.UUID, agora time.Time) (painel.SituacaoBomDia, bool, error) {
	inicio, antes := agora.AddDate(0, 0, -7), agora.AddDate(0, 0, -14)
	r, err := funil.ResumoDaSemana(ctx, f.pool, tenant, inicio, agora)
	if err != nil {
		return painel.SituacaoBomDia{}, false, err
	}
	novos, err := contato.ContarNovos(ctx, f.pool, tenant, inicio, agora)
	if err != nil {
		return painel.SituacaoBomDia{}, false, err
	}
	novosAntes, err := contato.ContarNovos(ctx, f.pool, tenant, antes, inicio)
	if err != nil {
		return painel.SituacaoBomDia{}, false, err
	}
	if novos == 0 || novosAntes == 0 {
		return painel.SituacaoBomDia{}, false, nil // sem contato novo numa das semanas a taxa não existe
	}
	v := int(math.Round(100 * (float64(r.Fecharam)/float64(novos) - float64(r.FecharamAntes)/float64(novosAntes))))
	return painel.SituacaoBomDia{Tipo: painel.ConversaoComercial, Quantidade: int(r.Fecharam), Variacao: &v}, true, nil
}

// Registros devolve os registros de uma situação.
func (f fontesBomDia) Registros(ctx context.Context, tenant pgtype.UUID, tipo string, agora time.Time) ([]painel.RegistroSituacao, error) {
	l, err := f.ler(ctx, tenant, tipo, agora)
	return l.itens, err
}
