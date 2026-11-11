package minutas

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Quem é quem pede: a minuta sigilosa só aparece para quem a criou e para o admin (spec 019, item 15).
type Quem struct {
	TenantID  pgtype.UUID
	UsuarioID pgtype.UUID
	Admin     bool
}

// quemDe lê a sessão que o Proteger já garantiu.
func quemDe(r *http.Request) Quem {
	id := identidade(r)
	return Quem{TenantID: id.TenantID, UsuarioID: id.UsuarioID, Admin: id.Papel == sessao.Admin}
}

// ve diz se a minuta aparece para quem pede.
func (q Quem) ve(l db.Minuta) bool {
	return !l.Sigilosa || q.Admin || (l.CriadaPor.Valid && l.CriadaPor == q.UsuarioID)
}

// acharPara é o achar com o sigilo: a sigilosa de outro advogado dá ErrNaoEncontrada, como a de outro tenant.
func (m *Modulo) acharPara(ctx context.Context, q Quem, id pgtype.UUID) (db.Minuta, error) {
	l, err := m.achar(ctx, q.TenantID, id)
	if err != nil {
		return db.Minuta{}, err
	}
	if !q.ve(l) {
		return db.Minuta{}, ErrNaoEncontrada
	}
	return l, nil
}
