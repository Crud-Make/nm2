package conversa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// Item é uma mensagem do histórico, como a 001 gravou.
type Item struct {
	ID         pgtype.UUID
	IDExterno  string // vazio enquanto a enviada não tem o id da Meta
	Direcao    string
	Tipo       string
	Conteudo   []byte
	Status     string
	Reacao     string
	EnviadaEm  time.Time
	Autor      string      // cliente, ia ou humano; vazio na enviada fora do sistema
	EnviadaPor pgtype.UUID // o humano que enviou
	ErroCodigo int32       // falhou: o código da Meta, 0 sem código
	ErroMotivo string      // falhou pelo nosso envio: o motivo já em português
}

// PaginaMensagens vem da mais recente para a mais antiga; Anterior pede as mais antigas, vazio quando acabou.
type PaginaMensagens struct {
	Mensagens []Item
	Anterior  Cursor
}

// ListarMensagens traz as mais recentes antes do cursor; conversa de outro tenant dá ErrNaoEncontrada.
func ListarMensagens(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID, antes Cursor, limite int) (PaginaMensagens, error) {
	em, id, err := antes.posicao()
	if err != nil {
		return PaginaMensagens{}, err
	}
	q := db.New(b)
	n := limiteValido(limite, 50)
	linhas, err := q.ListarMensagens(ctx, db.ListarMensagensParams{
		TenantID: tenantID, ConversaID: conversaID, CursorEm: em, CursorID: id, Limite: n + 1,
	})
	if err != nil {
		return PaginaMensagens{}, fmt.Errorf("listar mensagens: %w", err)
	}
	if len(linhas) == 0 { // só a página vazia paga a consulta que separa "acabou" de "não é sua"
		_, err := VerConversa(ctx, b, tenantID, conversaID)
		return PaginaMensagens{}, err
	}
	var p PaginaMensagens
	for i, l := range linhas {
		if i == int(n) {
			p.Anterior = novoCursor(p.Mensagens[i-1].EnviadaEm, p.Mensagens[i-1].ID)
			break
		}
		p.Mensagens = append(p.Mensagens, itemDe(l))
	}
	return p, nil
}

func itemDe(l db.ListarMensagensRow) Item {
	return Item{
		ID: l.ID, IDExterno: l.IDExterno.String, Direcao: l.Direcao, Tipo: l.Tipo, Conteudo: l.Conteudo,
		Status: l.Status, Reacao: l.Reacao.String, EnviadaEm: l.EnviadaEm.Time,
		Autor: l.Autor.String, EnviadaPor: l.EnviadaPor, ErroCodigo: l.ErroCodigo.Int32, ErroMotivo: l.ErroMotivo.String,
	}
}
