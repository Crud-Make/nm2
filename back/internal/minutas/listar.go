package minutas

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const tamanhoPagina = 30

// Pagina é uma página da lista, sem o conteúdo das minutas.
type Pagina struct {
	Itens         []Minuta `json:"itens"`
	ProximoCursor string   `json:"proximoCursor,omitempty"`
}

// Listar devolve as minutas do contato (ContatoID válido) ou do escritório, da mais nova para trás; a sigilosa só
// para quem a criou e o admin.
func (m *Modulo) Listar(ctx context.Context, quem Quem, contatoID pgtype.UUID, cursor string) (Pagina, error) {
	tenant := quem.TenantID
	em, id, err := lerCursor(cursor)
	if err != nil {
		return Pagina{}, err
	}
	q := db.New(m.pool)
	var linhas []db.Minuta
	if contatoID.Valid {
		linhas, err = q.ListarMinutasContato(ctx, db.ListarMinutasContatoParams{
			TenantID: tenant, ContatoID: contatoID, CursorEm: em, CursorID: id, Limite: tamanhoPagina + 1,
			UsuarioID: quem.UsuarioID, Admin: quem.Admin,
		})
	} else {
		linhas, err = q.ListarMinutas(ctx, db.ListarMinutasParams{
			TenantID: tenant, CursorEm: em, CursorID: id, Limite: tamanhoPagina + 1, UsuarioID: quem.UsuarioID, Admin: quem.Admin,
		})
	}
	if err != nil {
		return Pagina{}, fmt.Errorf("listar minutas: %w", err)
	}
	p := Pagina{Itens: make([]Minuta, 0, len(linhas))}
	if len(linhas) > tamanhoPagina {
		linhas = linhas[:tamanhoPagina]
		ultima := linhas[len(linhas)-1]
		p.ProximoCursor = novoCursor(ultima.CriadaEm.Time, ultima.ID)
	}
	return p, m.preencher(ctx, tenant, linhas, &p)
}

// preencher põe o nome do contato e o do perfil numa consulta só cada, para a lista do escritório.
func (m *Modulo) preencher(ctx context.Context, tenant pgtype.UUID, linhas []db.Minuta, p *Pagina) error {
	ids, perfilIDs := make([]pgtype.UUID, 0, len(linhas)), make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		ids = append(ids, l.ContatoID)
		perfilIDs = append(perfilIDs, idsValidos(l.PerfilID)...)
	}
	nomes, err := contato.Nomes(ctx, m.pool, tenant, ids)
	if err != nil {
		return err
	}
	perfis, err := m.nomesDosPerfis(ctx, tenant, perfilIDs)
	if err != nil {
		return err
	}
	for _, l := range linhas {
		mi := deDB(l)
		mi.ContatoNome, mi.PerfilNome = nomes[l.ContatoID], perfis[l.PerfilID]
		p.Itens = append(p.Itens, mi)
	}
	return nil
}

func (m *Modulo) listarHTTP(w http.ResponseWriter, r *http.Request) {
	var contatoID pgtype.UUID
	if s := r.URL.Query().Get("contatoId"); s != "" && contatoID.Scan(s) != nil {
		sessao.Problema(w, http.StatusBadRequest, "contatoId invalido")
		return
	}
	p, err := m.Listar(r.Context(), quemDe(r), contatoID, r.URL.Query().Get("cursor"))
	if errors.Is(err, errCursorInvalido) {
		sessao.Problema(w, http.StatusBadRequest, "cursor invalido")
		return
	}
	if err != nil {
		responderErro(w, r, "listar minutas", err)
		return
	}
	responder(w, http.StatusOK, p)
}
