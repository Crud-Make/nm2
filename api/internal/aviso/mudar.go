package aviso

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var (
	// ErrNaoEncontrado cobre também o aviso de outro tenant.
	ErrNaoEncontrado = errors.New("aviso: nao encontrado")
	// ErrJaAberto é reabrir quando outro aviso igual já está aberto.
	ErrJaAberto = errors.New("aviso: ja existe um igual aberto")
)

// Mudar resolve ou reabre um aviso pela mão de quem está na sessão; nada é apagado.
func Mudar(ctx context.Context, d Transacional, quem sessao.Identidade, id pgtype.UUID, resolver bool) (Aviso, error) {
	status, por := "aberto", pgtype.UUID{}
	if resolver {
		status, por = "resolvido", quem.UsuarioID
	}
	var l db.Aviso
	err := eventos.EmTransacao(ctx, d, func(tx pgx.Tx) error {
		var err error
		if l, err = db.New(tx).MudarStatus(ctx, db.MudarStatusParams{ID: id, TenantID: quem.TenantID, Status: status, UsuarioID: por}); err != nil || !resolver {
			return err
		}
		return publicarResolvidos(ctx, tx, []resolvido{{TenantID: l.TenantID, ID: l.ID, ResolvidoEm: l.ResolvidoEm}})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return atual(ctx, db.New(d), quem, id)
	}
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return Aviso{}, ErrJaAberto
	}
	if err != nil {
		return Aviso{}, fmt.Errorf("mudar aviso: %w", err)
	}
	evento := "aviso.aberto.v1"
	if resolver {
		evento = "aviso.resolvido.v1"
	}
	slog.InfoContext(ctx, evento, "tipo", l.Tipo, "gravidade", l.Gravidade, "automatico", false)
	return umAviso(ctx, db.New(d), l, quem)
}

// atual responde o pedido repetido com o aviso como está, sem regravar nem logar de novo.
func atual(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (Aviso, error) {
	l, err := q.BuscarAviso(ctx, db.BuscarAvisoParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Aviso{}, ErrNaoEncontrado
	}
	if err != nil {
		return Aviso{}, fmt.Errorf("buscar aviso: %w", err)
	}
	return umAviso(ctx, q, l, quem)
}
