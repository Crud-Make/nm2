package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
)

// comentarioNoNM é um comentário da tarefa (tarefas_comentarios, 0135:166): n é a posição na ordem de todos e
// respostaDe o n do comentário-pai.
type comentarioNoNM struct {
	N          int       `json:"n"`
	RespostaDe int       `json:"respostaDe,omitempty"`
	Autor      string    `json:"autor,omitempty"`
	Em         time.Time `json:"em"`
	Texto      string    `json:"texto"`
}

// anexoNoNM é um anexo da tarefa (tarefas_anexos, 0135:207); gravadoEm é a data da gravação no NM, que no anexo
// importado é a da importação.
type anexoNoNM struct {
	Nome      string    `json:"nome"`
	GravadoEm time.Time `json:"gravadoEm"`
}

// mudancaNoNM é uma linha do histórico gravado no NM (tarefas_historico, 0135:228), antes e depois como o JSON gravado.
type mudancaNoNM struct {
	Campo  string    `json:"campo"`
	Antes  string    `json:"antes,omitempty"`
	Depois string    `json:"depois,omitempty"`
	Autor  string    `json:"autor,omitempty"`
	Fonte  string    `json:"fonte"`
	Em     time.Time `json:"em"`
}

// Itens da tarefa do mais recente para o mais antigo, com o total na última coluna (a janela conta antes do LIMIT).
const (
	sqlComentariosNoNM = `WITH c AS (
			SELECT id, pai_id, autor_id, texto, criado_em, row_number() OVER (ORDER BY criado_em, id) AS n,
				count(*) OVER () AS total
			FROM tarefas_comentarios WHERE tenant_id = $1 AND tarefa_id = $2)
		SELECT c.n, coalesce(p.n, 0), coalesce(u.nome, ''), c.criado_em, c.texto, c.total
		FROM c LEFT JOIN c p ON p.id = c.pai_id
		LEFT JOIN usuarios u ON u.tenant_id = $1 AND u.id = c.autor_id
		ORDER BY c.n DESC LIMIT $3`
	sqlAnexosNoNM = `SELECT nome, criado_em, count(*) OVER () FROM tarefas_anexos
		WHERE tenant_id = $1 AND tarefa_id = $2 ORDER BY criado_em DESC, id DESC LIMIT $3`
	sqlHistoricoNoNM = `SELECT h.campo, coalesce(h.antes::text, ''), coalesce(h.depois::text, ''), coalesce(u.nome, ''),
			h.fonte, h.em, count(*) OVER ()
		FROM tarefas_historico h LEFT JOIN usuarios u ON u.tenant_id = h.tenant_id AND u.id = h.autor_id
		WHERE h.tenant_id = $1 AND h.tarefa_id = $2 ORDER BY h.em DESC, h.id DESC LIMIT $3`
)

// maisRecentes lê até maxItensDaTarefa itens da tarefa, do mais recente para o mais antigo, fica com os que cabem
// inteiros na cota e devolve em ordem cronológica, com quantos ficaram de fora do total.
func maisRecentes[T any](ctx context.Context, pool *pgxpool.Pool, sql string, tenant, tarefa pgtype.UUID, cota *cotaDeTexto,
	ler func(scan func(...any) error) (item T, total int, texto string, err error)) ([]T, int, error) {
	rows, err := pool.Query(ctx, sql, tenant, tarefa, maxItensDaTarefa)
	if err != nil {
		return nil, 0, fmt.Errorf("itens da tarefa: %w", err)
	}
	defer rows.Close()
	itens, total, cheia := []T{}, 0, false
	for rows.Next() {
		item, n, texto, err := ler(rows.Scan)
		if err != nil {
			return nil, 0, fmt.Errorf("itens da tarefa: %w", err)
		}
		total, cheia = n, cheia || !cota.cabe(texto)
		if !cheia {
			itens = append(itens, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("itens da tarefa: %w", err)
	}
	slices.Reverse(itens)
	return itens, total - len(itens), nil
}

// lerComentario lê o comentário mascarado, o total e o texto que conta na cota.
func lerComentario(scan func(...any) error) (comentarioNoNM, int, string, error) {
	var c comentarioNoNM
	var total int
	err := scan(&c.N, &c.RespostaDe, &c.Autor, &c.Em, &c.Texto, &total)
	c.Autor, c.Texto = conhecimento.MascararCredenciais(c.Autor), conhecimento.MascararCredenciais(c.Texto)
	return c, total, c.Texto, err
}

// lerAnexo lê o anexo com o nome mascarado, o total e o nome, que conta na cota.
func lerAnexo(scan func(...any) error) (anexoNoNM, int, string, error) {
	var a anexoNoNM
	var total int
	err := scan(&a.Nome, &a.GravadoEm, &total)
	a.Nome = conhecimento.MascararCredenciais(a.Nome)
	return a, total, a.Nome, err
}

// lerMudanca lê a mudança mascarada, o total e o antes e depois, que contam na cota.
func lerMudanca(scan func(...any) error) (mudancaNoNM, int, string, error) {
	var h mudancaNoNM
	var total int
	err := scan(&h.Campo, &h.Antes, &h.Depois, &h.Autor, &h.Fonte, &h.Em, &total)
	m := conhecimento.MascararCredenciais
	h.Campo, h.Antes, h.Depois, h.Autor = m(h.Campo), m(h.Antes), m(h.Depois), m(h.Autor)
	return h, total, h.Antes + h.Depois, err
}
