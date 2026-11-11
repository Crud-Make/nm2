package recrutamento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

var eventoDecidido = eventos.Declarar("candidato.decidido.v1")

// DecidirAssinatura é a pessoa aceitando ou recusando; só sai de pendente (cenário 5).
func (s *Servico) DecidirAssinatura(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, decisao string) (Detalhe, error) {
	if decisao != "aceita" && decisao != "recusada" {
		return Detalhe{}, ErrInvalido
	}
	if _, err := s.Ver(ctx, quem.TenantID, id); err != nil {
		return Detalhe{}, err
	}
	err := s.decidir(ctx, quem.TenantID, id, "assinatura", decisao, func(q *db.Queries) error {
		_, err := q.DecidirAssinatura(ctx, db.DecidirAssinaturaParams{Decisao: decisao, DecididoPor: quem.UsuarioID, TenantID: quem.TenantID, CandidatoID: id})
		return err
	})
	if err != nil {
		return Detalhe{}, err
	}
	return s.Ver(ctx, quem.TenantID, id)
}

// DecidirCandidato aprova ou rejeita quem ainda não foi decidido; o UPDATE condicional barra a corrida.
func (s *Servico) DecidirCandidato(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, decisao string) (Detalhe, error) {
	if decisao != "aprovado" && decisao != "rejeitado" {
		return Detalhe{}, ErrInvalido
	}
	atual, err := s.Ver(ctx, quem.TenantID, id)
	if err != nil {
		return Detalhe{}, err
	}
	if atual.Status == "aprovado" || atual.Status == "rejeitado" {
		return Detalhe{}, ErrConflito
	}
	err = s.decidir(ctx, quem.TenantID, id, "candidato", decisao, func(q *db.Queries) error {
		_, err := q.MudarStatusCandidato(ctx, db.MudarStatusCandidatoParams{Novo: decisao, DecididoPor: quem.UsuarioID, TenantID: quem.TenantID, ID: id, Esperado: atual.Status})
		return err
	})
	if err != nil {
		return Detalhe{}, err
	}
	return s.Ver(ctx, quem.TenantID, id)
}

// decidir grava a decisão, fecha o link do candidato e publica o evento na mesma transação (sem dado pessoal).
func (s *Servico) decidir(ctx context.Context, tenant, id pgtype.UUID, tipo, resultado string, gravar func(*db.Queries) error) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := gravar(q); err != nil {
			return err
		}
		if err := q.FecharLinks(ctx, db.FecharLinksParams{TenantID: tenant, CandidatoID: id}); err != nil {
			return err
		}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
			Nome: eventoDecidido, Chave: id.String() + ":" + tipo,
			Dados: eventos.Dados{"candidatoId": id.String(), "tipo": tipo, "resultado": resultado},
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrConflito
	}
	if err != nil {
		return fmt.Errorf("decidir %s: %w", tipo, err)
	}
	return nil
}
