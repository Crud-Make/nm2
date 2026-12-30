package ia

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

// Origens da pesquisa na internet, as do CacoPesquisa do contrato (spec 115, item 12b).
const (
	OrigemChat     = "chat"
	OrigemProducao = "producao"
	OrigemMinutoNM = "minutonm"
)

// OrigemWeb diz onde a pesquisa na internet foi pedida e por quem; o registro que a direção audita lê daqui.
type OrigemWeb struct {
	Origem, Onde        string
	TenantID, UsuarioID pgtype.UUID // em job sem sessão, quem pediu; inválido é o próprio agente
}

type chaveOrigemWeb struct{}

// ComOrigemWeb põe a origem no ctx; toda chamada com PesquisaWeb precisa dela para ficar registrada.
func ComOrigemWeb(ctx context.Context, o OrigemWeb) context.Context {
	return context.WithValue(ctx, chaveOrigemWeb{}, o)
}

// OrigemWebDe devolve a origem; o valor zero é ninguém ter dito.
func OrigemWebDe(ctx context.Context) OrigemWeb {
	o, _ := ctx.Value(chaveOrigemWeb{}).(OrigemWeb)
	return o
}
