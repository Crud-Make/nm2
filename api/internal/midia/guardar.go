package midia

import (
	"context"
	"fmt"
	"io"
	"path"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia/internal/db"
)

// GravarParcial põe o que chega direto no disco do escritório, aos pedaços; quem chama fecha o Parcial.
func (m *Modulo) GravarParcial(tenant pgtype.UUID, conteudo io.Reader, maximo int64) (*Parcial, error) {
	return m.arquivos.Gravar(tenant.String(), conteudo, maximo)
}

// Guardar grava a linha em midias na transação da mensagem e dá ao arquivo o nome definitivo; volta o id da mídia.
func (m *Modulo) Guardar(ctx context.Context, tx pgx.Tx, tenant, mensagemID pgtype.UUID, p Pronta, legenda string, voz bool) (pgtype.UUID, error) {
	id, err := db.New(tx).InserirMidia(ctx, db.InserirMidiaParams{
		TenantID: tenant, MensagemID: mensagemID, Mime: p.Mime,
		Tamanho:     pgtype.Int8{Int64: p.Arquivo.Tamanho, Valid: true},
		NomeArquivo: pgtype.Text{String: p.NomeArquivo, Valid: p.NomeArquivo != ""},
		Legenda:     legenda, Voz: voz,
		Sha256: pgtype.Text{String: p.Arquivo.Soma, Valid: true}, Estado: estadoDisponivel,
	})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("inserir mídia: %w", err)
	}
	// Se a transação voltar depois, quem a abriu chama p.Arquivo.Desfazer (ou RemoverArquivo, na mídia avulsa).
	if err := p.Arquivo.Fixar(path.Join(tenant.String(), id.String())); err != nil {
		return pgtype.UUID{}, err
	}
	return id, nil
}
