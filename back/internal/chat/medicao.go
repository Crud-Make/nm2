package chat

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
)

// Eventos de medição da spec 041 ("Valor e medição"): só tipos, nunca texto, nome ou id de pessoa.

func medirConversaCriada(ctx context.Context, tipo string, comVinculo bool) {
	slog.InfoContext(ctx, "chat_conversa_criada", "tipo", tipo, "com_vinculo", comVinculo)
}

// medirMensagemEnviada lê o tipo da conversa depois do commit; falhar a leitura não derruba o envio.
func medirMensagemEnviada(ctx context.Context, b Banco, tenant, conversa pgtype.UUID, tipo string) {
	tipoConversa, err := db.New(b).TipoDaConversa(ctx, db.TipoDaConversaParams{TenantID: tenant, ID: conversa})
	if err != nil {
		slog.WarnContext(ctx, "chat: tipo da conversa para medição", "erro", err)
		return
	}
	slog.InfoContext(ctx, "chat_mensagem_enviada", "tipo", tipo, "tipo_conversa", tipoConversa)
}
