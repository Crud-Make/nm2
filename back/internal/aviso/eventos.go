package aviso

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// EventoResolvido sai no barramento (spec 043-B) na transação que resolveu o aviso, à mão ou sozinho.
var EventoResolvido = eventos.Declarar("aviso.resolvido.v1")

// resolvido é a linha que as queries de resolver devolvem.
type resolvido = struct {
	TenantID    pgtype.UUID
	ID          pgtype.UUID
	ResolvidoEm pgtype.Timestamptz
}

// publicarResolvidos publica um evento por aviso resolvido num lote só, cada um no tenant dele (o lote da troca
// cruza tenants). O aviso reaberto pode ser resolvido de novo: a chave é o id com o instante em que resolveu.
func publicarResolvidos[R ~struct {
	TenantID    pgtype.UUID
	ID          pgtype.UUID
	ResolvidoEm pgtype.Timestamptz
}](ctx context.Context, tx pgx.Tx, rs []R) error {
	ls := make([]eventos.Lancamento, len(rs))
	for i, linha := range rs {
		r := resolvido(linha)
		ls[i] = eventos.Lancamento{TenantID: r.TenantID, Evento: eventos.Evento{
			Nome: EventoResolvido, Chave: r.ID.String() + "|" + r.ResolvidoEm.Time.UTC().Format(time.RFC3339Nano),
			Dados: eventos.Dados{"avisoId": r.ID.String()},
		}}
	}
	return eventos.PublicarLote(ctx, tx, ls)
}
