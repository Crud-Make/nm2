package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// chaveSQL é a chave do conteúdo normalizado (spec 091, 2ª rodada), a mesma da chaveDeConteudo da busca: tarefa_id
// (ou vazio) + ':' + o corpo (corpoDoTrecho: sem "[Tarefa x] título" e sem a "Lista: <nome>" logo abaixo), em minúsculas
// e sem espaço. A classe é a do unicode.IsSpace do Go: o \s do Postgres deixa o NBSP, o U+0085 e o U+202F. O ID do
// cabeçalho já vai no formato do corte pelo marcador ([A-Za-z0-9_-]+). Duas tarefas com o mesmo corpo não se juntam.
const chaveSQL = `md5(coalesce(t.tarefa_id, '') || ':' || regexp_replace(lower(regexp_replace(t.conteudo,
	'^\[Tarefa [A-Za-z0-9_-]+\][^\n]*(\n|$)(Lista: [^\n]*(\n|$))?', '')),
	'[\u0009-\u000d\u0020\u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]', '', 'g'))`

// maxExemplosDeDuplicidade é o teto do contrato (ValidacaoFragmentos.duplicidades.exemplos).
const maxExemplosDeDuplicidade = 20

// Duplicidades é o mesmo conteúdo em mais de uma fonte ativa do escritório.
type Duplicidades struct {
	TarefasEmVariasFontes int                  `json:"tarefasEmVariasFontes"`
	TrechosRepetidos      int                  `json:"trechosRepetidos"`
	Exemplos              []ExemploDuplicidade `json:"exemplos"`
}

// ExemploDuplicidade é uma tarefa com trecho em mais de uma fonte (Trechos: os dela nessas fontes) ou um conteúdo sem
// tarefa repetido entre fontes (Tarefa vazia; Trechos: as cópias).
type ExemploDuplicidade struct {
	Tarefa  string   `json:"tarefa,omitempty"`
	Fontes  []string `json:"fontes"`
	Trechos int      `json:"trechos"`
}

// Duplicidades conta, nos trechos ativos (fonte não arquivada, versão ativa), as tarefas com trecho em mais de uma
// fonte e os trechos cuja chave aparece em outra fonte; os exemplos vêm do maior para o menor. Cada linha traz os dois
// totais, calculados antes do LIMIT; sem linha não há repetição.
func (s *Servico) Duplicidades(ctx context.Context, tenant pgtype.UUID) (Duplicidades, error) {
	d := Duplicidades{Exemplos: []ExemploDuplicidade{}}
	rows, err := s.pool.Query(ctx, `WITH ativos AS (
			SELECT t.fonte_id, f.nome, t.tarefa_id, `+chaveSQL+` AS chave FROM trechos_conhecimento t
			JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
			WHERE t.tenant_id = $1 AND f.estado <> 'arquivada'),
		repetidas AS (SELECT chave FROM ativos GROUP BY chave HAVING count(DISTINCT fonte_id) > 1),
		grupos AS (
			SELECT tarefa_id, array_agg(DISTINCT nome ORDER BY nome) AS fontes, count(*) AS trechos FROM ativos
			WHERE tarefa_id IS NOT NULL GROUP BY tarefa_id HAVING count(DISTINCT fonte_id) > 1
			UNION ALL
			SELECT NULL, array_agg(DISTINCT nome ORDER BY nome), count(*) FROM ativos
			WHERE tarefa_id IS NULL AND chave IN (SELECT chave FROM repetidas) GROUP BY chave)
		SELECT coalesce(tarefa_id, ''), fontes, trechos::integer,
			(count(*) FILTER (WHERE tarefa_id IS NOT NULL) OVER ())::integer,
			(SELECT count(*) FROM ativos WHERE chave IN (SELECT chave FROM repetidas))::integer
		FROM grupos ORDER BY trechos DESC, tarefa_id NULLS LAST, fontes LIMIT $2`, tenant, maxExemplosDeDuplicidade)
	if err != nil {
		return d, fmt.Errorf("duplicidades: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var e ExemploDuplicidade
		if err := rows.Scan(&e.Tarefa, &e.Fontes, &e.Trechos, &d.TarefasEmVariasFontes, &d.TrechosRepetidos); err != nil {
			return d, fmt.Errorf("duplicidades: %w", err)
		}
		d.Exemplos = append(d.Exemplos, e)
	}
	if err := rows.Err(); err != nil {
		return d, fmt.Errorf("duplicidades: %w", err)
	}
	return d, nil
}
