package controladoria

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// ErrItemDeOutraPasta é o itemBaremaId que não é desta pasta (ou deste escritório): o envio inteiro desfaz.
var ErrItemDeOutraPasta = errors.New("item do barema não é desta pasta")

// ligarItemAoAnexo marca o item como recebido com o anexo, na mesma transação do envio (spec 031-D, cenário 33).
// item_barema_recebido sai só quando o item deixa de ser pendente, como no marcar à mão.
func ligarItemAoAnexo(ctx context.Context, tx pgx.Tx, tenant, usuario, cliente, item, anexo pgtype.UUID) error {
	if !item.Valid {
		return nil
	}
	antes, err := db.New(tx).LigarItemAoAnexo(ctx, db.LigarItemAoAnexoParams{AnexoID: anexo, UsuarioID: usuario,
		TenantID: tenant, ItemID: item, ClienteID: cliente})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrItemDeOutraPasta
	}
	if err != nil {
		return fmt.Errorf("ligar item ao anexo: %w", err)
	}
	if antes == statusItemRecebido {
		return nil
	}
	return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: eventoItemBaremaRecebido, Chave: item.String(),
		Dados: eventos.Dados{"clienteId": cliente.String(), "itemId": item.String()}})
}
