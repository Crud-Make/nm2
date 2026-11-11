package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Reuniao é a próxima reunião da faixa de números (AgendaPage.tsx:254-266).
type Reuniao struct {
	ID     string    `json:"id"`
	Titulo string    `json:"titulo"`
	Inicio time.Time `json:"inicio"`
}

// Numeros é o schema NumerosDaAgenda do contrato (spec 051, cenário 3 e decisão 3).
type Numeros struct {
	Hoje           int64    `json:"hoje"`
	ReunioesSemana int64    `json:"reunioesSemana"`
	Atrasadas      int64    `json:"atrasadas"`
	ProximaReuniao *Reuniao `json:"proximaReuniao,omitempty"`
}

// janelas devolve o dia e a semana (domingo a sábado, startOfWeek ptBR do NM ONE) de agora em São Paulo.
func janelas(agora time.Time) (hojeDe, hojeAte, semanaDe, semanaAte time.Time) {
	a := agora.In(FusoSP)
	hojeDe = time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, FusoSP)
	semanaDe = hojeDe.AddDate(0, 0, -int(hojeDe.Weekday()))
	return hojeDe, hojeDe.AddDate(0, 0, 1), semanaDe, semanaDe.AddDate(0, 0, 7)
}

// ContarDaAgenda calcula os números no servidor, no fuso de São Paulo, só do tenant.
func ContarDaAgenda(ctx context.Context, b Banco, tenant pgtype.UUID, agora time.Time) (Numeros, error) {
	hd, ha, sd, sa := janelas(agora)
	ts := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	q := db.New(b)
	r, err := q.NumerosDaAgenda(ctx, db.NumerosDaAgendaParams{TenantID: tenant, HojeDe: ts(hd), HojeAte: ts(ha), SemanaDe: ts(sd), SemanaAte: ts(sa)})
	if err != nil {
		return Numeros{}, fmt.Errorf("números da agenda: %w", err)
	}
	n := Numeros{Hoje: r.Hoje, ReunioesSemana: r.ReunioesSemana, Atrasadas: r.Atrasadas}
	p, err := q.ProximaReuniao(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return n, nil
	}
	if err != nil {
		return Numeros{}, fmt.Errorf("próxima reunião: %w", err)
	}
	n.ProximaReuniao = &Reuniao{ID: p.ID.String(), Titulo: p.Descricao, Inicio: p.Inicio.Time}
	return n, nil
}

func numerosHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		n, err := ContarDaAgenda(r.Context(), b, tenant, time.Now())
		if err != nil {
			falhar(w, r, "números da agenda", err)
			return
		}
		responder(w, http.StatusOK, n)
	}
}
