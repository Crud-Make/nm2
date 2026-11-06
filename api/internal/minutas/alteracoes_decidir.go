package minutas

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Decisões do advogado sobre a alteração (contrato, decidirAlteracaoMinuta).
const (
	DecisaoAceitar = "aceitar"
	DecisaoRecusar = "recusar"
)

var (
	// ErrAlteracaoVencida é aceitar a alteração de uma versão que já mudou: ela vira vencida e a resposta é 409.
	ErrAlteracaoVencida = errors.New("minutas: alteração vencida")
	// ErrAlteracaoDecidida é decidir de outro jeito a alteração já decidida: vira 409.
	ErrAlteracaoDecidida = errors.New("minutas: alteração já decidida")
	// ErrDecisaoInvalida é a decisão fora de aceitar e recusar: vira 422 (400 no decidir todas).
	ErrDecisaoInvalida = errors.New("minutas: decisão inválida")
)

// estadoDa é o estado em que a decisão deixa a alteração.
func estadoDa(decisao string) string {
	if decisao == DecisaoAceitar {
		return AlteracaoAceita
	}
	return AlteracaoRecusada
}

// DecidirAlteracao aceita (troca o trecho e grava a versão nova) ou recusa (nada muda) uma alteração; repetir a mesma
// decisão devolve o mesmo resultado. Devolve a alteração e a versão atual.
func (m *Modulo) DecidirAlteracao(ctx context.Context, quem Quem, id, aid pgtype.UUID, decisao string) (AlteracaoMinuta, int32, error) {
	if decisao != DecisaoAceitar && decisao != DecisaoRecusar {
		return AlteracaoMinuta{}, 0, ErrDecisaoInvalida
	}
	if _, err := m.acharPara(ctx, quem, id); err != nil {
		return AlteracaoMinuta{}, 0, err
	}
	var versao int32
	vencida := false
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		mi, a, err := travarAlteracao(ctx, db.New(tx), quem, id, aid)
		if err != nil {
			return err
		}
		versao = mi.VersaoAtual
		switch {
		case a.Estado != AlteracaoPendente && a.Estado == estadoDa(decisao):
			return nil
		case a.Estado != AlteracaoPendente:
			return ErrAlteracaoDecidida
		case decisao == DecisaoRecusar:
			return decidirVarias(ctx, db.New(tx), quem, []db.AlteracoesMinutum{a}, AlteracaoRecusada)
		case mi.Estado != EstadoPronta || a.VersaoBase != mi.VersaoAtual:
			vencida = true // grava a vencida e responde 409 depois do commit
			return decidirVarias(ctx, db.New(tx), quem, []db.AlteracoesMinutum{a}, AlteracaoVencida)
		}
		_, versao, err = aplicarAlteracoes(ctx, tx, quem, mi, []db.AlteracoesMinutum{a})
		return err
	})
	if err == nil && vencida {
		err = ErrAlteracaoVencida
	}
	if err != nil {
		return AlteracaoMinuta{}, 0, err
	}
	a, err := db.New(m.pool).AcharAlteracaoParaDecidir(ctx, db.AcharAlteracaoParaDecidirParams{TenantID: quem.TenantID, MinutaID: id, ID: aid})
	if err != nil {
		return AlteracaoMinuta{}, 0, fmt.Errorf("reler alteração: %w", err)
	}
	return alteracaoDe(a, versao), versao, nil
}

// travarAlteracao trava a minuta e a alteração na transação; a pendente de versão velha já vence aqui.
func travarAlteracao(ctx context.Context, q *db.Queries, quem Quem, id, aid pgtype.UUID) (db.Minuta, db.AlteracoesMinutum, error) {
	mi, err := q.AcharMinutaParaAlterar(ctx, db.AcharMinutaParaAlterarParams{TenantID: quem.TenantID, ID: id})
	if err != nil {
		return db.Minuta{}, db.AlteracoesMinutum{}, fmt.Errorf("travar minuta: %w", err)
	}
	a, err := q.AcharAlteracaoParaDecidir(ctx, db.AcharAlteracaoParaDecidirParams{TenantID: quem.TenantID, MinutaID: id, ID: aid})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Minuta{}, db.AlteracoesMinutum{}, ErrNaoEncontrada
	}
	if err != nil {
		return db.Minuta{}, db.AlteracoesMinutum{}, fmt.Errorf("achar alteração: %w", err)
	}
	return mi, a, nil
}

// DecidirTodas aceita em ordem numa versão só, ou recusa, todas as pendentes da versão atual; devolve quantas e a
// versão atual. As pendentes de versão velha vencem antes.
func (m *Modulo) DecidirTodas(ctx context.Context, quem Quem, id pgtype.UUID, decisao string) (int, int32, error) {
	if decisao != DecisaoAceitar && decisao != DecisaoRecusar {
		return 0, 0, ErrDecisaoInvalida
	}
	if _, err := m.acharPara(ctx, quem, id); err != nil {
		return 0, 0, err
	}
	var n int
	var versao int32
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		mi, err := q.AcharMinutaParaAlterar(ctx, db.AcharMinutaParaAlterarParams{TenantID: quem.TenantID, ID: id})
		if err != nil {
			return fmt.Errorf("travar minuta: %w", err)
		}
		if mi.Estado != EstadoPronta || mi.Modo == ModoChat {
			return ErrEstado
		}
		versao = mi.VersaoAtual
		if _, err := q.VencerAlteracoesAntigas(ctx, db.VencerAlteracoesAntigasParams{TenantID: mi.TenantID, MinutaID: mi.ID, VersaoAtual: mi.VersaoAtual}); err != nil {
			return fmt.Errorf("vencer alterações: %w", err)
		}
		pendentes, err := q.ListarPendentesDaVersao(ctx, db.ListarPendentesDaVersaoParams{TenantID: mi.TenantID, MinutaID: mi.ID, VersaoBase: mi.VersaoAtual})
		if err != nil {
			return fmt.Errorf("listar pendentes: %w", err)
		}
		if decisao == DecisaoRecusar {
			n = len(pendentes)
			return decidirVarias(ctx, q, quem, pendentes, AlteracaoRecusada)
		}
		n, versao, err = aplicarAlteracoes(ctx, tx, quem, mi, pendentes)
		return err
	})
	return n, versao, err
}
