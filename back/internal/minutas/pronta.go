package minutas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// anunciarPronta publica minuta.gerada.v1 (minuta.analise.v1 na análise) e abre o aviso "Minuta pronta" na transação que grava a versão 1. A chave do
// evento e o ref do aviso são a minuta: o retry do job não repete nenhum dos dois. O aviso é do escritório todo, então
// minuta sigilosa não abre (revelaria que existe, item 15) e minuta de lote também não (o lote tem a tela própria).
func anunciarPronta(ctx context.Context, tx pgx.Tx, tenant, minutaID pgtype.UUID) error {
	mi, err := db.New(tx).AcharMinuta(ctx, db.AcharMinutaParams{TenantID: tenant, ID: minutaID})
	if err != nil {
		return fmt.Errorf("achar minuta: %w", err)
	}
	evento, titulo := EventoGerada, "Minuta pronta"
	if mi.Modo == ModoAnalise {
		evento, titulo = EventoAnalise, "Análise pronta"
	}
	if err := publicar(ctx, tx, tenant, evento, minutaID.String(), daMinuta(minutaID, mi.ContatoID)); err != nil {
		return err
	}
	if mi.Sigilosa || mi.LoteID.Valid {
		return nil
	}
	return aviso.Abrir(ctx, tx, aviso.Novo{
		TenantID: tenant, Tipo: aviso.MinutaPronta, Gravidade: aviso.Informacao, Titulo: titulo,
		Corpo: "\"" + mi.Titulo + "\" está pronta para revisar e exportar.", RefTipo: "minuta", RefID: minutaID,
	})
}
