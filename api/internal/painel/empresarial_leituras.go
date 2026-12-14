package painel

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/painel/internal/db"
)

// maxProximasParcelas é quantas parcelas o "Entra nos próximos 7 dias" lista (spec 072, cenário 13).
const maxProximasParcelas = 6

// alvoDaMeta é o valor alvo da meta do período (spec 072, cenário 11); sem meta, nulo.
func alvoDaMeta(ctx context.Context, b Banco, tenant pgtype.UUID, periodo string, inicio time.Time) (*int64, error) {
	alvo, err := db.New(b).AlvoDaMeta(ctx, db.AlvoDaMetaParams{TenantID: tenant, Periodo: periodo,
		Inicio: pgtype.Date{Time: inicio, Valid: true}})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("meta do período: %w", err)
	}
	return &alvo, nil
}

// comprovantesDoPeriodo conta os comprovantes de cada período do fio; o cartão mostra o atual (spec 072, cenários 9 e 10).
func comprovantesDoPeriodo(ctx context.Context, b Banco, tenant pgtype.UUID, serie []intervalo) (Comprovantes, error) {
	c := Comprovantes{Fio: make([]int64, len(serie))}
	for i, s := range serie {
		r, err := db.New(b).ContarComprovantes(ctx, db.ContarComprovantesParams{TenantID: tenant,
			RecebidoDe: pgtype.Timestamptz{Time: s.de(), Valid: true}, RecebidoAte: pgtype.Timestamptz{Time: s.ate(), Valid: true}})
		if err != nil {
			return Comprovantes{}, fmt.Errorf("comprovantes do período: %w", err)
		}
		c.Fio[i] = r.Total
		c.Total, c.Conferidos, c.SomaCentavos = r.Total, r.Conferidos, r.SomaCentavos
	}
	c.Variacao = variacaoDoFio(c.Fio)
	return c, nil
}

// fioDeContatos conta os contatos novos de cada período do fio (spec 072, cenário 9).
func fioDeContatos(ctx context.Context, b Banco, tenant pgtype.UUID, serie []intervalo) ([]int64, error) {
	fio := make([]int64, len(serie))
	for i, s := range serie {
		n, err := contato.ContarNovos(ctx, b, tenant, s.de(), s.ate())
		if err != nil {
			return nil, err
		}
		fio[i] = n
	}
	return fio, nil
}

// aConferir são os até 5 comprovantes mais novos esperando conferência (spec 072, cenário 10).
func aConferir(ctx context.Context, b Banco, tenant pgtype.UUID) ([]AConferir, error) {
	linhas, err := db.New(b).ComprovantesAConferir(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("comprovantes a conferir: %w", err)
	}
	out := make([]AConferir, len(linhas))
	for i, l := range linhas {
		out[i] = AConferir{ID: l.ID.String(), Cliente: l.Cliente, ValorCentavos: l.ValorCentavos,
			RecebidoEm: l.RecebidoEm.Time.Format(time.RFC3339)}
	}
	return out, nil
}

// proximasParcelas são as até 6 parcelas abertas de hoje a hoje + 7, pelo vencimento (spec 072, cenário 13).
func proximasParcelas(ctx context.Context, b Banco, tenant pgtype.UUID, hoje time.Time) ([]ProximaParcela, error) {
	linhas, err := db.New(b).ProximasParcelas(ctx, db.ProximasParcelasParams{TenantID: tenant,
		DeVencimento: pgtype.Date{Time: hoje, Valid: true}, AteVencimento: pgtype.Date{Time: hoje.AddDate(0, 0, 7), Valid: true}})
	if err != nil {
		return nil, fmt.Errorf("próximas parcelas: %w", err)
	}
	out := make([]ProximaParcela, 0, min(len(linhas), maxProximasParcelas))
	for _, l := range linhas[:min(len(linhas), maxProximasParcelas)] {
		out = append(out, ProximaParcela{ParcelaID: l.ID.String(), Cliente: l.Cliente,
			Vencimento: data(l.Vencimento.Time), Centavos: l.ValorCentavos})
	}
	return out, nil
}
