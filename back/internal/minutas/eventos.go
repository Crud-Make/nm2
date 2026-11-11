package minutas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Eventos do MinutoNM no barramento (decisão 017, spec 043); a chave é o id da minuta ou do lote, então cada fato sai
// uma vez. O dado é só id, nunca título, instrução ou texto.
var (
	EventoPedida        = eventos.Declarar("minuta.pedida.v1")
	EventoGerada        = eventos.Declarar("minuta.gerada.v1")
	EventoExportada     = eventos.Declarar("minuta.exportada.v1")
	EventoDescartada    = eventos.Declarar("minuta.descartada.v1")
	EventoApagada       = eventos.Declarar("minuta.apagada.v1")
	EventoLotePedido    = eventos.Declarar("minuta.lote_pedido.v1")
	EventoMoldeAprovado = eventos.Declarar("minuta.molde_aprovado.v1")
	// EventoRoteiroAprovado: o advogado aprovou o roteiro da Planejada e a redação começou (spec 056, item 9).
	EventoRoteiroAprovado = eventos.Declarar("minuta.roteiro_aprovado.v1")
	// EventoAnalise: a análise ficou pronta; sai no lugar do minuta.gerada.v1 (spec 056, item 6).
	EventoAnalise = eventos.Declarar("minuta.analise.v1")
	// EventoChat: a IA respondeu uma mensagem do chat; a chave é a resposta (spec 056, item 6).
	EventoChat = eventos.Declarar("minuta.chat.v1")
)

// publicar grava o evento na transação do caso de uso.
func publicar(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, nome eventos.Nome, chave string, dados eventos.Dados) error {
	if err := eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: nome, Chave: chave, Dados: dados}); err != nil {
		return fmt.Errorf("publicar %s: %w", nome, err)
	}
	return nil
}

// daMinuta é o dado dos eventos de uma minuta: ela e o contato.
func daMinuta(minutaID, contatoID pgtype.UUID) eventos.Dados {
	return eventos.Dados{"minutaId": minutaID.String()}.ComID("contatoId", contatoID)
}

// contatoDe tira o id do contato da minuta da tela; minuta do escritório volta sem contato.
func contatoDe(mi Minuta) pgtype.UUID {
	var id pgtype.UUID
	if err := id.Scan(mi.ContatoID); err != nil {
		return pgtype.UUID{}
	}
	return id
}

// daLote é o dado dos eventos do lote: ele e a minuta molde.
func daLote(loteID, moldeID pgtype.UUID) eventos.Dados {
	return eventos.Dados{"loteId": loteID.String()}.ComID("moldeMinutaId", moldeID)
}
