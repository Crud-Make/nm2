package busca

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// sqlBusca lê, só para leitura e sempre pelo tenant, contatos, processos, mensagens e tarefas (spec 056, Dados).
// Exceção de leitura às tabelas de outros módulos (spec 056, Riscos): fora do sqlc porque o api/sqlc.yaml é do núcleo
// (decisão 020); renomear coluna dessas tabelas só quebra aqui no teste de banco.
// Tarefa de espaço privado só para gestor, administrador ($4) ou membro do espaço ($5), a regra do ClickNM (spec 055-A1).
const sqlBusca = `
(SELECT 'contato' AS tipo, c.id::text, c.nome AS titulo, c.nome || ' ' || c.id_externo AS texto,
        NULL::text AS ref_id, c.criado_em AS quando
   FROM contatos c
  WHERE c.tenant_id = $1 AND (c.nome ILIKE ANY ($2::text[]) OR c.id_externo ILIKE ANY ($2::text[]))
  ORDER BY c.criado_em DESC LIMIT $3)
UNION ALL
(SELECT 'processo', p.id::text, p.numero_cnj, p.numero_cnj || ' ' || coalesce(c.nome, ''),
        p.contato_id::text, p.criado_em
   FROM processos p
   LEFT JOIN contatos c ON c.tenant_id = p.tenant_id AND c.id = p.contato_id
  WHERE p.tenant_id = $1 AND (p.numero_cnj ILIKE ANY ($2::text[]) OR c.nome ILIKE ANY ($2::text[]))
  ORDER BY p.criado_em DESC LIMIT $3)
UNION ALL
(SELECT 'mensagem', m.id::text, c.nome, x.texto, cv.contato_id::text, m.enviada_em
   FROM mensagens m
   JOIN conversas cv ON cv.tenant_id = m.tenant_id AND cv.id = m.conversa_id
   JOIN contatos c ON c.tenant_id = cv.tenant_id AND c.id = cv.contato_id
  CROSS JOIN LATERAL (SELECT CASE jsonb_typeof(m.conteudo -> 'text')
                               WHEN 'string' THEN m.conteudo ->> 'text'
                               WHEN 'object' THEN m.conteudo -> 'text' ->> 'body' END AS texto) x
  WHERE m.tenant_id = $1 AND x.texto ILIKE ANY ($2::text[])
  ORDER BY m.enviada_em DESC LIMIT $3)
UNION ALL
(SELECT 'tarefa', t.id::text, t.descricao, t.descricao, NULL::text, t.criada_em
   FROM tarefas t
  WHERE t.tenant_id = $1 AND t.descricao ILIKE ANY ($2::text[])
    AND ($4::boolean OR NOT EXISTS (SELECT 1 FROM listas l
         JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
        WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
          AND NOT EXISTS (SELECT 1 FROM espacos_membros em
                           WHERE em.tenant_id = e.tenant_id AND em.espaco_id = e.id AND em.usuario_id = $5::uuid)))
  ORDER BY t.criada_em DESC LIMIT $3)`

// procurar roda a consulta com os termos como padrões ILIKE escapados.
func (b *Busca) procurar(ctx context.Context, quem sessao.Identidade, termos []string, porTipo int) ([]Resultado, error) {
	padroes := make([]string, len(termos))
	for i, t := range termos {
		padroes[i] = "%" + escapar(t) + "%"
	}
	linhas, err := b.Pool.Query(ctx, sqlBusca, quem.TenantID, padroes, porTipo,
		quem.Papel == sessao.Gestor || quem.Papel == sessao.Admin, quem.UsuarioID)
	if err != nil {
		return nil, fmt.Errorf("busca: consultar: %w", err)
	}
	defer linhas.Close()
	out := []Resultado{}
	for linhas.Next() {
		var r Resultado
		var texto string
		var quando time.Time
		if err := linhas.Scan(&r.Tipo, &r.ID, &r.Titulo, &texto, &r.RefID, &quando); err != nil {
			return nil, fmt.Errorf("busca: ler linha: %w", err)
		}
		q := quando.UTC().Format(time.RFC3339)
		r.Quando, r.Trecho = &q, recortar(texto, termos)
		out = append(out, r)
	}
	if err := linhas.Err(); err != nil {
		return nil, fmt.Errorf("busca: ler linhas: %w", err)
	}
	return out, nil
}

// escapar tira o poder de curinga do % e do _ que a pessoa digitou.
func escapar(t string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(t)
}
