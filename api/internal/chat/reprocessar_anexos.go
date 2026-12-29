package chat

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ReprocessarAnexos refaz, em ordem, o Guardar dos anexos de arquivo do chat do agente entre de e ate (timestamptz)
// e posta a resposta do agente; usado quando o envio original foi recusado (ex.: nome repetido, 16/12/2026).
func ReprocessarAnexos(ctx context.Context, b Transacional, midias *midia.Modulo, memoria Memoria, de, ate string) error {
	itens, err := db.New(b).AnexosParaReprocessar(ctx, db.AnexosParaReprocessarParams{De: de, Ate: ate})
	if err != nil {
		return fmt.Errorf("listar anexos: %w", err)
	}
	for _, i := range itens {
		dados, err := midias.Ler(i.TenantID, i.MidiaID, 1<<30)
		if err != nil {
			return fmt.Errorf("ler arquivo %s: %w", i.MidiaID.String(), err)
		}
		arquivo, err := midias.GravarParcial(i.TenantID, bytes.NewReader(dados), int64(len(dados)))
		if err != nil {
			return fmt.Errorf("reabrir arquivo %s: %w", i.MidiaID.String(), err)
		}
		quem := sessao.Identidade{TenantID: i.TenantID, UsuarioID: i.AutorID, Papel: sessao.Papel(i.Papel)}
		resposta, _ := memoria.Guardar(ctx, quem, pgtype.UUID{}, i.NomeArquivo, arquivo) // reprocesso sem mensagem nova: sem cartão
		arquivo.Fechar()
		if err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
			_, err := ResponderComoAgente(ctx, tx, i.TenantID, i.ConversaID, resposta, pgtype.UUID{})
			return err
		}); err != nil {
			return fmt.Errorf("responder anexo: %w", err)
		}
		slog.InfoContext(ctx, "reprocessar_anexos", "anexo", i.MidiaID.String())
	}
	slog.InfoContext(ctx, "reprocessar_anexos.fim", "total", len(itens))
	return nil
}
