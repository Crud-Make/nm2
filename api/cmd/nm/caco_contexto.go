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
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// contextoDoCaco liga cacoproativo.Fontes aos módulos donos; o retorno vai em caco.Rodada.Contexto (spec 078).
func contextoDoCaco(cfg config.Config, pool *pgxpool.Pool, ag *agenda.Modulo) func(context.Context, cacoproativo.Alvo, time.Time) (string, error) {
	abrir := abrirGmail(cfg, pool)
	return cacoproativo.Fontes{
		Prazos: func(ctx context.Context, t pgtype.UUID, ate time.Time) ([]string, error) {
			// shortcut: parte das 12 mais apertadas; com mais de 12 vencendo em 3 dias o resto fica para a próxima rodada.
			ps, err := processo.ListarPrazosEmAberto(ctx, pool, t)
			var r []string
			for _, p := range ps {
				if p.DataLimite < ate.Format(time.DateOnly) {
					r = append(r, fmt.Sprintf("%s processo %s (id %s): %s %s", p.DataLimite, p.NumeroCNJ, p.ProcessoID, p.Tipo, p.ResumoEquipe))
				}
			}
			return r, err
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
			es, err := cx.Buscar(ctx, fmt.Sprintf("is:unread in:inbox after:%d", desde.Unix()), cacoproativo.MaxPorSecao)
			r := make([]string, len(es))
			for i, e := range es {
				r[i] = fmt.Sprintf("de %s: %s (e-mail %s)", e.Remetente, e.Assunto, e.ID)
			}
			return r, err
		},
		Memorias: func(ctx context.Context, a cacoproativo.Alvo) ([]string, error) {
			ms, err := orquestrador.MemoriasContexto(ctx, pool, a.Responsavel, a.Leitor(), 40)
			var r []string
			for _, m := range ms {
				if m.Tipo == "pendencia" || m.Tipo == "combinado" {
					r = append(r, m.Texto)
				}
			}
			return r, err
		},
	}.Contexto
}
