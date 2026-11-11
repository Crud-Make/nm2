package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// fimAguardando: o turno escreveu e espera a equipe aprovar (spec 053).
var fimAguardando = motivo{"aguardando_aprovacao", "Resposta do agente esperando aprovação"}

// represar é o responder_cliente com autonomia sugerir (spec 053, cenário 1): o texto não sai, fica para o rascunho.
// Conta como saída para os freios do turno (3 mensagens, repetição), como o envio contaria (cenário 7).
func (e *execucao) represar(texto string) ia.Resultado {
	e.represadas = append(e.represadas, strings.ReplaceAll(texto, "\n", " ")) // uma mensagem por linha no rascunho
	e.registrarSaida(texto)
	return ok("Mensagem guardada; a equipe aprova antes de o cliente receber.")
}

// guardarResposta grava as mensagens represadas como um rascunho pendente, uma por linha, e fecha o turno aguardando.
// Na mesma transação descarta o pendente de turno anterior (cenário 6); a retentativa que já gravou o seu não duplica.
func (t *Turno) guardarResposta(ctx context.Context, e *execucao) error {
	err := pgx.BeginFunc(ctx, t.Pool, func(tx pgx.Tx) error {
		atual, err := VerRespostaPendente(ctx, tx, e.tenant, e.conv)
		switch {
		case err == nil && atual.TurnoID == e.turno:
			return nil
		case err != nil && !errors.Is(err, ErrSemRespostaPendente):
			return err
		}
		q := db.New(tx)
		if _, err := q.DescartarPendenteDaConversa(ctx, db.DescartarPendenteDaConversaParams{TenantID: e.tenant, ConversaID: e.conv}); err != nil {
			return fmt.Errorf("descartar pendente antigo: %w", err)
		}
		_, err = q.CriarRascunhoPendente(ctx, db.CriarRascunhoPendenteParams{
			TenantID: e.tenant, ConversaID: e.conv, TurnoID: e.turno, TextoOriginal: strings.Join(e.represadas, "\n"),
		})
		if err != nil {
			return fmt.Errorf("criar rascunho pendente: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "agente.rascunho.criado.v1", "conversa_id", e.conv.String(), "turno_id", e.turno.String(),
		"mensagens", len(e.represadas))
	e.encerrar(resultadoAguardando, fimAguardando)
	return nil
}
