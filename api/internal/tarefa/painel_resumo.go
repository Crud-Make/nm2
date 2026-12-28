package tarefa

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Limites das listas do painel (PainelJuridico.tsx:79 e :524; a aba Lista recorta no servidor).
const (
	maxPendentes = 6
	maxLista     = 200
	diasPrazos   = 14
	diasConcl    = 14
)

// DoPainel é uma tarefa como o painel Jurídico mostra.
type DoPainel struct {
	ID            pgtype.UUID
	Titulo        string
	Prazo         *time.Time
	Status        string
	Fatal         bool
	ResponsavelID pgtype.UUID
	Oculta        bool // de espaço privado que quem lê não vê: vem com o TituloOculto e sem os detalhes
}

// DiaDePrazo é um dos 14 dias a partir de hoje, com os prazos comuns e os fatais (PainelJuridico.tsx:97-115).
type DiaDePrazo struct {
	Data           time.Time
	Fatais, Comuns int64
}

// Pessoa é uma linha do ranking da equipe: concluídas e total atribuído (PainelJuridico.tsx:174-186).
type Pessoa struct {
	UsuarioID         pgtype.UUID
	Concluidas, Total int64
}

// ResumoDoPainel é o que o painel Jurídico tira das tarefas do escopo (as minhas, ou todas para admin).
type ResumoDoPainel struct {
	Finalizadas, Pendentes, PrazoFatal int64
	Prazos                             []DiaDePrazo
	MinhasPendentes, Lista             []DoPainel
	ConcluidasPorDia                   map[time.Time]int64
	Ranking                            []Pessoa
}

// ResumirParaPainel lê as tarefas do escopo uma vez e faz as contas do NM ONE no servidor. hoje é a meia-noite de
// São Paulo; fuso é o de São Paulo; responsavel zero traz as de todos (admin). As contas incluem as ocultas para quem.
func ResumirParaPainel(ctx context.Context, b Banco, quem sessao.Identidade, responsavel pgtype.UUID, agora, hoje time.Time) (ResumoDoPainel, error) {
	linhas, err := db.New(b).TarefasDoPainel(ctx, db.TarefasDoPainelParams{TenantID: quem.TenantID, ResponsavelID: responsavel})
	if err != nil {
		return ResumoDoPainel{}, fmt.Errorf("tarefas do painel: %w", err)
	}
	r := ResumoDoPainel{Prazos: make([]DiaDePrazo, diasPrazos), ConcluidasPorDia: map[time.Time]int64{}}
	for i := range r.Prazos {
		r.Prazos[i].Data = hoje.AddDate(0, 0, i)
	}
	ranking := map[pgtype.UUID]*Pessoa{}
	for _, l := range linhas {
		t := paraPainel(l, agora)
		r.contar(t, l, hoje)
		if len(r.Lista) < maxLista {
			r.Lista = append(r.Lista, t)
		}
		p := ranking[l.ResponsavelID]
		if p == nil {
			p = &Pessoa{UsuarioID: l.ResponsavelID}
			ranking[l.ResponsavelID] = p
		}
		p.Total++
		if l.Status == concluida {
			p.Concluidas++
		}
	}
	for _, p := range ranking {
		r.Ranking = append(r.Ranking, *p)
	}
	sort.Slice(r.Ranking, func(i, j int) bool {
		a, b := r.Ranking[i], r.Ranking[j]
		return a.Concluidas > b.Concluidas || (a.Concluidas == b.Concluidas && a.Total > b.Total)
	})
	return r, r.ocultar(ctx, b, quem)
}

// ocultar troca o título das tarefas de espaço privado que quem lê não vê.
func (r *ResumoDoPainel) ocultar(ctx context.Context, b Banco, quem sessao.Identidade) error {
	var ids []pgtype.UUID
	for _, t := range slices.Concat(r.MinhasPendentes, r.Lista) {
		ids = append(ids, t.ID)
	}
	ocultas, err := Ocultas(ctx, b, quem, ids)
	if err != nil {
		return err
	}
	for _, ts := range [][]DoPainel{r.MinhasPendentes, r.Lista} {
		for i := range ts {
			if ocultas[ts[i].ID] {
				ts[i].Titulo, ts[i].Oculta = TituloOculto, true
			}
		}
	}
	return nil
}

const concluida = "concluida"

// contar soma a tarefa nos contadores, nos 14 dias de prazo, nas pendentes e nas concluídas por dia.
func (r *ResumoDoPainel) contar(t DoPainel, l db.TarefasDoPainelRow, hoje time.Time) {
	if l.Status == concluida {
		r.Finalizadas++
		if l.ConcluidaEm.Valid {
			d := l.ConcluidaEm.Time.In(hoje.Location())
			r.ConcluidasPorDia[time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, hoje.Location())]++
		}
		return
	}
	r.Pendentes++
	if t.Fatal {
		r.PrazoFatal++
	}
	if len(r.MinhasPendentes) < maxPendentes {
		r.MinhasPendentes = append(r.MinhasPendentes, t)
	}
	if t.Prazo == nil {
		return
	}
	d := t.Prazo.In(hoje.Location())
	dia := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, hoje.Location())
	for i := range r.Prazos {
		if r.Prazos[i].Data.Equal(dia) {
			if t.Fatal {
				r.Prazos[i].Fatais++
			} else {
				r.Prazos[i].Comuns++
			}
		}
	}
}

// UltimosDias devolve as concluídas dos últimos 14 dias com registro, em ordem de data (PainelJuridico.tsx:188-196).
func (r ResumoDoPainel) UltimosDias() []DiaDePrazo {
	out := make([]DiaDePrazo, 0, len(r.ConcluidasPorDia))
	for d, n := range r.ConcluidasPorDia {
		out = append(out, DiaDePrazo{Data: d, Comuns: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Data.Before(out[j].Data) })
	if len(out) > diasConcl {
		out = out[len(out)-diasConcl:]
	}
	return out
}

func paraPainel(l db.TarefasDoPainelRow, agora time.Time) DoPainel {
	t := DoPainel{ID: l.ID, Titulo: l.Descricao, Status: l.Status, ResponsavelID: l.ResponsavelID}
	if l.Prazo.Valid {
		p := l.Prazo.Time
		t.Prazo = &p
		t.Fatal = l.Status != concluida && !p.After(agora.Add(janelaFatal))
	}
	return t
}
