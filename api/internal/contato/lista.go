package contato

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato/internal/db"
)

// LinhaDaLista é um contato na lista da tela (spec 060).
type LinhaDaLista struct {
	ID              pgtype.UUID
	Nome            string
	Canal           string
	IDExterno       string
	Etiquetas       []string
	Etapa           pgtype.Text
	UltimaAtividade time.Time
	ConversaID      pgtype.UUID
	Bloqueado       bool
}

// Pagina é uma página da lista; Proximo é nil na última.
type Pagina struct {
	Linhas  []LinhaDaLista
	Proximo *Cursor
}

// Listar traz uma página dos contatos do tenant por última atividade, do mais novo ao mais velho, depois do cursor.
func Listar(ctx context.Context, b Banco, tenantID pgtype.UUID, t Termo, apos *Cursor, limite int32) (Pagina, error) {
	p := db.ListarContatosParams{
		TenantID: tenantID, Busca: pgtype.Text{String: t.Nome, Valid: t.Nome != ""}, Digitos: t.Digitos,
		Limite: limite + 1,
	}
	if apos != nil {
		p.CursorEm = pgtype.Timestamptz{Time: apos.Atividade, Valid: true}
		p.CursorID = apos.ID
	}
	linhas, err := db.New(b).ListarContatos(ctx, p)
	if err != nil {
		return Pagina{}, fmt.Errorf("listar contatos: %w", err)
	}
	var pg Pagina
	if len(linhas) > int(limite) {
		linhas = linhas[:limite]
		ultima := linhas[limite-1]
		pg.Proximo = &Cursor{Atividade: ultima.UltimaAtividade.Time, ID: ultima.ID}
	}
	pg.Linhas = make([]LinhaDaLista, len(linhas))
	for i, l := range linhas {
		pg.Linhas[i] = LinhaDaLista{
			ID: l.ID, Nome: l.Nome, Canal: l.Canal, IDExterno: l.IDExterno, Etiquetas: l.Etiquetas,
			Etapa: l.Etapa, UltimaAtividade: l.UltimaAtividade.Time, ConversaID: l.ConversaID, Bloqueado: l.Bloqueado,
		}
	}
	return pg, nil
}
