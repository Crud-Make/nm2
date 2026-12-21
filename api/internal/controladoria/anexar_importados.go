package controladoria

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// MidiaImportada é um anexo já guardado em midias pela importação, com o nome original.
type MidiaImportada struct {
	MidiaID pgtype.UUID
	Nome    string
}

// sqlAnexarImportados liga as mídias à pasta sem copiar bytes; o mesmo hash na pasta (0202) ou a mesma mídia em
// qualquer pasta (0116) não entra de novo. Só conta as linhas novas.
const sqlAnexarImportados = `INSERT INTO anexos_cliente (tenant_id, cliente_id, nome, midia_id, origem, hash_arquivo, enviado_por)
SELECT DISTINCT ON (m.sha256) $1, $2, coalesce(nullif(btrim(e.nome), ''), nullif(btrim(m.nome_arquivo), ''), 'arquivo importado'),
       m.id, 'importacao', m.sha256, $5::uuid
FROM unnest($3::uuid[], $4::text[]) AS e(midia_id, nome)
JOIN midias m ON m.tenant_id = $1 AND m.id = e.midia_id AND m.estado = 'disponivel'
ORDER BY m.sha256, m.id
ON CONFLICT DO NOTHING`

// AnexarImportados põe na pasta os anexos importados (spec 096, item 5) e registra no histórico quantos entraram.
// Pasta arquivada, alheia ou sem processamento autorizado não recebe nada (devolve 0).
func AnexarImportados(ctx context.Context, b Transacional, tenant, cliente pgtype.UUID, a Autor, midias []MidiaImportada) (int, error) {
	if len(midias) == 0 {
		return 0, nil
	}
	ok, err := ClienteAutorizado(ctx, b, tenant, cliente)
	if err != nil || !ok {
		return 0, err
	}
	ids, nomes := make([]pgtype.UUID, len(midias)), make([]string, len(midias))
	for i, m := range midias {
		ids[i], nomes[i] = m.MidiaID, m.Nome
	}
	var novos int
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sqlAnexarImportados, tenant, cliente, ids, nomes, a.UsuarioID)
		if err != nil {
			return fmt.Errorf("anexar importados: %w", err)
		}
		if novos = int(tag.RowsAffected()); novos == 0 {
			return nil
		}
		return registrarHistorico(ctx, tx, tenant, cliente, a, "importados_vinculados", nil,
			map[string]string{"resumo": fmt.Sprintf("%d arquivos importados vinculados", novos)})
	})
	if err != nil {
		return 0, err
	}
	return novos, nil
}

// ClienteAutorizado diz se a pasta é do escritório, está ativa e tem processamento autorizado (spec 096, item 19).
func ClienteAutorizado(ctx context.Context, b Banco, tenant, cliente pgtype.UUID) (bool, error) {
	var ok bool
	err := b.QueryRow(ctx, `SELECT processamento_autorizado FROM clientes
		WHERE tenant_id = $1 AND id = $2 AND arquivado_em IS NULL`, tenant, cliente).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("cliente autorizado: %w", err)
	}
	return ok, nil
}
