package ligacao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/ligacao/internal/db"
)

// Listar devolve as ligações do contato, da mais nova para a mais velha, até 50 (item 10).
func (s *Servico) Listar(ctx context.Context, tenant, contato pgtype.UUID) ([]Ligacao, error) {
	if err := s.conferirContato(ctx, tenant, contato); err != nil {
		return nil, err
	}
	ls, err := s.q.ListarLigacoesDoContato(ctx, db.ListarLigacoesDoContatoParams{TenantID: tenant, ContatoID: contato})
	if err != nil {
		return nil, fmt.Errorf("listar ligações: %w", err)
	}
	itens := make([]Ligacao, 0, len(ls))
	for _, l := range ls {
		itens = append(itens, visao(db.VerLigacaoRow(l)).Ligacao)
	}
	return itens, nil
}

// conferirContato devolve ErrNaoEncontrado para contato de outro tenant ou inexistente.
func (s *Servico) conferirContato(ctx context.Context, tenant, contato pgtype.UUID) error {
	existe, err := s.q.ContatoDoTenant(ctx, db.ContatoDoTenantParams{ContatoID: contato, TenantID: tenant})
	if err != nil {
		return fmt.Errorf("achar contato: %w", err)
	}
	if !existe {
		return ErrNaoEncontrado
	}
	return nil
}
