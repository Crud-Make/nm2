package conversa

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// Item é uma mensagem do histórico, como a 001 gravou.
type Item struct {
	ID        pgtype.UUID
	IDExterno string
	Direcao   string
	Tipo      string
	Conteudo  []byte
	Status    string
	Reacao    string
	EnviadaEm time.Time
}

// PaginaMensagens vem em ordem cronológica; Anterior pede as mais antigas, vazio quando acabou.
type PaginaMensagens struct {
	Mensagens []Item
	Anterior  Cursor
}

// ListarMensagens traz as mais recentes antes do cursor; conversa de outro tenant volta vazia.
func ListarMensagens(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID, antes Cursor, limite int) (PaginaMensagens, error) {
	em, id, err := antes.posicao()
	if err != nil {
		return PaginaMensagens{}, err
	}
	n := limiteValido(limite, 50)
	linhas, err := db.New(b).ListarMensagens(ctx, db.ListarMensagensParams{
		TenantID: tenantID, ConversaID: conversaID, CursorEm: em, CursorID: id, Limite: n + 1,
	})
	if err != nil {
		return PaginaMensagens{}, fmt.Errorf("listar mensagens: %w", err)
	}
	var p PaginaMensagens
	for i, l := range linhas {
		if i == int(n) {
			p.Anterior = novoCursor(p.Mensagens[i-1].EnviadaEm, p.Mensagens[i-1].ID)
			break
		}
		p.Mensagens = append(p.Mensagens, Item{
			ID: l.ID, IDExterno: l.IDExterno, Direcao: l.Direcao, Tipo: l.Tipo, Conteudo: l.Conteudo,
			Status: l.Status, Reacao: l.Reacao.String, EnviadaEm: l.EnviadaEm.Time,
		})
	}
	slices.Reverse(p.Mensagens) // a query vem do fim; a tela lê de cima para baixo
	return p, nil
}
