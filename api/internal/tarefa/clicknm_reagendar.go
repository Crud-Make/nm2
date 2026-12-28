package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/calendario"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// reagendarDependentes: com a função reagendar_dependentes ligada na lista da tarefa, as que esperam por ela andam o
// prazo pelo mesmo tanto de dias úteis (spec 055-A2), com histórico e tarefa.atualizada.v1 de fonte sistema. Só um
// nível: a dependente reagendada não arrasta as dela. Sem prazo antes ou depois, nada anda.
func reagendarDependentes(ctx context.Context, tx pgx.Tx, antes, depois db.Tarefa) error {
	if !antes.Prazo.Valid || !depois.Prazo.Valid {
		return nil
	}
	n := diasUteisEntre(antes.Prazo.Time, depois.Prazo.Time)
	if n == 0 {
		return nil
	}
	q := db.New(tx)
	ligada, err := funcaoNaLista(ctx, q, depois.TenantID, depois.ListaID, funcaoReagendarDependentes)
	if err != nil || !ligada {
		return err
	}
	deps, err := q.Bloqueia(ctx, db.BloqueiaParams{TenantID: depois.TenantID, TarefaID: depois.ID})
	if err != nil {
		return fmt.Errorf("dependentes: %w", err)
	}
	// Uma tarefa por vez, de propósito: cada dependente trava a própria linha e grava sua linha de histórico e
	// evento, o que um UPDATE em lote não faz. O volume é as dependências de uma tarefa (poucas), não a árvore
	// inteira, por isso o loop fica.
	for _, d := range deps {
		if d.Prazo.Valid {
			if err := reagendar(ctx, tx, depois.TenantID, d.ID, n); err != nil {
				return err
			}
		}
	}
	return nil
}

// reagendar desloca o prazo e o início da dependente em n dias úteis, mantendo a hora; o início nunca passa do prazo.
func reagendar(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID, n int) error {
	t, err := travarLinha(ctx, tx, tenant, id)
	if err != nil || !t.Prazo.Valid {
		return err
	}
	prazo, inicio := t.Prazo, t.Inicio
	prazo.Time = andarDiasUteis(prazo.Time, n)
	if inicio.Valid {
		inicio.Time = andarDiasUteis(inicio.Time, n)
		if inicio.Time.After(prazo.Time) {
			inicio.Time = prazo.Time
		}
	}
	if err := db.New(tx).ReagendarPrazo(ctx, db.ReagendarPrazoParams{Prazo: prazo, Inicio: inicio, TenantID: tenant, ID: id}); err != nil {
		return fmt.Errorf("reagendar prazo: %w", err)
	}
	if err := registrarEscrita(ComFonteSistema(ctx), tx, IdentidadeDoSistema(tenant), t); err != nil {
		return err
	}
	return avisarSeNaLista(ctx, db.New(tx), tenant, t.ListaID)
}

// ehDiaUtil diz se o dia (já em calendario.Data) é útil: sem fim de semana nem feriado nacional.
func ehDiaUtil(d time.Time) bool { return !calendario.FimDeSemana(d) && !calendario.FeriadoNacional(d) }

// diasUteisEntre conta os dias úteis do dia de a (fora) até o dia de b (dentro), no fuso de São Paulo; negativo
// quando b vem antes.
func diasUteisEntre(a, b time.Time) int {
	de, ate := calendario.Data(a.In(FusoSP)), calendario.Data(b.In(FusoSP))
	sinal := 1
	if ate.Before(de) {
		de, ate, sinal = ate, de, -1
	}
	n := 0
	for d := de.AddDate(0, 0, 1); !d.After(ate); d = d.AddDate(0, 0, 1) {
		if ehDiaUtil(d) {
			n++
		}
	}
	return sinal * n
}

// andarDiasUteis anda n dias úteis (n negativo volta) a partir do dia do prazo, com a mesma hora de São Paulo.
func andarDiasUteis(prazo time.Time, n int) time.Time {
	l := prazo.In(FusoSP)
	d := calendario.Data(l)
	passo := 1
	if n < 0 {
		passo, n = -1, -n
	}
	for n > 0 {
		d = d.AddDate(0, 0, passo)
		if ehDiaUtil(d) {
			n--
		}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), l.Hour(), l.Minute(), l.Second(), l.Nanosecond(), FusoSP)
}
