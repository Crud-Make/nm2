package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente/email"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// linhasDePrazo são os prazos da rodada até o dia dado. A seção corta em MaxPorSecao: por isso o total vem na frente, e os que
// ainda vão vencer, antes dos vencidos.
func linhasDePrazo(ctx context.Context, pool *pgxpool.Pool, t pgtype.UUID, ate time.Time) ([]string, error) {
	ps, err := processos.LerPrazos(ctx, pool, t, time.Now(), ate)
	if err != nil || ps.Total == 0 {
		return nil, err
	}
	r := []string{fmt.Sprintf("são %d até %s, %d já vencidos; os que ainda vão vencer vêm primeiro", ps.Total, ps.LidoAte, ps.Vencidos)}
	for _, p := range ps.Prazos {
		r = append(r, fmt.Sprintf("%s (%s) processo %s (id %s): %s %s", p.DataLimite, p.Vencimento, p.Numero, p.ProcessoID, p.Tipo, p.Resumo))
	}
	return r, nil
}

// contextoDoCaco liga cacoproativo.Fontes aos módulos donos; o retorno vai em caco.Rodada.Contexto (spec 078).
func contextoDoCaco(abrir email.Abrir, pool *pgxpool.Pool, ag *agenda.Modulo) func(context.Context, cacoproativo.Alvo, time.Time) (string, error) {
	return cacoproativo.Fontes{
		Prazos: func(ctx context.Context, t pgtype.UUID, ate time.Time) ([]string, error) {
			return linhasDePrazo(ctx, pool, t, ate.AddDate(0, 0, -1))
		},
		Atrasadas: func(ctx context.Context, quem sessao.Identidade) ([]string, error) {
			ts, err := tarefa.Atrasadas(ctx, pool, quem, cacoproativo.MaxPorSecao)
			r := make([]string, len(ts))
			for i, x := range ts {
				r[i] = fmt.Sprintf("venceu %s: %s (tarefa %s, responsável %s)", x.Vencida.Format(time.DateOnly), x.Descricao, x.ID, x.ResponsavelID)
			}
			return r, err
		},
		Reunioes: func(ctx context.Context, t pgtype.UUID, de, ate time.Time) ([]string, error) {
			rs, err := ag.ReunioesDoPeriodo(ctx, t, de, ate)
			r := make([]string, len(rs))
			for i, x := range rs {
				r[i] = fmt.Sprintf("%s com %s", x.Inicio.In(de.Location()).Format("15:04"), x.Cliente)
			}
			return r, err
		},
		Pendencias: func(ctx context.Context, t pgtype.UUID) ([]string, error) {
			ps, err := controladoria.PendenciasAbertas(ctx, pool, t, cacoproativo.MaxPorSecao)
			r := make([]string, len(ps))
			for i, x := range ps {
				r[i] = fmt.Sprintf("%s: %s (cliente %s)", x.Tipo, x.Descricao, x.ClienteID)
			}
			return r, err
		},
		Emails: func(ctx context.Context, t pgtype.UUID, desde time.Time) ([]string, error) {
			ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			cx, err := abrir(ctx, t)
			if errors.Is(err, email.ErrDesconectado) {
				return nil, nil
			}
			if err != nil {
				return nil, err
			}
			es, _, err := cx.Buscar(ctx, fmt.Sprintf("is:unread in:inbox after:%d", desde.Unix()), cacoproativo.MaxPorSecao)
			r := make([]string, len(es))
			for i, e := range es {
				r[i] = fmt.Sprintf("de %s: %s (e-mail %s)", e.Remetente, e.Assunto, e.ID)
			}
			return r, err
		},
		Memorias: func(ctx context.Context, a cacoproativo.Alvo) ([]string, error) {
			ms, err := orquestrador.MemoriasContexto(ctx, pool, a.Leitor(), "", 40, nil)
			var r []string
			for _, m := range ms {
				if m.Tipo == "pendencia" || m.Tipo == "combinado" {
					r = append(r, m.Linha)
				}
			}
			return r, err
		},
	}.Contexto
}
