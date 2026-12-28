package aviso

import (
	"context"
	"fmt"
	"time"

	"github.com/Crud-Make/nm2/api/internal/aviso/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Aviso é a linha da Central como o contrato descreve.
type Aviso struct {
	ID          string     `json:"id"`
	Tipo        Tipo       `json:"tipo"`
	Gravidade   Gravidade  `json:"gravidade"`
	Titulo      string     `json:"titulo"`
	Corpo       string     `json:"corpo,omitempty"`
	Status      string     `json:"status"`
	CriadoEm    time.Time  `json:"criadoEm"`
	ResolvidoEm *time.Time `json:"resolvidoEm,omitempty"`
	Destino     Destino    `json:"destino"`
}

// Listar devolve os abertos por gravidade (uma consulta por gravidade, para o crítico antigo não sumir)
// ou os resolvidos por recência.
func Listar(ctx context.Context, d DBTX, quem sessao.Identidade, resolvidos bool, limite int64) ([]Aviso, error) {
	q := db.New(d)
	if resolvidos {
		linhas, err := q.ListarResolvidos(ctx, db.ListarResolvidosParams{TenantID: quem.TenantID, Limite: limite})
		if err != nil {
			return nil, fmt.Errorf("listar resolvidos: %w", err)
		}
		return converter(ctx, q, linhas, quem)
	}
	var todas []db.Aviso
	for _, g := range gravidades {
		falta := limite - int64(len(todas))
		if falta <= 0 {
			break
		}
		linhas, err := q.ListarAbertosPorGravidade(ctx, db.ListarAbertosPorGravidadeParams{
			TenantID: quem.TenantID, Gravidade: string(g), Limite: falta})
		if err != nil {
			return nil, fmt.Errorf("listar abertos %s: %w", g, err)
		}
		todas = append(todas, linhas...)
	}
	return converter(ctx, q, todas, quem)
}

func converter(ctx context.Context, q *db.Queries, linhas []db.Aviso, quem sessao.Identidade) ([]Aviso, error) {
	if err := mascarar(ctx, q, quem, linhas); err != nil {
		return nil, err
	}
	itens := make([]Aviso, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, paraAviso(l, quem))
	}
	return itens, nil
}

func umAviso(ctx context.Context, q *db.Queries, l db.Aviso, quem sessao.Identidade) (Aviso, error) {
	itens, err := converter(ctx, q, []db.Aviso{l}, quem)
	if err != nil {
		return Aviso{}, err
	}
	return itens[0], nil
}

func paraAviso(l db.Aviso, quem sessao.Identidade) Aviso {
	a := Aviso{ID: l.ID.String(), Tipo: Tipo(l.Tipo), Gravidade: Gravidade(l.Gravidade), Titulo: l.Titulo,
		Corpo: l.Corpo, Status: l.Status, CriadoEm: l.CriadoEm.Time, Destino: destino(Tipo(l.Tipo), l.RefID, l.Titulo, quem)}
	if l.ResolvidoEm.Valid {
		a.ResolvidoEm = &l.ResolvidoEm.Time
	}
	return a
}
