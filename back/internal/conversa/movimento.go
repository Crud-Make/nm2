package conversa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// Movimento são as mensagens reais de um período: recebidas, enviadas e conversas que tiveram alguma.
type Movimento struct {
	Recebidas, Enviadas, Conversas int64
}

// Pendente é a conversa cuja última mensagem do cliente ficou sem nenhuma saída depois.
type Pendente struct {
	ConversaID, ContatoID pgtype.UUID
	Nome                  string
	Quando                time.Time
}

// SemanaComMensagem é uma semana (a segunda-feira em São Paulo) e quantas mensagens reais teve.
type SemanaComMensagem struct {
	Semana    time.Time
	Mensagens int64
}

func periodo(inicio, fim time.Time) (pgtype.Timestamptz, pgtype.Timestamptz) {
	return pgtype.Timestamptz{Time: inicio, Valid: true}, pgtype.Timestamptz{Time: fim, Valid: true}
}

// MovimentoDoPeriodo conta as mensagens reais do tenant em [inicio, fim) pelo horário da Meta (spec 039-A, item 3).
func MovimentoDoPeriodo(ctx context.Context, b Banco, tenant pgtype.UUID, inicio, fim time.Time) (Movimento, error) {
	ini, f := periodo(inicio, fim)
	r, err := db.New(b).MovimentoDoPeriodo(ctx, db.MovimentoDoPeriodoParams{TenantID: tenant, Inicio: ini, Fim: f})
	if err != nil {
		return Movimento{}, fmt.Errorf("movimento do período: %w", err)
	}
	return Movimento{Recebidas: r.Recebidas, Enviadas: r.Enviadas, Conversas: r.Conversas}, nil
}

// SemRespostaNoPeriodo lista, da mais recente, as conversas cuja última entrada caiu em [inicio, fim) e não teve
// saída depois, da IA ou de pessoa (spec 039-A, item 7); no máximo 500.
func SemRespostaNoPeriodo(ctx context.Context, b Banco, tenant pgtype.UUID, inicio, fim time.Time) ([]Pendente, error) {
	ini, f := periodo(inicio, fim)
	linhas, err := db.New(b).SemRespostaNoPeriodo(ctx, db.SemRespostaNoPeriodoParams{TenantID: tenant, Inicio: ini, Fim: f})
	if err != nil {
		return nil, fmt.Errorf("sem resposta no período: %w", err)
	}
	out := make([]Pendente, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, Pendente{ConversaID: l.ConversaID, ContatoID: l.ContatoID, Nome: l.Nome, Quando: l.Quando.Time})
	}
	return out, nil
}

// SemanasComMensagem devolve as 26 últimas semanas com mensagem real, da mais nova (spec 039-A, item 2).
func SemanasComMensagem(ctx context.Context, b Banco, tenant pgtype.UUID) ([]SemanaComMensagem, error) {
	linhas, err := db.New(b).SemanasComMensagem(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("semanas com mensagem: %w", err)
	}
	out := make([]SemanaComMensagem, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, SemanaComMensagem{Semana: l.Semana.Time, Mensagens: l.Mensagens})
	}
	return out, nil
}
