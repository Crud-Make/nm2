package conhecimento

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// buscarSoPorPalavra responde sem o provedor de embedding (cenário 20): menções ao ID no topo e trechos por palavra, com
// os mesmos filtros, nota 0 e sem melhor nota. Sem trecho, volta a falha do provedor: a base não foi consultada por
// inteiro, e lista vazia diria "não encontrei". Busca cancelada ou outro erro segue como erro.
func (s *Servico) buscarSoPorPalavra(ctx context.Context, b *busca, falha error) (Resultado, error) {
	if ctx.Err() != nil || !errors.Is(falha, ErrSemChave) && !errors.Is(falha, errProvedorFora) {
		return Resultado{}, falha
	}
	slog.WarnContext(ctx, "conhecimento: busca só por palavra", "tenant_id", b.tenant.String(), "erro", falha)
	q, k := db.New(s.pool), int32(b.limite) //nolint:gosec // limite cortado em 10
	if err := b.buscarPalavras(ctx, q, k); err != nil {
		return Resultado{}, err
	}
	if err := b.buscarMencoes(ctx, q, k); err != nil {
		return Resultado{}, err
	}
	itens := semRepetir(append(b.mencoes, b.porPalavra...))
	if len(itens) == 0 {
		return Resultado{}, falha
	}
	itens = itens[:min(len(itens), b.limite)]
	for i := range itens {
		itens[i].Nota = 0 // a menção vem com 1, que aqui passaria por acerto medido
	}
	return Resultado{Itens: itens, Limiar: Limiar, SoPorPalavra: true}, nil
}
