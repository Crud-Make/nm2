package drive

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// visao é o que quem pede vê do acervo: a direção (admin) tudo; o resto, a fonte sem área e a das próprias áreas, sem o
// cliente com processamento travado.
type visao struct {
	direcao  bool
	areas    []string
	travados conhecimento.Travados
}

func visaoDe(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade) (visao, error) {
	return lerVisao(ctx, pool, quem.TenantID, quem.Papel == sessao.Admin, append([]string{}, quem.Areas...)) // não nulo: o SQL compara com &&
}

// visaoDasMarcas é a de quem só manda o tenant: vale o que conhecimento.ComDirecao e ComAreas puseram no ctx.
func visaoDasMarcas(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) (visao, error) {
	return lerVisao(ctx, pool, tenant, conhecimento.DaDirecao(ctx), conhecimento.AreasDe(ctx))
}

func lerVisao(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, direcao bool, areas []string) (visao, error) {
	travados, err := conhecimento.LerTravados(ctx, pool, tenant, direcao)
	return visao{direcao, areas, travados}, err
}

// sqlVisivel é o filtro de conhecimento/queries.sql BuscarTrechos, com a visão em $3 (direção), $4 (áreas) e $5 (clientes
// travados).
const sqlVisivel = `($3::boolean OR NOT f.restrita_direcao) AND ($3::boolean OR cardinality(f.areas) = 0 OR f.areas && $4::text[])
	AND NOT coalesce(f.cliente_id = ANY ($5::uuid[]), false)`

// avisoTravado entra no lugar do trecho da tarefa de cliente travado, no arquivo que junta tarefas de vários clientes.
const avisoTravado = "[tarefa de cliente com processamento travado: só a direção vê]"
