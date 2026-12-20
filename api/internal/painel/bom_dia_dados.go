package painel

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/painel/internal/db"
)

// ParcelaAtrasada é uma parcela da situação 3 do Bom dia (spec 093).
type ParcelaAtrasada struct {
	ID            pgtype.UUID
	Nome          string
	Vencimento    time.Time
	ValorCentavos int64
}

// ParcelasEmAtraso devolve quantas parcelas estão atrasadas, a soma em centavos e até 100 delas.
func ParcelasEmAtraso(ctx context.Context, b Banco, tenant pgtype.UUID, hoje time.Time) (total, somaCentavos int64, out []ParcelaAtrasada, err error) {
	linhas, err := db.New(b).ParcelasEmAtraso(ctx, db.ParcelasEmAtrasoParams{TenantID: tenant, Hoje: pgtype.Date{Time: hoje, Valid: true}})
	if err != nil {
		return 0, 0, nil, fmt.Errorf("parcelas em atraso: %w", err)
	}
	out = make([]ParcelaAtrasada, len(linhas))
	for i, l := range linhas {
		out[i] = ParcelaAtrasada{ID: l.ID, Nome: l.Nome, Vencimento: l.Vencimento.Time, ValorCentavos: l.ValorCentavos}
		total, somaCentavos = l.Total, l.SomaCentavos
	}
	return total, somaCentavos, out, nil
}

// BomDia é a linha do dia (situações e prioridades em JSON, no formato que o caso de uso escolher).
type BomDia struct {
	Dia          time.Time
	Situacoes    json.RawMessage
	Texto        string
	Prioridades  json.RawMessage
	AprovadasPor pgtype.UUID
	AprovadasEm  pgtype.Timestamptz
	GeradoEm     time.Time
}

func bomDiaDe(r db.BomDium) BomDia {
	return BomDia{Dia: r.Dia.Time, Situacoes: r.Situacoes, Texto: r.Texto, Prioridades: r.Prioridades,
		AprovadasPor: r.AprovadasPor, AprovadasEm: r.AprovadasEm, GeradoEm: r.GeradoEm.Time}
}

// SalvarBomDia faz o upsert do dia; se as prioridades já foram aprovadas, as novas são ignoradas.
func SalvarBomDia(ctx context.Context, b Banco, tenant pgtype.UUID, dia time.Time, situacoes json.RawMessage, texto string, prioridades json.RawMessage) (BomDia, error) {
	r, err := db.New(b).SalvarBomDia(ctx, db.SalvarBomDiaParams{TenantID: tenant, Dia: pgtype.Date{Time: dia, Valid: true},
		Situacoes: situacoes, Texto: texto, Prioridades: prioridades})
	if err != nil {
		return BomDia{}, fmt.Errorf("salvar bom dia: %w", err)
	}
	return bomDiaDe(r), nil
}

// LerBomDia devolve o Bom dia do dia; sem linha, pgx.ErrNoRows embrulhado.
func LerBomDia(ctx context.Context, b Banco, tenant pgtype.UUID, dia time.Time) (BomDia, error) {
	r, err := db.New(b).LerBomDia(ctx, db.LerBomDiaParams{TenantID: tenant, Dia: pgtype.Date{Time: dia, Valid: true}})
	if err != nil {
		return BomDia{}, fmt.Errorf("ler bom dia: %w", err)
	}
	return bomDiaDe(r), nil
}

// AprovarPrioridades grava a lista aprovada e quem aprovou; sem Bom dia no dia, pgx.ErrNoRows embrulhado.
func AprovarPrioridades(ctx context.Context, b Banco, tenant, por pgtype.UUID, dia time.Time, prioridades json.RawMessage) (BomDia, error) {
	r, err := db.New(b).AprovarPrioridades(ctx, db.AprovarPrioridadesParams{TenantID: tenant, Por: por,
		Dia: pgtype.Date{Time: dia, Valid: true}, Prioridades: prioridades})
	if err != nil {
		return BomDia{}, fmt.Errorf("aprovar prioridades: %w", err)
	}
	return bomDiaDe(r), nil
}
