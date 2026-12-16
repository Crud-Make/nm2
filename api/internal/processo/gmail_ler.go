package processo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// erroReconectar é o que o card mostra quando o Google revogou o token.
const erroReconectar = "reconectar"

// lerGmails lê cada Gmail conectado (spec 067); a falha de um não para os outros.
func (m *Modulo) lerGmails(ctx context.Context) error {
	if m.gmail == nil {
		return nil
	}
	tenants, err := db.New(m.pool).ListarContasGmail(ctx)
	if err != nil {
		return fmt.Errorf("listar contas do gmail: %w", err)
	}
	for _, t := range tenants {
		if err := m.iniciarHistoricoGmail(ctx, t); err != nil {
			slog.ErrorContext(ctx, "histórico do gmail não entrou na fila", "tenant_id", t.String(), "erro", err)
		}
		err := m.lerGmail(ctx, t)
		if errors.Is(err, gmail.ErrRevogado) {
			err = db.New(m.pool).MarcarErroGmail(ctx, db.MarcarErroGmailParams{TenantID: t, Erro: pgtype.Text{String: erroReconectar, Valid: true}})
			slog.WarnContext(ctx, "gmail revogado; a leitura para até reconectar", "tenant_id", t.String())
		}
		if err != nil {
			slog.ErrorContext(ctx, "leitura do gmail falhou; tenta de novo na próxima rodada", "tenant_id", t.String(), "erro", err)
		}
	}
	return nil
}

// lerGmail chama o Google fora de transação; grava as movimentações e avança o historyId juntos.
func (m *Modulo) lerGmail(ctx context.Context, tenantID pgtype.UUID) error {
	q := db.New(m.pool)
	conta, err := q.LerContaGmail(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("ler conta do gmail: %w", err)
	}
	cx, err := m.caixaGmail(ctx, tenantID, conta.TokenCifrado)
	if err != nil {
		return err
	}
	ids, ultimo, err := cx.Novos(ctx, conta.HistoryID)
	if errors.Is(err, gmail.ErrHistoricoVencido) {
		_, atual, err := cx.Perfil(ctx)
		if err != nil {
			return err
		}
		slog.WarnContext(ctx, "historyId do gmail vencido; segue do atual sem reler o passado", "tenant_id", tenantID.String())
		_, err = q.AvancarHistoricoGmail(ctx, db.AvancarHistoricoGmailParams{Novo: atual, TenantID: tenantID, Anterior: conta.HistoryID})
		return err
	}
	if err != nil {
		return err
	}
	emails := make([]microsoft.Email, 0, len(ids))
	for _, id := range ids {
		e, err := cx.Mensagem(ctx, id)
		if errors.Is(err, gmail.ErrNaoEncontrado) {
			continue // apagada antes da leitura
		}
		if err != nil {
			return err
		}
		emails = append(emails, e)
	}
	if m.memoria != nil {
		for _, e := range emails {
			m.memoria(ctx, tenantID, e)
		}
	}
	return m.gravarGmail(ctx, tenantID, conta.HistoryID, ultimo, emails)
}

func (m *Modulo) gravarGmail(ctx context.Context, tenantID pgtype.UUID, anterior, novo string, emails []microsoft.Email) error {
	caixas, err := lerCaixas(ctx, m.pool, tenantID)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		for _, e := range emails {
			caixa, aceita := caixaDoRemetente(caixas, append([]string{e.Remetente}, e.Encaminhou...)...)
			if !aceita {
				continue
			}
			if _, err := m.gravarEmail(ctx, tx, tenantID, e, caixa); err != nil {
				return err
			}
		}
		n, err := db.New(tx).AvancarHistoricoGmail(ctx, db.AvancarHistoricoGmailParams{Novo: novo, TenantID: tenantID, Anterior: anterior})
		if err != nil {
			return fmt.Errorf("avançar historyId do gmail: %w", err)
		}
		if n == 0 && novo != anterior {
			return errOutraLeitura
		}
		return nil
	})
}

func (m *Modulo) caixaGmail(ctx context.Context, tenantID pgtype.UUID, cifrado []byte) (*gmail.Caixa, error) {
	token, err := m.cifra.Decifrar(cifrado, tenantID.Bytes[:])
	if err != nil {
		return nil, fmt.Errorf("decifrar token do gmail: %w", err)
	}
	return m.gmail.Caixa(ctx, token)
}
