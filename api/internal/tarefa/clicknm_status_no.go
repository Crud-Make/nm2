package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Tipos de nó dono de status (o donoTipo do ConjuntoStatus).
const (
	noEspaco = "espaco"
	noPasta  = "pasta"
	noLista  = "lista"
)

// leitor é quem lê o nó: admin e gestor (e o agente) veem espaço privado; os outros só sendo membros.
type leitor struct {
	tenant, usuario pgtype.UUID
	veTodos         bool
}

func leitorDa(quem sessao.Identidade) leitor {
	return leitor{tenant: quem.TenantID, usuario: quem.UsuarioID, veTodos: quem.Papel.Alcanca(sessao.Gestor)}
}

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

// carregarNo lê o nó; inexistente, de outro tenant ou em espaço privado que o leitor não vê é ErrNaoEncontrada.
func carregarNo(ctx context.Context, q *db.Queries, l leitor, tipo string, id pgtype.UUID) (noStatus, error) {
	n, privado, membro, err := buscarNo(ctx, q, l, tipo, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && privado && !membro && !l.veTodos) {
		return noStatus{}, ErrNaoEncontrada
	}
	if err != nil {
		return noStatus{}, fmt.Errorf("carregar %s: %w", tipo, err)
	}
	return n, nil
}

func buscarNo(ctx context.Context, q *db.Queries, l leitor, tipo string, id pgtype.UUID) (noStatus, bool, bool, error) {
	switch tipo {
	case noEspaco:
		e, err := q.BuscarEspaco(ctx, db.BuscarEspacoParams{UsuarioID: l.usuario, TenantID: l.tenant, ID: id})
		n := noStatus{tipo: tipo, id: e.ID, espacoID: e.ID, proprios: true, donoTipo: noEspaco, donoID: e.ID,
			herdeiras: db.ListasHerdeirasParams{TenantID: l.tenant, EspacoID: e.ID}}
		return n, e.Privado, e.Membro, err
	case noPasta:
		p, err := q.BuscarPasta(ctx, db.BuscarPastaParams{UsuarioID: l.usuario, TenantID: l.tenant, ID: id})
		n := noStatus{tipo: tipo, id: p.ID, espacoID: p.EspacoID, proprios: p.StatusProprios, donoTipo: noEspaco,
			donoID: p.EspacoID, herdeiras: db.ListasHerdeirasParams{TenantID: l.tenant, PastaID: p.ID}}
		n.paiID = p.EspacoID
		if p.StatusProprios {
			n.donoTipo, n.donoID = noPasta, p.ID
		}
		return n, p.EspacoPrivado, p.Membro, err
	default:
		li, err := q.BuscarLista(ctx, db.BuscarListaParams{UsuarioID: l.usuario, TenantID: l.tenant, ID: id})
		n := noStatus{tipo: noLista, id: li.ID, espacoID: li.EspacoID, proprios: li.StatusProprios, donoTipo: noEspaco,
			donoID: li.EspacoID, herdeiras: db.ListasHerdeirasParams{TenantID: l.tenant, ListaID: li.ID}}
		n.paiID = li.EspacoID
		if li.PastaPropria {
			n.paiID = li.PastaID
		}
		switch {
		case li.StatusProprios:
			n.donoTipo, n.donoID = noLista, li.ID
		case li.PastaPropria:
			n.donoTipo, n.donoID = noPasta, li.PastaID
		}
		return n, li.EspacoPrivado, li.Membro, err
	}
}

// StatusLista é um status nomeado (contrato StatusLista).
type StatusLista struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Cor   string `json:"cor"`
	Grupo string `json:"grupo"`
	Ordem int32  `json:"ordem"`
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
		itens = append(itens, StatusLista{ID: s.ID.String(), Nome: s.Nome, Cor: s.Cor, Grupo: s.Grupo, Ordem: s.Ordem})
	}
	return itens
}

// VerStatus devolve os status em vigor no nó e de quem são.
func VerStatus(ctx context.Context, b Banco, quem sessao.Identidade, tipo string, id pgtype.UUID) (ConjuntoStatus, error) {
	q := db.New(b)
	n, err := carregarNo(ctx, q, leitorDa(quem), tipo, id)
	if err != nil {
		return ConjuntoStatus{}, err
	}
	rows, err := q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: quem.TenantID, Dono: n.donoID})
	if err != nil {
		return ConjuntoStatus{}, fmt.Errorf("status do dono: %w", err)
	}
	return ConjuntoStatus{Herdado: n.donoTipo != n.tipo, DonoTipo: n.donoTipo, DonoID: n.donoID.String(), Itens: statusDe(rows)}, nil
}
