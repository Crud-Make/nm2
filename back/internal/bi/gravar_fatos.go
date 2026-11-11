package bi

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/bi/internal/db"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// gravarLote marca o lote como lido e grava os fatos na mesma transação (decisão 003): rodar duas vezes não duplica.
func (m *Modulo) gravarLote(ctx context.Context, tenant pgtype.UUID, lote []conversa.EntradaParaLer, fatos []fatoLido) error {
	ids := make([]pgtype.UUID, len(lote))
	for i, e := range lote {
		ids[i] = e.ID
	}
	p := db.GravarFatosParams{TenantID: tenant}
	for _, f := range fatos {
		e := lote[f.N]
		p.Contatos, p.Mensagens = append(p.Contatos, e.ContatoID), append(p.Mensagens, e.ID)
		p.Tipos, p.Resumos = append(p.Tipos, f.Tipo), append(p.Resumos, f.Resumo)
		p.Dados, p.Confiancas = append(p.Dados, []byte(f.Dados)), append(p.Confiancas, f.Confianca)
		p.Ocorridos = append(p.Ocorridos, pgtype.Timestamptz{Time: e.EnviadaEm, Valid: true})
	}
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.MarcarLidas(ctx, db.MarcarLidasParams{TenantID: tenant, Mensagens: ids}); err != nil {
			return err
		}
		if len(fatos) == 0 {
			return nil
		}
		return q.GravarFatos(ctx, p)
	})
	if err != nil {
		return fmt.Errorf("gravar lote de fatos: %w", err)
	}
	return nil
}

// resolverFatos tira de 'novo' a reclamação já respondida e o que passou de 30 dias (item 7), sem usuário.
func (m *Modulo) resolverFatos(ctx context.Context) error {
	q := db.New(m.pool)
	resolvidas, err := q.ResolverReclamacoes(ctx)
	if err != nil {
		return fmt.Errorf("resolver reclamações: %w", err)
	}
	expirados, err := q.ExpirarFatos(ctx)
	if err != nil {
		return fmt.Errorf("expirar fatos: %w", err)
	}
	slog.InfoContext(ctx, "bi.fatos_resolvidos", "reclamacoes", resolvidas, "expirados", expirados)
	return nil
}
