package captacao

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Eventos de medição do rastreio (spec 047, "Valor e medição"): só ids, nenhum dado pessoal.
var (
	EventoClique           = eventos.Declarar("captacao.clique.v1")
	EventoContatoCapturado = eventos.Declarar("captacao.contato_capturado.v1")
)

// registrarClique grava o clique e o evento na mesma transação; a chave é sorteada porque o limite por IP já evita repetição.
func (m *Modulo) registrarClique(ctx context.Context, link db.LinksUtm, ipHash []byte) error {
	return eventos.EmTransacao(ctx, m.pool, func(tx pgx.Tx) error {
		err := db.New(tx).RegistrarCliqueUtm(ctx, db.RegistrarCliqueUtmParams{TenantID: link.TenantID, LinkID: link.ID, IpHash: ipHash})
		if err != nil {
			return fmt.Errorf("registrar clique: %w", err)
		}
		err = eventos.Publicar(ctx, tx, link.TenantID, eventos.Evento{Nome: EventoClique, Chave: rand.Text(),
			Dados: eventos.Dados{"linkId": link.ID.String()}})
		if err != nil {
			return fmt.Errorf("publicar %s: %w", EventoClique, err)
		}
		return nil
	})
}

// emitirContatoCapturado publica o contato que chegou pelo link; repetir o mesmo contato no mesmo link não duplica.
func emitirContatoCapturado(ctx context.Context, tx pgx.Tx, link db.LinksUtm, contatoID pgtype.UUID) error {
	err := eventos.Publicar(ctx, tx, link.TenantID, eventos.Evento{Nome: EventoContatoCapturado,
		Chave: link.ID.String() + ":" + contatoID.String(),
		Dados: eventos.Dados{"linkId": link.ID.String(), "contatoId": contatoID.String()}})
	if err != nil {
		return fmt.Errorf("publicar %s: %w", EventoContatoCapturado, err)
	}
	return nil
}
