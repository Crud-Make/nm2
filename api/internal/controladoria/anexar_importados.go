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

// AnexarImportados põe na pasta os anexos importados (spec 100, item 5) e registra no histórico quantos entraram.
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

// sqlTrocarImportado põe a mídia nova ($4) na linha da velha ($3) e devolve a pasta dela. O nome só acompanha se ainda é o
// que a importação deu. Com o mesmo conteúdo já em outro arquivo da pasta a linha fica sem hash, que o índice da 0202 não
// repete. A versão muda porque a tela guarda a prévia por ela.
const sqlTrocarImportado = `UPDATE anexos_cliente a SET midia_id = n.id, versao = a.versao + 1,
  nome = CASE WHEN a.nome = btrim(v.nome_arquivo) THEN btrim(n.nome_arquivo) ELSE a.nome END,
  hash_arquivo = CASE WHEN EXISTS (SELECT 1 FROM anexos_cliente o WHERE o.tenant_id = a.tenant_id
    AND o.cliente_id = a.cliente_id AND o.hash_arquivo = n.sha256 AND o.id <> a.id) THEN NULL ELSE n.sha256 END
FROM midias v, midias n
WHERE a.tenant_id = $1 AND ($2::uuid IS NULL OR a.cliente_id = $2) AND a.midia_id = $3 AND a.origem = 'importacao'
  AND v.tenant_id = a.tenant_id AND v.id = a.midia_id AND n.tenant_id = a.tenant_id AND n.id = $4
RETURNING a.cliente_id`

// TrocarImportados atualiza, na transação de quem guardou as mídias novas (velha → nova), os arquivos que a importação já
// pôs na pasta (spec 100, item 12), e registra no histórico quantos. Sem cliente, troca na pasta em que o arquivo estiver;
// com cliente, só na dele: o Doc que mudou de cliente não leva conteúdo novo à pasta do antigo.
func TrocarImportados(ctx context.Context, tx pgx.Tx, tenant, cliente pgtype.UUID, a Autor, novas map[pgtype.UUID]pgtype.UUID) error {
	trocados := map[pgtype.UUID]int{}
	for velha, nova := range novas {
		var pasta pgtype.UUID
		err := tx.QueryRow(ctx, sqlTrocarImportado, tenant, cliente, velha, nova).Scan(&pasta)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return fmt.Errorf("trocar importado: %w", err)
		}
		trocados[pasta]++
	}
	for pasta, n := range trocados {
		if err := registrarHistorico(ctx, tx, tenant, pasta, a, "importados_atualizados", nil,
			map[string]string{"resumo": fmt.Sprintf("%d arquivos importados atualizados", n)}); err != nil {
			return err
		}
	}
	return nil
}

// ClienteAutorizado diz se a pasta é do escritório, está ativa e tem processamento autorizado (spec 100, item 19).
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
