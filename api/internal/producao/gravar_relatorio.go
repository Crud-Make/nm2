package producao

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GravarRelatorio grava em rascunho o texto que a pessoa aceitou no cartão do Caco (spec 111, item 4), sem chamar o
// modelo; a mesma chave devolve o já gravado. Cliente ou processo de outro escritório é recusado.
func GravarRelatorio(ctx context.Context, b *pgxpool.Pool, nomes Nomes, tenant pgtype.UUID, p PedidoRedigir, texto string) (Documento, error) {
	if conferirPedidoRedigir(p) != nil || vazioOuLongo(texto, maxConteudo) || p.ChaveIdempotencia == "" {
		return Documento{}, ErrPedidoInvalido
	}
	valores, err := valoresDaPasta(ctx, b, nomes, tenant, Pedido{ClienteID: p.ClienteID, ProcessoID: p.ProcessoID, AutorID: p.AutorID}, time.Now())
	if err != nil {
		return Documento{}, err
	}
	return (&IAJuridica{Banco: b, Nomes: nomes}).gravarRedigido(ctx, tenant, p, valores, texto)
}
