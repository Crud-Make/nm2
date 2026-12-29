package conhecimento

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// transacaoDesfeita é a base do teste de volume: nada fica no banco, que os pacotes dividem.
func transacaoDesfeita(t *testing.T, b base) pgx.Tx {
	t.Helper()
	tx, err := b.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	return tx
}

func rodar(t *testing.T, tx pgx.Tx, sql string, args ...any) {
	t.Helper()
	if _, err := tx.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
}

// fonteGerada cria por SQL uma fonte com a versão velha e a ativa, cada uma com n trechos do texto; o vetor deles tem
// lado (1 perto da pergunta, -1 longe) na primeira dimensão e ruído em outras oito.
func fonteGerada(t *testing.T, tx pgx.Tx, quem sessao.Identidade, nome, texto string, lado, n int) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := tx.QueryRow(t.Context(), `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, estado, hash_conteudo, criada_por)
		VALUES ($1, $2, 'documento', 'pronta', 'h', $3) RETURNING id`, quem.TenantID, nome, quem.UsuarioID).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	rodar(t, tx, `INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo, trechos)
		SELECT $1, $2, numero, $3, 'h', $4 FROM generate_series(1, 2) numero`, quem.TenantID, id, embedding.Modelo, n)
	rodar(t, tx, `UPDATE fontes_conhecimento f SET versao_ativa_id = v.id FROM versoes_conhecimento v
		WHERE f.id = $1 AND v.fonte_id = f.id AND v.numero = 2`, id)
	rodar(t, tx, `INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding)
		SELECT v.tenant_id, v.id, v.fonte_id, p, $2 || ' versão ' || v.numero || ' parte ' || p,
			(ARRAY[$3::int, random(), random(), random(), random(), random(), random(), random(), random()]::real[]
				|| array_fill(0::real, ARRAY[1527]))::public.vector
		FROM versoes_conhecimento v, generate_series(1, $4::int) p WHERE v.fonte_id = $1`, id, texto, lado, n)
	return id
}

func buscaDe(quem sessao.Identidade, pergunta string, muda func(*busca)) *busca {
	v := make([]float32, embedding.Dimensoes)
	v[0] = 1
	b := &busca{tenant: quem.TenantID, areas: []string{}, pergunta: pergunta, vetor: vetorTexto(v), limite: 10, fonteDe: map[string]pgtype.UUID{}}
	if muda != nil {
		muda(b)
	}
	return b
}

// buscaPorPalavraAntiga é a BuscarTrechosPorPalavra de antes da UNION, com o mesmo desempate da nova.
const buscaPorPalavraAntiga = `WITH consulta AS (
    SELECT NULLIF(replace(plainto_tsquery('portuguese', translate(lower($1::text),
        'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc'))::text, '&', '|'), '')::tsquery AS q
)
SELECT f.nome || ' | ' || t.conteudo
FROM trechos_conhecimento t
CROSS JOIN consulta c
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
JOIN versoes_conhecimento v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id
WHERE t.tenant_id = $2 AND f.estado <> 'arquivada' AND v.modelo_embedding = $3
  AND c.q IS NOT NULL
  AND (to_tsvector('portuguese', translate(lower(t.conteudo), 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')) @@ c.q
       OR to_tsvector('portuguese', translate(lower(f.nome), 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')) @@ c.q)
  AND ($4::uuid IS NULL OR NOT f.interno AND f.id IN (
      SELECT fa.fonte_id FROM fontes_agente fa WHERE fa.tenant_id = $2 AND fa.agente_id = $4::uuid))
  AND ($5::uuid IS NULL OR f.cliente_id = $5::uuid)
  AND ($6::boolean OR NOT f.restrita_direcao)
  AND ($6::boolean OR cardinality(f.areas) = 0 OR f.areas && $7::text[])
  AND (NOT $8::boolean OR f.id IN (SELECT bc.fonte_id FROM bases_canal_conhecimento bc WHERE bc.tenant_id = $2))
  AND ($9::uuid[] IS NULL OR f.id = ANY ($9::uuid[]))
ORDER BY ts_rank_cd(to_tsvector('portuguese', translate(lower(f.nome || ' ' || t.conteudo),
    'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')), c.q) DESC, t.id
LIMIT $10`

