package orquestrador

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// De que cliente é a conversa e a memória (spec 108): quem decide é o código, pelo nome citado ou pela pasta aberta;
// nunca um id escrito pelo modelo.

// clienteDe acha o cliente de que o texto fala: o do nome citado e, sem nome nenhum, a pasta aberta. Nome que serve a mais
// de um cliente (e a pasta não desempata) ou nomes de clientes diferentes não identificam ninguém. citou diz se havia nome.
func clienteDe(ctx context.Context, b db.DBTX, tenant, pasta pgtype.UUID, texto string) (id pgtype.UUID, citou bool, err error) {
	citados, err := controladoria.ClientesCitados(ctx, b, tenant, texto)
	if err != nil {
		return id, false, fmt.Errorf("cliente da memória: %w", err)
	}
	if len(citados) == 0 {
		return pasta, false, nil
	}
	for i, ids := range citados {
		este := ids[0]
		if slices.Contains(ids, pasta) {
			este = pasta
		} else if len(ids) > 1 {
			return pgtype.UUID{}, true, nil
		}
		if i > 0 && este != id {
			return pgtype.UUID{}, true, nil
		}
		id = este
	}
	return id, true, nil
}

// anotarCliente grava no pedido o cliente de que a pergunta fala, para a resposta, o job da memória e a avaliação usarem o
// mesmo. A pergunta de continuação ("e o que decidimos com ela?") vale pela forma completa, que traz o nome já dito. Falha
// não derruba a resposta: segue sem memória de cliente.
func (n *Interno) anotarCliente(ctx context.Context, p db.PedidosAgenteInterno, pasta pgtype.UUID, conversa []ia.Mensagem, completa string) pgtype.UUID {
	id, citou, err := clienteDe(ctx, n.pool, p.TenantID, pasta, ultimaFala(conversa))
	if err == nil && !citou && completa != "" {
		id, _, err = clienteDe(ctx, n.pool, p.TenantID, pasta, completa)
	}
	if err == nil && id.Valid {
		id, err = db.New(n.pool).AnotarClienteDoPedido(ctx, db.AnotarClienteDoPedidoParams{TenantID: p.TenantID, ID: p.ID, ClienteID: id})
	}
	if err != nil {
		logFalha(ctx, p, "cliente da pergunta", err)
		return pgtype.UUID{}
	}
	return id
}

func ultimaFala(conversa []ia.Mensagem) string {
	if len(conversa) == 0 {
		return ""
	}
	return conversa[len(conversa)-1].Texto
}
