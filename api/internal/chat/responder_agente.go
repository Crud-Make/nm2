package chat

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
)

// maxTextoAgente é o teto do texto na conversa do agente (resposta e pergunta); o CHECK da 0201 repete.
const maxTextoAgente = 100000

// ResponderComoAgente grava a mensagem do agente (doAgente, autor nulo), toca a conversa e avisa chat.mensagem, na tx dada.
// Só na conversa do tipo agente do tenant; outra devolve ErrNaoEncontrada. Não marca lida: a resposta conta como não lida.
func ResponderComoAgente(ctx context.Context, tx pgx.Tx, tenant, conversa pgtype.UUID, texto string, propostaID pgtype.UUID) (Mensagem, error) {
	if strings.TrimSpace(texto) == "" || utf8.RuneCountInString(texto) > maxTextoAgente || temNUL(texto) {
		return Mensagem{}, &ErrRegra{"Resposta do agente vazia ou acima de 100000 caracteres"}
	}
	if err := soNoAgente(ctx, tx, tenant, conversa); err != nil {
		return Mensagem{}, err
	}
	q := db.New(tx)
	id, err := q.GravarMensagemDoAgente(ctx, db.GravarMensagemDoAgenteParams{TenantID: tenant, ConversaID: conversa, Texto: texto, PropostaID: propostaID})
	if err != nil {
		return Mensagem{}, fmt.Errorf("gravar mensagem do agente: %w", err)
	}
	if err := q.TocarConversa(ctx, db.TocarConversaParams{TenantID: tenant, ConversaID: conversa}); err != nil {
		return Mensagem{}, fmt.Errorf("subir conversa do agente: %w", err)
	}
	if err := q.Avisar(ctx, db.AvisarParams{TenantID: tenant, ConversaID: conversa, Tipo: avisoMensagem}); err != nil {
		return Mensagem{}, fmt.Errorf("avisar mensagem do agente: %w", err)
	}
	l, err := q.VerMensagem(ctx, db.VerMensagemParams{TenantID: tenant, ID: id})
	if err != nil {
		return Mensagem{}, fmt.Errorf("ler mensagem do agente: %w", err)
	}
	return mensagemDe(conversa, db.ListarMensagensRow(l), ""), nil
}
