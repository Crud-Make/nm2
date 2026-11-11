package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Constraint do nome repetido do mesmo dono (migration 0128) e os códigos do Postgres que o perfil trata.
const (
	constraintNomePerfil = "perfis_escrita_nome_unico"
	codigoUnico          = "23505"
	codigoFK             = "23503"
)

// CriarPerfil grava o perfil do advogado com as peças na ordem; a mesma chave devolve o perfil que já existe.
func (m *Modulo) CriarPerfil(ctx context.Context, q Quem, e EntradaPerfil, chave pgtype.UUID) (PerfilEscrita, error) {
	e.Nome = strings.TrimSpace(e.Nome)
	if !e.valida() || !chave.Valid {
		return PerfilEscrita{}, ErrPerfilInvalido
	}
	campos, err := json.Marshal(e.Campos)
	if err != nil {
		return PerfilEscrita{}, fmt.Errorf("codificar campos do perfil: %w", err)
	}
	var r db.CriarPerfilEscritaRow
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		qs := db.New(tx)
		r, err = qs.CriarPerfilEscrita(ctx, db.CriarPerfilEscritaParams{
			TenantID: q.TenantID, DonoID: q.UsuarioID, Nome: e.Nome, Campos: campos, ChaveIdempotencia: chave,
		})
		if err != nil {
			return erroDoPerfil(err)
		}
		if !r.Criado {
			return nil
		}
		return inserirPecas(ctx, qs, q, r.ID, e.PecaIDs)
	})
	if err != nil {
		return PerfilEscrita{}, err
	}
	if r.Criado {
		slog.InfoContext(ctx, "perfil.criado", "tenant_id", q.TenantID.String(), "perfil_id", r.ID.String(), "pecas", len(e.PecaIDs))
	}
	return m.VerPerfil(ctx, q, r.ID)
}

// EditarPerfil troca nome, campos e peças (todas) do perfil do próprio advogado.
func (m *Modulo) EditarPerfil(ctx context.Context, q Quem, id pgtype.UUID, e EntradaPerfil) (PerfilEscrita, error) {
	e.Nome = strings.TrimSpace(e.Nome)
	if !e.valida() {
		return PerfilEscrita{}, ErrPerfilInvalido
	}
	campos, err := json.Marshal(e.Campos)
	if err != nil {
		return PerfilEscrita{}, fmt.Errorf("codificar campos do perfil: %w", err)
	}
	var r db.PerfisEscritum
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		qs := db.New(tx)
		r, err = qs.EditarPerfilEscrita(ctx, db.EditarPerfilEscritaParams{
			Nome: e.Nome, Campos: campos, TenantID: q.TenantID, ID: id, DonoID: q.UsuarioID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPerfilNaoEncontrado
		}
		if err != nil {
			return erroDoPerfil(err)
		}
		if err := qs.ApagarPecasPerfil(ctx, db.ApagarPecasPerfilParams{TenantID: q.TenantID, PerfilID: id}); err != nil {
			return fmt.Errorf("apagar peças do perfil: %w", err)
		}
		return inserirPecas(ctx, qs, q, id, e.PecaIDs)
	})
	if err != nil {
		return PerfilEscrita{}, err
	}
	return perfilDeDB(r, e.PecaIDs)
}

// inserirPecas grava as peças na ordem; a que não é peça de estilo do próprio advogado desfaz a transação (422).
func inserirPecas(ctx context.Context, qs *db.Queries, q Quem, perfil pgtype.UUID, ids []pgtype.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	n, err := qs.InserirPecasPerfil(ctx, db.InserirPecasPerfilParams{
		TenantID: q.TenantID, PerfilID: perfil, ArquivoIds: ids, DonoID: q.UsuarioID,
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == codigoFK {
		return PecaInvalida{Motivo: "foi apagada"} // apagada enquanto o perfil gravava
	}
	if err != nil {
		return fmt.Errorf("gravar peças do perfil: %w", err)
	}
	if int(n) == len(ids) {
		return nil
	}
	return primeiraFora(ctx, qs, q, ids)
}

// primeiraFora diz qual peça escolhida não é de estilo do advogado, para o detail do 422.
func primeiraFora(ctx context.Context, qs *db.Queries, q Quem, ids []pgtype.UUID) error {
	achadas, err := qs.ListarPecasEstiloPorIds(ctx, db.ListarPecasEstiloPorIdsParams{TenantID: q.TenantID, CriadoPor: q.UsuarioID, Ids: ids})
	if err != nil {
		return fmt.Errorf("conferir peças do perfil: %w", err)
	}
	minhas := make(map[pgtype.UUID]bool, len(achadas))
	for _, a := range achadas {
		minhas[a.ID] = true
	}
	for _, id := range ids {
		if !minhas[id] {
			return PecaInvalida{ID: id, Motivo: "não é uma peça de estilo sua"}
		}
	}
	return PecaInvalida{ID: ids[0], Motivo: "foi apagada"} // sumiu entre o INSERT e a conferência
}

// erroDoPerfil traduz o nome repetido do mesmo advogado em ErrNomeRepetido.
func erroDoPerfil(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == codigoUnico && pgErr.ConstraintName == constraintNomePerfil {
		return ErrNomeRepetido
	}
	return fmt.Errorf("gravar perfil: %w", err)
}
