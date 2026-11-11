package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Tipos de nó dono de status (o donoTipo do ConjuntoStatus).
const (
	noEspaco = "espaco"
	noPasta  = "pasta"
	noLista  = "lista"
)

// noStatus é o espaço, pasta ou lista e de quem são os status que valem nele.
type noStatus struct {
	tipo      string
	id        pgtype.UUID
	espacoID  pgtype.UUID
	proprios  bool
	donoTipo  string
	donoID    pgtype.UUID
	paiID     pgtype.UUID // de quem herda ao deixar os próprios
	herdeiras db.ListasHerdeirasParams
}

// carregarNo lê o nó com a regra do espaço privado (espacoVisivel, pastaVisivel, listaVisivel) e diz de quem são os
// status dele; o que a pessoa não vê é ErrNoNaoEncontrado.
func carregarNo(ctx context.Context, q *db.Queries, quem sessao.Identidade, tipo string, id pgtype.UUID) (noStatus, error) {
	t := quem.TenantID
	switch tipo {
	case noEspaco:
		e, err := espacoVisivel(ctx, q, quem, id)
		return noStatus{tipo: tipo, id: e.ID, espacoID: e.ID, proprios: true, donoTipo: noEspaco, donoID: e.ID,
			herdeiras: db.ListasHerdeirasParams{TenantID: t, EspacoID: e.ID}}, err
	case noPasta:
		p, err := pastaVisivel(ctx, q, quem, id)
		n := noStatus{tipo: tipo, id: p.ID, espacoID: p.EspacoID, proprios: p.StatusProprios, donoTipo: noEspaco,
			donoID: p.EspacoID, paiID: p.EspacoID, herdeiras: db.ListasHerdeirasParams{TenantID: t, PastaID: p.ID}}
		if p.StatusProprios {
			n.donoTipo, n.donoID = noPasta, p.ID
		}
		return n, err
	default:
		l, err := listaVisivel(ctx, q, quem, id)
		return noDaLista(t, l), err
	}
}

func noDaLista(tenant pgtype.UUID, l db.BuscarListaRow) noStatus {
	n := noStatus{tipo: noLista, id: l.ID, espacoID: l.EspacoID, proprios: l.StatusProprios, donoTipo: noEspaco,
		donoID: l.EspacoID, paiID: l.EspacoID, herdeiras: db.ListasHerdeirasParams{TenantID: tenant, ListaID: l.ID}}
	if l.PastaPropria {
		n.paiID = l.PastaID
	}
	switch {
	case l.StatusProprios:
		n.donoTipo, n.donoID = noLista, l.ID
	case l.PastaPropria:
		n.donoTipo, n.donoID = noPasta, l.PastaID
	}
	return n
}

// StatusLista é um status nomeado (contrato StatusLista).
type StatusLista struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Cor   string `json:"cor"`
	Grupo string `json:"grupo"`
	Ordem int32  `json:"ordem"`
	// LimiteAndamento é o limite do quadro (spec 055-D, item 23); ausente = sem limite.
	LimiteAndamento *int32 `json:"limiteAndamento,omitempty"`
}

// limiteDe traduz o limite_andamento nulo para ausente.
func limiteDe(l pgtype.Int4) *int32 {
	if !l.Valid {
		return nil
	}
	return &l.Int32
}

// ConjuntoStatus são os status que valem num nó (contrato ConjuntoStatus).
type ConjuntoStatus struct {
	Herdado  bool          `json:"herdado"`
	DonoTipo string        `json:"donoTipo"`
	DonoID   string        `json:"donoId"`
	Itens    []StatusLista `json:"itens"`
}

func statusDe(rows []db.StatusDoDonoRow) []StatusLista {
	itens := make([]StatusLista, 0, len(rows))
	for _, s := range rows {
		itens = append(itens, StatusLista{ID: s.ID.String(), Nome: s.Nome, Cor: s.Cor, Grupo: s.Grupo, Ordem: s.Ordem,
			LimiteAndamento: limiteDe(s.LimiteAndamento)})
	}
	return itens
}

// VerStatus devolve os status em vigor no nó e de quem são.
func VerStatus(ctx context.Context, b Banco, quem sessao.Identidade, tipo string, id pgtype.UUID) (ConjuntoStatus, error) {
	q := db.New(b)
	n, err := carregarNo(ctx, q, quem, tipo, id)
	if err != nil {
		return ConjuntoStatus{}, err
	}
	rows, err := q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: quem.TenantID, Dono: n.donoID})
	if err != nil {
		return ConjuntoStatus{}, fmt.Errorf("status do dono: %w", err)
	}
	return ConjuntoStatus{Herdado: n.donoTipo != n.tipo, DonoTipo: n.donoTipo, DonoID: n.donoID.String(), Itens: statusDe(rows)}, nil
}
