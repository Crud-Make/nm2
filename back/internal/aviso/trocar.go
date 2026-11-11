package aviso

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/aviso/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Trocar abre o aviso no lugar do aberto de mesmo tipo e ref com outro título; com o mesmo título, não duplica.
func Trocar(ctx context.Context, d Transacional, n Novo) error {
	if !n.Tipo.valido() {
		return ErrTipoInvalido
	}
	return eventos.EmTransacao(ctx, d, func(tx pgx.Tx) error {
		rs, err := db.New(tx).ResolverOutroPorRef(ctx, db.ResolverOutroPorRefParams{
			TenantID: n.TenantID, Tipo: string(n.Tipo), RefID: n.RefID, Titulo: n.Titulo,
		})
		if err != nil {
			return fmt.Errorf("trocar aviso: %w", err)
		}
		if err := publicarResolvidos(ctx, tx, rs); err != nil {
			return err
		}
		if len(rs) > 0 {
			slog.InfoContext(ctx, string(EventoResolvido), "tipo", n.Tipo, "automatico", true)
		}
		return Abrir(ctx, tx, n)
	})
}

// TrocarLote é o Trocar de vários avisos do mesmo tipo numa ida ao banco para resolver e outra para abrir.
func TrocarLote(ctx context.Context, d Transacional, tipo Tipo, novos []Novo) error {
	if len(novos) == 0 {
		return nil
	}
	p := db.ResolverOutrosPorRefsParams{Tipo: string(tipo)}
	for _, n := range novos {
		if n.Tipo != tipo {
			return ErrTipoInvalido
		}
		p.TenantIds = append(p.TenantIds, n.TenantID)
		p.RefIds = append(p.RefIds, n.RefID)
		p.Titulos = append(p.Titulos, n.Titulo)
	}
	return eventos.EmTransacao(ctx, d, func(tx pgx.Tx) error {
		rs, err := db.New(tx).ResolverOutrosPorRefs(ctx, p)
		if err != nil {
			return fmt.Errorf("trocar avisos em lote: %w", err)
		}
		if err := publicarResolvidos(ctx, tx, rs); err != nil {
			return err
		}
		if len(rs) > 0 {
			slog.InfoContext(ctx, string(EventoResolvido), "tipo", tipo, "automatico", true, "quantidade", len(rs))
		}
		return AbrirLote(ctx, tx, novos)
	})
}
