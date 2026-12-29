package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// porPessoaMax é o maxItems do porPessoa no contrato.
const porPessoaMax = 100

// TempoDaTarefa é o schema TempoDaTarefa: os totais da ficha, com e sem as subtarefas (spec 055, itens 49 e 50).
type TempoDaTarefa struct {
	LancadoSeg                 int64                 `json:"lancadoSeg"`
	LancadoComSubtarefasSeg    int64                 `json:"lancadoComSubtarefasSeg"`
	EstimativaMin              *int32                `json:"estimativaMin,omitempty"`
	EstimativaComSubtarefasMin *int64                `json:"estimativaComSubtarefasMin,omitempty"`
	PorPessoa                  []EstimativaPorPessoa `json:"porPessoa"`
}

// EstimativaPorPessoa é o lançado de cada pessoa na tarefa e a estimativa dela, se tem.
type EstimativaPorPessoa struct {
	UsuarioID     string `json:"usuarioId"`
	LancadoSeg    int64  `json:"lancadoSeg"`
	EstimativaMin *int32 `json:"estimativaMin,omitempty"`
}

// SomarTempo soma o lançado (o ativo não conta) e as estimativas; o porPessoa traz os responsáveis primeiro, na
// ordem da tarefa, e depois quem lançou tempo ou tem estimativa sem ser responsável.
func SomarTempo(ctx context.Context, b Banco, tenant, id pgtype.UUID, responsaveis []Responsavel) (TempoDaTarefa, error) {
	q := db.New(b)
	t, err := q.TotaisDeTempo(ctx, db.TotaisDeTempoParams{TenantID: tenant, TarefaID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return TempoDaTarefa{}, ErrNaoEncontrada
	}
	if err != nil {
		return TempoDaTarefa{}, fmt.Errorf("totais de tempo: %w", err)
	}
	out := TempoDaTarefa{LancadoSeg: t.LancadoSeg, LancadoComSubtarefasSeg: t.LancadoComSubtarefasSeg, EstimativaMin: Minutos(t.EstimativaMin)}
	if t.EstimativaComSubtarefasMin > 0 {
		out.EstimativaComSubtarefasMin = &t.EstimativaComSubtarefasMin
	}
	ps, err := q.TempoPorPessoa(ctx, db.TempoPorPessoaParams{TenantID: tenant, TarefaID: id})
	if err != nil {
		return out, fmt.Errorf("tempo por pessoa: %w", err)
	}
	out.PorPessoa = porPessoa(responsaveis, ps)
	return out, nil
}

func porPessoa(responsaveis []Responsavel, ps []db.TempoPorPessoaRow) []EstimativaPorPessoa {
	daPessoa := map[string]db.TempoPorPessoaRow{}
	for _, p := range ps {
		daPessoa[p.UsuarioID.String()] = p
	}
	out, vistos := []EstimativaPorPessoa{}, map[string]bool{}
	pessoa := func(id string) {
		if vistos[id] || len(out) >= porPessoaMax {
			return
		}
		vistos[id] = true
		e := EstimativaPorPessoa{UsuarioID: id, LancadoSeg: daPessoa[id].LancadoSeg}
		if m := daPessoa[id].EstimativaMin; m > 0 {
			e.EstimativaMin = &m
		}
		out = append(out, e)
	}
	for _, r := range responsaveis {
		pessoa(r.ID)
	}
	for _, p := range ps {
		pessoa(p.UsuarioID.String())
	}
	return out
}

func ptrOu[T any](v *T, padrao T) *T {
	if v == nil {
		return &padrao
	}
	return v
}
