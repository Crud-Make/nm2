package conversa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// Banco é o que as consultas precisam: pool ou transação.
type Banco = db.DBTX

// ErrFiltroInvalido vira 400 na rota: canal fora dos conhecidos.
var ErrFiltroInvalido = errors.New("filtro inválido")

// Filtro da lista de conversas; zero vale "todas, do topo, 30 por página".
type Filtro struct {
	Canal      string // "", "whatsapp" ou "instagram"
	SoNaoLidas bool
	Cursor     Cursor
	Limite     int
}

// Resumo é uma linha da caixa de entrada.
type Resumo struct {
	ID               pgtype.UUID
	Canal            string
	Previa           string
	NaoLidas         int32
	UltimaMensagemEm time.Time
	ContatoID        pgtype.UUID
	ContatoNome      string
	ContatoIDExterno string
}

// PaginaConversas traz a página e o cursor da próxima, vazio quando acabou.
type PaginaConversas struct {
	Conversas []Resumo
	Proximo   Cursor
}

// ListarConversas ordena por última mensagem e id, numa query só e com o nome do contato junto.
func ListarConversas(ctx context.Context, b Banco, tenantID pgtype.UUID, f Filtro) (PaginaConversas, error) {
	if f.Canal != "" && f.Canal != "whatsapp" && f.Canal != "instagram" {
		return PaginaConversas{}, ErrFiltroInvalido
	}
	em, id, err := f.Cursor.posicao()
	if err != nil {
		return PaginaConversas{}, err
	}
	limite := limiteValido(f.Limite, 30)
	linhas, err := db.New(b).ListarConversas(ctx, db.ListarConversasParams{
		TenantID: tenantID, Canal: pgtype.Text{String: f.Canal, Valid: f.Canal != ""},
		SoNaoLidas: f.SoNaoLidas, CursorEm: em, CursorID: id, Limite: limite + 1, // a sobra diz se há próxima
	})
	if err != nil {
		return PaginaConversas{}, fmt.Errorf("listar conversas: %w", err)
	}
	var p PaginaConversas
	for i, l := range linhas {
		if i == int(limite) {
			ultima := p.Conversas[i-1]
			p.Proximo = novoCursor(ultima.UltimaMensagemEm, ultima.ID)
			break
		}
		p.Conversas = append(p.Conversas, Resumo{
			ID: l.ID, Canal: l.Canal, Previa: l.Previa, NaoLidas: l.NaoLidas,
			UltimaMensagemEm: l.UltimaMensagemEm.Time, ContatoID: l.ContatoID,
			ContatoNome: l.ContatoNome, ContatoIDExterno: l.ContatoIDExterno,
		})
	}
	return p, nil
}