func TestBuscaPorPalavraIgualAAntiga(t *testing.T) {
	b := novaBase(t)
	ctx, tx := t.Context(), transacaoDesfeita(t, b)
	texto := "Os honorários seguem a tabela"
	fontes := map[string]pgtype.UUID{}
	for _, nome := range []string{"Aberta", "Arquivada", "Restrita", "Jurídico", "Cliente", "Canal", "Interna", "Outro modelo"} {
		fontes[nome] = fonteGerada(t, tx, b.a, nome, texto, 1, 2)
	}
	fontes["nome"] = fonteGerada(t, tx, b.a, "Honorário de êxito", "Percentual por fase", 1, 2)
	fonteGerada(t, tx, b.a, "Sem o termo", "Endereço do fórum", 1, 2)
	fonteGerada(t, tx, b.b, "Honorários do B", texto, 1, 2)
	rodar(t, tx, "UPDATE fontes_conhecimento SET estado = 'arquivada' WHERE id = $1", fontes["Arquivada"])
	rodar(t, tx, "UPDATE fontes_conhecimento SET restrita_direcao = true WHERE id = $1", fontes["Restrita"])
	rodar(t, tx, "UPDATE fontes_conhecimento SET areas = '{juridico}' WHERE id = $1", fontes["Jurídico"])
	rodar(t, tx, "UPDATE fontes_conhecimento SET interno = false WHERE id = ANY ($1)", []pgtype.UUID{fontes["Aberta"], fontes["nome"]})
	rodar(t, tx, "UPDATE versoes_conhecimento SET modelo_embedding = 'outro' WHERE fonte_id = $1", fontes["Outro modelo"])
	var cliente, agenteID pgtype.UUID
	if err := tx.QueryRow(ctx, `WITH c AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente Fictício') RETURNING id)
		UPDATE fontes_conhecimento SET cliente_id = (SELECT id FROM c) WHERE id = $2 RETURNING cliente_id`, b.a.TenantID, fontes["Cliente"]).Scan(&cliente); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, "SELECT id FROM agentes WHERE tenant_id = $1", b.a.TenantID).Scan(&agenteID); err != nil {
		t.Fatal(err)
	}
	rodar(t, tx, "INSERT INTO fontes_agente (tenant_id, agente_id, fonte_id) SELECT $1, $2, unnest($3::uuid[])",
		b.a.TenantID, agenteID, []pgtype.UUID{fontes["Aberta"], fontes["Interna"], fontes["nome"]})
	rodar(t, tx, `WITH k AS (INSERT INTO tokens_canal_conhecimento (tenant_id, nome, hash, criado_por)
			VALUES ($1, 'Claude', sha256(uuidv7()::text::bytea), $3) RETURNING id)
		INSERT INTO bases_canal_conhecimento (tenant_id, chave, fonte_id, hash_conteudo, token_id)
		SELECT $1, 'base', $2, repeat('a', 64), id FROM k`, b.a.TenantID, fontes["Canal"], b.a.UsuarioID)

	casos := []struct {
		nome, pergunta string
		muda           func(*busca)
		quer           int // trechos: 2 por fonte que a busca vê
	}{
		{"equipe", "HONORARIOS de exito", nil, 10},
		{"direção", "honorários", func(b *busca) { b.direcao = true }, 14},
		{"área", "honorários", func(b *busca) { b.areas = []string{"juridico"} }, 12},
		{"cliente", "honorários", func(b *busca) { b.cliente = cliente }, 2},
		{"agente", "honorários", func(b *busca) { b.agente = agenteID }, 4},
		{"canal", "honorários", func(b *busca) { b.soCanal = true }, 2},
		{"fontes", "honorários", func(b *busca) { b.fontes = []pgtype.UUID{fontes["nome"], fontes["Restrita"]} }, 2},
		{"só o nome da fonte", "êxito", nil, 2},
		{"só stopword", "de para o", nil, 0},
		{"nada", "inexistente", nil, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			bu := buscaDe(b.a, c.pergunta, c.muda)
			linhas, err := tx.Query(ctx, buscaPorPalavraAntiga, bu.pergunta, bu.tenant, embedding.Modelo, bu.agente, bu.cliente,
				bu.direcao, bu.areas, bu.soCanal, bu.fontes, 100)
			if err != nil {
				t.Fatal(err)
			}
			antiga, err := pgx.CollectRows(linhas, pgx.RowTo[string])
			if err != nil {
				t.Fatal(err)
			}
			if err := bu.buscarPalavras(ctx, db.New(tx), 100); err != nil {
				t.Fatal(err)
			}
			var nova []string
			for _, tr := range bu.porPalavra {
				nova = append(nova, tr.Fonte+" | "+tr.Conteudo)
			}
			if len(nova) != c.quer || !slices.Equal(nova, antiga) {
				t.Errorf("nova (%d, quer %d) = %v\nantiga (%d) = %v", len(nova), c.quer, nova, len(antiga), antiga)
			}
		})
	}
}

