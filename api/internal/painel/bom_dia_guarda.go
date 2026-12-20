package painel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// GuardaNoBanco é a GuardaBomDia sobre a tabela bom_dia; situacoes guarda os números e as fontes sem dados.
type GuardaNoBanco struct{ Banco Banco }

type situacoesGuardadas struct {
	Itens    []SituacaoBomDia `json:"itens"`
	SemDados []string         `json:"semDados"`
}

// Ler devolve a linha do dia; sem linha, ok falso.
func (g GuardaNoBanco) Ler(ctx context.Context, tenant pgtype.UUID, dia time.Time) (BomDiaGuardado, bool, error) {
	b, err := LerBomDia(ctx, g.Banco, tenant, dia)
	if errors.Is(err, pgx.ErrNoRows) {
		return BomDiaGuardado{}, false, nil
	}
	if err != nil {
		return BomDiaGuardado{}, false, err
	}
	out, err := deLinha(b)
	return out, err == nil, err
}

// Gravar faz o upsert do dia (prioridades aprovadas ficam).
func (g GuardaNoBanco) Gravar(ctx context.Context, tenant pgtype.UUID, dia time.Time, b BomDiaGuardado) error {
	sit, err := json.Marshal(situacoesGuardadas{Itens: b.Situacoes, SemDados: b.FontesSemDados})
	if err != nil {
		return fmt.Errorf("situações do bom dia: %w", err)
	}
	prio, err := json.Marshal(b.Prioridades)
	if err != nil {
		return fmt.Errorf("prioridades do bom dia: %w", err)
	}
	_, err = SalvarBomDia(ctx, g.Banco, tenant, dia, sit, b.Texto, prio)
	return err
}

// Aprovar grava as prioridades com aprovadas_por/aprovadas_em.
func (g GuardaNoBanco) Aprovar(ctx context.Context, tenant pgtype.UUID, dia time.Time, p []PrioridadeBomDia, por pgtype.UUID, _ time.Time) error {
	prio, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("prioridades do bom dia: %w", err)
	}
	_, err = AprovarPrioridades(ctx, g.Banco, tenant, por, dia, prio)
	return err
}

func deLinha(b BomDia) (BomDiaGuardado, error) {
	var s situacoesGuardadas
	out := BomDiaGuardado{Texto: b.Texto, GeradoEm: b.GeradoEm, Aprovadas: b.AprovadasEm.Valid}
	if err := json.Unmarshal(b.Situacoes, &s); err != nil {
		return out, fmt.Errorf("situações do bom dia: %w", err)
	}
	if err := json.Unmarshal(b.Prioridades, &out.Prioridades); err != nil {
		return out, fmt.Errorf("prioridades do bom dia: %w", err)
	}
	out.Situacoes, out.FontesSemDados = s.Itens, s.SemDados
	if out.Situacoes == nil {
		out.Situacoes = []SituacaoBomDia{}
	}
	if out.FontesSemDados == nil {
		out.FontesSemDados = []string{}
	}
	if out.Prioridades == nil {
		out.Prioridades = []PrioridadeBomDia{}
	}
	return out, nil
}
