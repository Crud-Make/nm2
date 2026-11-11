package tarefa

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// gravar grava os próprios do nó (ordem = posição) e devolve os destinos possíveis do mapa; herdar devolve os do pai.
func (a ajuste) gravar(ctx context.Context) ([]StatusLista, error) {
	if !a.proprios {
		return statusDoDono(ctx, a.q, a.quem.TenantID, a.no.paiID)
	}
	p := paramsDoDono(a.no, a.quem.TenantID)
	for i, s := range a.pedido.Status {
		var id pgtype.UUID
		if s.ID != "" {
			if err := id.Scan(s.ID); err != nil {
				return nil, regra422(tituloStatusAlheio)
			}
		}
		p.Ids = append(p.Ids, id)
		p.Nomes = append(p.Nomes, strings.TrimSpace(s.Nome))
		p.Cores = append(p.Cores, s.Cor)
		p.Grupos = append(p.Grupos, s.Grupo)
		p.Ordens = append(p.Ordens, int32(i))
		var limite int32 // 0 grava sem limite
		if s.LimiteAndamento != nil {
			limite = *s.LimiteAndamento
		}
		p.Limites = append(p.Limites, limite)
	}
	rows, err := a.q.GravarStatusDoDono(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("gravar status do dono: %w", err)
	}
	gravados := make([]StatusLista, 0, len(rows))
	for _, r := range rows {
		gravados = append(gravados, StatusLista{ID: r.ID.String(), Nome: r.Nome})
	}
	return gravados, nil
}

// paramsDoDono põe o nó na coluna de dono certa (exatamente uma).
func paramsDoDono(n noStatus, tenant pgtype.UUID) db.GravarStatusDoDonoParams {
	p := db.GravarStatusDoDonoParams{TenantID: tenant}
	switch n.tipo {
	case noEspaco:
		p.EspacoID = n.id
	case noPasta:
		p.PastaID = n.id
	default:
		p.ListaID = n.id
	}
	return p
}

// apagar tira do nó os status que saíram (as tarefas já foram levadas pelo mapa).
func (a ajuste) apagar(ctx context.Context, gravados []StatusLista) error {
	if !a.proprios && !a.no.proprios {
		return nil
	}
	manter := []pgtype.UUID{}
	for _, s := range gravados {
		var id pgtype.UUID
		if a.proprios && id.Scan(s.ID) == nil {
			manter = append(manter, id)
		}
	}
	if _, err := a.q.ApagarStatusDoDono(ctx, db.ApagarStatusDoDonoParams{TenantID: a.quem.TenantID, Dono: a.no.id, ManterIds: manter}); err != nil {
		return fmt.Errorf("apagar status do dono: %w", err)
	}
	return nil
}

// marcarProprios grava status_proprios da pasta ou da lista; o espaço sempre tem os próprios.
func (a ajuste) marcarProprios(ctx context.Context) error {
	if a.no.tipo == noEspaco || a.proprios == a.no.proprios {
		return nil
	}
	proprios := pgtype.Bool{Bool: a.proprios, Valid: true}
	var err error
	if a.no.tipo == noPasta {
		_, err = a.q.EditarPasta(ctx, db.EditarPastaParams{StatusProprios: proprios, TenantID: a.quem.TenantID, ID: a.no.id})
	} else {
		_, err = a.q.EditarLista(ctx, db.EditarListaParams{StatusProprios: proprios, TenantID: a.quem.TenantID, ID: a.no.id})
	}
	if err != nil {
		return fmt.Errorf("marcar status próprios: %w", err)
	}
	return nil
}
