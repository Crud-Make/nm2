package midia

import (
	"bytes"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia/internal/db"
)

// Guardar grava o arquivo enviado e a linha em midias na transação da mensagem; volta o id da mídia.
func (m *Modulo) Guardar(ctx context.Context, tx pgx.Tx, tenant, mensagemID pgtype.UUID, p Pronta, legenda string, voz bool) (pgtype.UUID, error) {
	g, err := m.arquivos.Gravar(tenant.String(), bytes.NewReader(p.Dados))
	if err != nil {
		return pgtype.UUID{}, err
	}
	id, err := db.New(tx).InserirMidia(ctx, db.InserirMidiaParams{
		TenantID: tenant, MensagemID: mensagemID, Mime: p.Mime,
		Tamanho:     pgtype.Int8{Int64: g.Tamanho, Valid: true},
		NomeArquivo: pgtype.Text{String: p.NomeArquivo, Valid: p.NomeArquivo != ""},
		Legenda:     legenda, Voz: voz,
		Sha256: pgtype.Text{String: g.Soma, Valid: true}, Estado: estadoDisponivel,
	})
	if err != nil {
		m.arquivos.Descartar(tenant.String(), g)
		return pgtype.UUID{}, fmt.Errorf("inserir mídia: %w", err)
	}
	// Se a transação desfizer depois, sobra um arquivo sem linha: inofensivo, ninguém chega nele.
	if err := m.arquivos.Fixar(tenant.String(), g, id.String()); err != nil {
		return pgtype.UUID{}, err
	}
	return id, nil
}