// comPlano anota, antes de cada BuscarTrechos, se o plano dela usa o HNSW.
type comPlano struct {
	pgx.Tx
	hnsw []bool
}

func (c *comPlano) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if strings.HasPrefix(sql, "-- name: BuscarTrechos :many") {
		linhas, err := c.Tx.Query(ctx, "EXPLAIN "+sql, args...)
		if err != nil {
			return nil, fmt.Errorf("explain: %w", err)
		}
		plano, err := pgx.CollectRows(linhas, pgx.RowTo[string])
		if err != nil {
			return nil, fmt.Errorf("explain: %w", err)
		}
		c.hnsw = append(c.hnsw, strings.Contains(strings.Join(plano, "\n"), "ix_trechos_conhecimento_embedding"))
	}
	return c.Tx.Query(ctx, sql, args...)
}

// A busca na base inteira vai pelo HNSW e a filtrada pelo plano exato, na mesma conexão e em qualquer ordem. Se o HNSW
// não chega ao que a pessoa vê (tudo que está perto é restrito), a busca se refaz pelo exato e não perde trecho.
func TestBuscaPorSentidoEscolheOPlano(t *testing.T) {
	b := novaBase(t)
	ctx, tx := t.Context(), &comPlano{Tx: transacaoDesfeita(t, b)}
	restrita := fonteGerada(t, tx, b.a, "Restrita", "Perto da pergunta", 1, 500)
	aberta := fonteGerada(t, tx, b.a, "Aberta", "Longe da pergunta", -1, 100)
	rodar(t, tx, "UPDATE fontes_conhecimento SET restrita_direcao = true WHERE id = $1", restrita)
	rodar(t, tx, "ANALYZE fontes_conhecimento, versoes_conhecimento, trechos_conhecimento")
	q := db.New(tx)
	if err := q.LigarBuscaIterativa(ctx); err != nil {
		t.Fatal(err)
	}
	rodar(t, tx, "SET LOCAL hnsw.max_scan_tuples = 200") // a pessoa vê 100 de 1.200, todos depois do limite do índice

	casos := []struct {
		nome, fonte string
		muda        func(*busca)
		hnsw        []bool
	}{
		{"ampla", "Restrita", func(b *busca) { b.direcao = true }, []bool{true}},
		{"só essas fontes", "Aberta", func(b *busca) { b.fontes = []pgtype.UUID{aberta} }, []bool{false}},
		{"ampla de quem vê pouco", "Aberta", nil, []bool{true, false}},
	}
	for range 7 { // além das 5 vezes em que o Postgres passaria ao plano genérico, guardado na conexão
		for _, c := range casos {
			tx.hnsw = nil
			bu := buscaDe(b.a, "pergunta", c.muda)
			if err := bu.buscarSentido(ctx, q, 10); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(tx.hnsw, c.hnsw) {
				t.Errorf("%s: usou o HNSW = %v, quer %v", c.nome, tx.hnsw, c.hnsw)
			}
			if len(bu.porSentido) != 10 || slices.ContainsFunc(bu.porSentido, func(tr Trecho) bool { return tr.Fonte != c.fonte }) {
				t.Errorf("%s: %d trechos, quer 10 de %s: %+v", c.nome, len(bu.porSentido), c.fonte, bu.porSentido)
			}
		}
	}
	for _, c := range []func(*busca){
		func(b *busca) { b.agente = aberta }, func(b *busca) { b.cliente = aberta }, func(b *busca) { b.soCanal = true },
	} { // sem nenhuma fonte nesses filtros: basta o plano
		tx.hnsw = nil
		if err := buscaDe(b.a, "pergunta", c).buscarSentido(ctx, q, 10); err != nil || !slices.Equal(tx.hnsw, []bool{false}) {
			t.Errorf("filtrada: usou o HNSW = %v (%v), quer só o exato", tx.hnsw, err)
		}
	}
}
