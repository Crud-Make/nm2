package processo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// errOutraLeitura: o cursor andou por outra leitura simultânea, que segue dali.
var errOutraLeitura = errors.New("outra leitura avançou o cursor")

// LerEmails lê cada caixa conectada; a falha de uma não para as outras e a próxima rodada continua do cursor.
func (m *Modulo) LerEmails(ctx context.Context) error {
	if err := m.lerGmails(ctx); err != nil {
		return err
	}
	if m.ms == nil {
		return nil // só o Gmail configurado
	}
	contas, err := db.New(m.pool).ListarContasEmail(ctx)
	if err != nil {
		return fmt.Errorf("listar contas de e-mail: %w", err)
	}
	for _, conta := range contas {
		if err := m.lerConta(ctx, conta.TenantID); err != nil {
			slog.ErrorContext(ctx, "leitura do e-mail falhou; tenta de novo na próxima rodada",
				"tenant_id", conta.TenantID.String(), "erro", err)
		}
	}
	return nil
}

// lerConta chama a Microsoft sempre fora de transação; cada página grava e avança o cursor junto.
func (m *Modulo) lerConta(ctx context.Context, tenantID pgtype.UUID) error {
	conta, err := db.New(m.pool).LerContaEmail(ctx, db.LerContaEmailParams{TenantID: tenantID, Provedor: provedor})
	if err != nil {
		return fmt.Errorf("ler conta de e-mail: %w", err)
	}
	tok, err := m.tokenValido(ctx, tenantID, conta.Endereco, conta.TokenCifrado)
	if err != nil {
		return err
	}
	caixas, err := lerCaixas(ctx, m.pool, tenantID)
	if err != nil {
		return err
	}
	cursor, desde := conta.CursorDelta, conta.LerDesde.Time
	for {
		pagina, err := m.ms.LerPagina(ctx, tok.Acesso, cursor.String, desde)
		if errors.Is(err, microsoft.ErrCursorVencido) {
			return m.recomecar(ctx, tenantID, cursor)
		}
		if err != nil {
			return err
		}
		err = m.gravarPagina(ctx, tenantID, cursor, desde, pagina, caixas)
		if errors.Is(err, errOutraLeitura) {
			return nil
		}
		if err != nil || pagina.Fim {
			return err
		}
		cursor = pgtype.Text{String: pagina.Proxima, Valid: true}
	}
}

// recomecar zera o cursor vencido: a próxima rodada lê desde a última leitura boa, sem reprocessar a caixa.
func (m *Modulo) recomecar(ctx context.Context, tenantID pgtype.UUID, cursor pgtype.Text) error {
	_, err := db.New(m.pool).RecomecarLeitura(ctx, db.RecomecarLeituraParams{TenantID: tenantID, Provedor: provedor, Anterior: cursor})
	if err != nil {
		return fmt.Errorf("recomeçar leitura: %w", err)
	}
	slog.WarnContext(ctx, "cursor do e-mail vencido no graph; leitura recomeça da última leitura boa", "tenant_id", tenantID.String())
	return nil
}

// tokenValido renova com folga de 5 min e grava o par novo, porque a Microsoft pode girar o refresh token.
func (m *Modulo) tokenValido(ctx context.Context, tenantID pgtype.UUID, endereco string, cifrado []byte) (microsoft.Token, error) {
	tok, err := m.lerToken(tenantID, cifrado)
	if err != nil {
		return microsoft.Token{}, err
	}
	if time.Until(tok.ExpiraEm) > 5*time.Minute {
		return tok, nil
	}
	tok, err = m.ms.Renovar(ctx, tok.Renovacao)
	if err != nil {
		return microsoft.Token{}, err
	}
	novo, err := m.cifrarToken(tenantID, tok)
	if err != nil {
		return microsoft.Token{}, err
	}
	n, err := db.New(m.pool).RenovarToken(ctx, db.RenovarTokenParams{
		TokenCifrado: novo, TenantID: tenantID, Provedor: provedor, Endereco: endereco,
	})
	if err != nil {
		return microsoft.Token{}, fmt.Errorf("gravar token renovado: %w", err)
	}
	if n == 0 {
		return microsoft.Token{}, errors.New("caixa reconectada durante a leitura; a próxima rodada usa a nova")
	}
	return tok, nil
}

// gravarPagina grava as movimentações e avança o cursor na mesma transação: ou os dois, ou nenhum.
func (m *Modulo) gravarPagina(ctx context.Context, tenantID pgtype.UUID, anterior pgtype.Text, desde time.Time, p microsoft.Pagina, caixas map[string]caixaLida) error {
	var gravadas int64
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		for _, e := range p.Emails {
			if e.RecebidoEm.Before(desde) {
				continue // anterior à conexão: a caixa antiga não vira movimentação
			}
			caixa, aceita := caixaDoRemetente(caixas, append([]string{e.Remetente}, e.Encaminhou...)...)
			if !aceita {
				continue // caixa desligada pelo escritório
			}
			n, err := m.gravarEmail(ctx, tx, tenantID, e, caixa)
			if err != nil {
				return err
			}
			gravadas += n
		}
		avancou, err := db.New(tx).AvancarCursor(ctx, db.AvancarCursorParams{
			Novo: p.Proxima, TenantID: tenantID, Provedor: provedor, Anterior: anterior,
		})
		if err != nil {
			return fmt.Errorf("avançar cursor: %w", err)
		}
		if avancou == 0 {
			return errOutraLeitura
		}
		return nil
	})
	if err == nil && gravadas > 0 {
		slog.InfoContext(ctx, "movimentações gravadas", "tenant_id", tenantID.String(), "quantidade", gravadas)
	}
	return err
}

// gravarEmail ignora e-mail sem número CNJ (não é movimentação) e o já gravado; o novo põe o Leitor na fila.
func (m *Modulo) gravarEmail(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, e microsoft.Email, caixa pgtype.UUID) (int64, error) {
	cnj, ok := ExtrairCNJ(e.Assunto + "\n" + e.Texto)
	if !ok {
		return 0, nil
	}
	q := db.New(tx)
	p, err := q.GarantirProcesso(ctx, db.GarantirProcessoParams{TenantID: tenantID, NumeroCnj: cnj})
	if err != nil {
		return 0, fmt.Errorf("garantir processo: %w", err)
	}
	recebido := pgtype.Timestamptz{Time: e.RecebidoEm, Valid: true}
	repetida, err := q.MovimentacaoEmailRepetida(ctx, db.MovimentacaoEmailRepetidaParams{
		TenantID: tenantID, ProcessoID: p.ID, Remetente: e.Remetente, Assunto: e.Assunto, RecebidoEm: recebido,
	})
	if err != nil {
		return 0, fmt.Errorf("conferir e-mail repetido: %w", err)
	}
	if repetida {
		return 0, nil // o mesmo e-mail já chegou pela outra caixa (Outlook e Gmail)
	}
	id, err := q.GravarMovimentacaoEmail(ctx, db.GravarMovimentacaoEmailParams{
		TenantID: tenantID, ProcessoID: p.ID, EmailIDExterno: e.ID, Remetente: e.Remetente,
		Assunto: e.Assunto, Texto: e.Texto, CaixaID: caixa, RecebidoEm: recebido,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("gravar movimentação: %w", err)
	}
	return 1, novaMovimentacao(ctx, tx, m.fila, tenantID, p.ID, id)
}
