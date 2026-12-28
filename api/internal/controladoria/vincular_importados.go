package controladoria

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"
)

// sqlVincularImportados liga à pasta as fontes importadas (ClickUp, Drive) e as mídias (anexos do chat) que citam o
// nome normalizado (2+ palavras) ou o CPF/CNPJ do cliente. Não sobrescreve vínculo, não duplica hash, não apaga nada. O
// anexo de tarefa de espaço privado (055-A1) não entra: a pasta é aberta a toda a equipe.
var sqlVincularImportados = `WITH c AS (
  SELECT ` + fmt.Sprintf(nomeNormalizado, "nome") + ` AS n, regexp_replace(coalesce(cpf_cnpj, ''), '\D', '', 'g') AS d
  FROM clientes WHERE tenant_id = $1 AND id = $2 AND processamento_autorizado),
f AS (
  UPDATE fontes_conhecimento x SET cliente_id = $2 FROM c
  WHERE x.tenant_id = $1 AND x.cliente_id IS NULL AND x.estado <> 'arquivada' AND ` + sqlForaDoCanal + `
    AND ((c.n LIKE '% %' AND strpos(` + fmt.Sprintf(nomeNormalizado, "x.nome || ' ' || coalesce(x.nome_arquivo, '') || ' ' || x.texto") + `, c.n) > 0)
      OR (length(c.d) >= 11 AND strpos(regexp_replace(x.texto, '\D', '', 'g'), c.d) > 0))
  RETURNING 1),
m AS (
  INSERT INTO anexos_cliente (tenant_id, cliente_id, nome, midia_id, origem, hash_arquivo)
  SELECT $1, $2, coalesce(nullif(btrim(m.nome_arquivo), ''), 'arquivo importado'), m.id, 'importacao', m.sha256
  FROM midias m, c
  WHERE m.tenant_id = $1 AND m.estado = 'disponivel'
    AND ((c.n LIKE '% %' AND strpos(` + fmt.Sprintf(nomeNormalizado, "coalesce(m.nome_arquivo, '') || ' ' || m.legenda") + `, c.n) > 0)
      OR (length(c.d) >= 11 AND strpos(regexp_replace(m.legenda, '\D', '', 'g'), c.d) > 0))
    AND NOT EXISTS (SELECT 1 FROM anexos_cliente a WHERE a.tenant_id = $1
      AND (a.midia_id = m.id OR (a.cliente_id = $2 AND a.hash_arquivo = m.sha256)))
    AND NOT EXISTS (SELECT 1 FROM tarefas_anexos ta
      JOIN tarefas t ON t.tenant_id = ta.tenant_id AND t.id = ta.tarefa_id
      JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
      WHERE ta.tenant_id = $1 AND ta.midia_id = m.id AND e.privado)
  ON CONFLICT DO NOTHING
  RETURNING 1)
SELECT (SELECT count(*) FROM f) + (SELECT count(*) FROM m)`

// VincularImportados (nada com o cliente travado, ver processamento.go) liga à pasta os arquivos importados que citam o cliente e registra "N arquivos importados vinculados".
func VincularImportados(ctx context.Context, b Transacional, tenant, cliente pgtype.UUID, a Autor) (int64, error) {
	var n int64
	if err := b.QueryRow(ctx, sqlVincularImportados, tenant, cliente).Scan(&n); err != nil {
		return 0, fmt.Errorf("vincular importados: %w", err)
	}
	if n == 0 {
		return 0, nil
	}
	return n, registrarHistorico(ctx, b, tenant, cliente, a, "importados_vinculados", nil,
		map[string]string{"resumo": fmt.Sprintf("%d arquivos importados vinculados", n)})
}

// vincularSemFalhar roda depois de criar a pasta: a pasta já existe, então falha aqui só vai para o log.
func vincularSemFalhar(ctx context.Context, b Transacional, tenant, cliente pgtype.UUID, a Autor) {
	if _, err := VincularImportados(ctx, b, tenant, cliente, a); err != nil {
		slog.ErrorContext(ctx, "vincular_importados", "tenant_id", tenant.String(), "cliente_id", cliente.String(), "erro", err)
	}
}
