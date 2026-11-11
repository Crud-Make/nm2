package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// VerPerfil devolve o perfil do próprio advogado; de outra pessoa ou de outro tenant é ErrPerfilNaoEncontrado.
func (m *Modulo) VerPerfil(ctx context.Context, q Quem, id pgtype.UUID) (PerfilEscrita, error) {
	qs := db.New(m.pool)
	r, err := qs.AcharPerfilEscrita(ctx, db.AcharPerfilEscritaParams{TenantID: q.TenantID, ID: id, DonoID: q.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return PerfilEscrita{}, ErrPerfilNaoEncontrado
	}
	if err != nil {
		return PerfilEscrita{}, fmt.Errorf("achar perfil: %w", err)
	}
	pecas, err := pecasDosPerfis(ctx, qs, q.TenantID, []pgtype.UUID{id})
	if err != nil {
		return PerfilEscrita{}, err
	}
	return perfilDeDB(r, pecas[id])
}

// ListarPerfis devolve os perfis do próprio advogado por nome (nem o admin vê os dos outros).
func (m *Modulo) ListarPerfis(ctx context.Context, q Quem) ([]PerfilEscrita, error) {
	qs := db.New(m.pool)
	linhas, err := qs.ListarPerfisEscrita(ctx, db.ListarPerfisEscritaParams{TenantID: q.TenantID, DonoID: q.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("listar perfis: %w", err)
	}
	ids := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		ids = append(ids, l.ID)
	}
	pecas, err := pecasDosPerfis(ctx, qs, q.TenantID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]PerfilEscrita, 0, len(linhas))
	for _, l := range linhas {
		p, err := perfilDeDB(l, pecas[l.ID])
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// ApagarPerfil apaga o perfil do próprio advogado; as minutas que o usaram ficam sem perfil e as peças continuam.
func (m *Modulo) ApagarPerfil(ctx context.Context, q Quem, id pgtype.UUID) error {
	n, err := db.New(m.pool).ApagarPerfilEscrita(ctx, db.ApagarPerfilEscritaParams{TenantID: q.TenantID, ID: id, DonoID: q.UsuarioID})
	if err != nil {
		return fmt.Errorf("apagar perfil: %w", err)
	}
	if n == 0 {
		return ErrPerfilNaoEncontrado
	}
	slog.InfoContext(ctx, "perfil.apagado", "tenant_id", q.TenantID.String(), "perfil_id", id.String())
	return nil
}

// pecasDosPerfis lê as peças de vários perfis numa consulta só, na ordem guardada.
func pecasDosPerfis(ctx context.Context, qs *db.Queries, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID][]pgtype.UUID, error) {
	out := make(map[pgtype.UUID][]pgtype.UUID, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	linhas, err := qs.ListarPecasDePerfis(ctx, db.ListarPecasDePerfisParams{TenantID: tenant, PerfilIds: ids})
	if err != nil {
		return nil, fmt.Errorf("listar peças dos perfis: %w", err)
	}
	for _, l := range linhas {
		out[l.PerfilID] = append(out[l.PerfilID], l.ArquivoID)
	}
	return out, nil
}

// nomesDosPerfis é o perfilNome da minuta ("Veio de"); o perfil apagado já deixou a minuta sem perfil_id.
func (m *Modulo) nomesDosPerfis(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	out := make(map[pgtype.UUID]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	linhas, err := db.New(m.pool).NomesPerfis(ctx, db.NomesPerfisParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("nomes dos perfis: %w", err)
	}
	for _, l := range linhas {
		out[l.ID] = l.Nome
	}
	return out, nil
}

// idsValidos devolve o id numa lista, ou a lista vazia quando ele é nulo.
func idsValidos(id pgtype.UUID) []pgtype.UUID {
	if !id.Valid {
		return nil
	}
	return []pgtype.UUID{id}
}
