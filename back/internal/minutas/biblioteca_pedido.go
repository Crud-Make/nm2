package minutas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// conferirBiblioteca barra o item "@" que quem pede não vê (404) e o que não é documento ou peça pronta (409): a
// minuta não nasce com contexto faltando (spec 056, item 21).
func (m *Modulo) conferirBiblioteca(ctx context.Context, p *Pedido) error {
	if len(p.BibliotecaItemIDs) == 0 {
		return nil
	}
	itens, err := db.New(m.pool).ItensBibliotecaDoPedido(ctx, db.ItensBibliotecaDoPedidoParams{
		TenantID: p.TenantID, UsuarioID: p.CriadaPor, Ids: p.BibliotecaItemIDs})
	if err != nil {
		return fmt.Errorf("itens da biblioteca do pedido: %w", err)
	}
	vistos := make(map[pgtype.UUID]db.ItensBibliotecaDoPedidoRow, len(itens))
	for _, it := range itens {
		vistos[it.ID] = it
	}
	for _, id := range p.BibliotecaItemIDs {
		it, ok := vistos[id]
		if !ok {
			return ErrNaoEncontrada
		}
		if it.Tipo != itemDocumento && it.Tipo != itemPeca {
			return DocumentoNaoPronto{ID: id, Estado: it.Tipo}
		}
		if it.EstadoArquivo.String != arqPronto {
			return DocumentoNaoPronto{ID: id, Estado: it.EstadoArquivo.String}
		}
	}
	return nil
}

// textosBiblioteca devolve o texto dos itens "@" como documentos do caso, para a mesma tarja dos do processo; o item
// que saiu da Biblioteca ou deixou de estar pronto depois do pedido barra a geração.
func (m *Modulo) textosBiblioteca(ctx context.Context, mi db.Minuta) ([]db.ListarTextosDocumentosRow, error) {
	if len(mi.BibliotecaItemIds) == 0 {
		return nil, nil
	}
	linhas, err := db.New(m.pool).ListarTextosBiblioteca(ctx, db.ListarTextosBibliotecaParams{TenantID: mi.TenantID, Ids: mi.BibliotecaItemIds})
	if err != nil {
		return nil, fmt.Errorf("textos da biblioteca: %w", err)
	}
	if len(linhas) != len(mi.BibliotecaItemIds) {
		return nil, motivoFalha("Um documento da Biblioteca escolhido foi tirado ou não está pronto; a minuta não foi gerada com o contexto faltando.")
	}
	docs := make([]db.ListarTextosDocumentosRow, 0, len(linhas))
	for _, l := range linhas {
		docs = append(docs, db.ListarTextosDocumentosRow{ID: l.ID, NomeArquivo: l.Nome, Texto: l.Texto})
	}
	return docs, nil
}
