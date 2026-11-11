package minutas

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// VerLote devolve o lote com as minutas (sem conteúdo; o molde primeiro, na análise na ordem do pedido) e, na análise
// e na mala direta, as linhas; de outro tenant dá ErrNaoEncontrada. Na análise, os valores da minuta sigilosa que quem
// pede não vê saem vazios.
func (m *Modulo) VerLote(ctx context.Context, q Quem, id pgtype.UUID) (Lote, error) {
	tenant := q.TenantID
	l, err := m.acharLote(ctx, tenant, id)
	if err != nil {
		return Lote{}, err
	}
	linhas, err := db.New(m.pool).ListarMinutasLote(ctx, db.ListarMinutasLoteParams{TenantID: tenant, LoteID: id})
	if err != nil {
		return Lote{}, fmt.Errorf("listar minutas do lote: %w", err)
	}
	if l.Tipo == TipoLoteAnalise {
		ordenarPeloPedido(linhas, l.ContatoIds)
	}
	var p Pagina
	if err := m.preencher(ctx, tenant, linhas, &p); err != nil {
		return Lote{}, err
	}
	saida := Lote{
		ID: l.ID.String(), Tipo: l.Tipo, Titulo: l.Titulo, Instrucao: l.Instrucao, Estado: l.Estado,
		MoldeMinutaID: l.MoldeMinutaID.String(), Minutas: p.Itens, CriadoEm: l.CriadoEm.Time,
	}
	if saida.Minutas == nil {
		saida.Minutas = []Minuta{}
	}
	if l.ModeloID.Valid {
		saida.ModeloID = l.ModeloID.String()
	}
	switch l.Tipo {
	case TipoLoteAnalise:
		saida.Colunas, saida.Linhas = l.Colunas, linhasAnalise(q, l.Colunas, l.ContatoIds, linhas, saida.Minutas)
	case TipoLoteMalaDireta:
		if err := m.completarLoteMalaDireta(ctx, l, &saida); err != nil {
			return Lote{}, err
		}
	}
	return saida, nil
}

// ordenarPeloPedido põe as minutas na ordem dos contatos do pedido.
func ordenarPeloPedido(linhas []db.Minuta, contatos []pgtype.UUID) {
	posicao := make(map[pgtype.UUID]int, len(contatos))
	for i, c := range contatos {
		posicao[c] = i
	}
	slices.SortStableFunc(linhas, func(a, b db.Minuta) int { return posicao[a.ContatoID] - posicao[b.ContatoID] })
}
