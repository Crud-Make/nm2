package contato

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
)

// EventoBloqueado e EventoDesbloqueado são os eventos da spec 008; vão ao log sem o texto da mensagem.
const (
	EventoBloqueado    = "contato.bloqueado.v1"
	EventoDesbloqueado = "contato.desbloqueado.v1"
)

// ErrBloqueado vira 409 no envio: o cliente pediu para não receber mensagens e ninguém confirmou.
var ErrBloqueado = errors.New("cliente pediu para não receber mensagens")

// ErrNaoEncontrado quer dizer que o contato não existe no tenant (o de outro tenant também não existe).
var ErrNaoEncontrado = errors.New("contato não encontrado")

// Bloquear grava o pedido do cliente. Repetido, cada pedido vira uma linha de auditoria e a data do primeiro fica.
func Bloquear(ctx context.Context, tx pgx.Tx, tenantID, contatoID, mensagemID pgtype.UUID) error {
	q := db.New(tx)
	if err := q.BloquearContato(ctx, db.BloquearContatoParams{TenantID: tenantID, ID: contatoID, Motivo: MotivoPediuParaParar}); err != nil {
		return fmt.Errorf("bloquear contato: %w", err)
	}
	err := q.RegistrarBloqueio(ctx, db.RegistrarBloqueioParams{
		TenantID: tenantID, ContatoID: contatoID, Motivo: MotivoPediuParaParar, MensagemID: mensagemID,
	})
	if err != nil {
		return fmt.Errorf("registrar bloqueio: %w", err)
	}
	slog.InfoContext(ctx, EventoBloqueado, "tenant_id", tenantID.String(), "contato_id", contatoID.String())
	return nil
}

// ConferirBloqueio é a conferência única de todo envio a uma pessoa (humano, template, IA, follow-up).
// Bloqueado sem confirmar dá ErrBloqueado; confirmado, o envio segue e fica registrado quem mandou mesmo assim.
func ConferirBloqueio(ctx context.Context, b Banco, tenantID, contatoID, usuarioID pgtype.UUID, confirmar bool) error {
	q := db.New(b)
	bloqueado, err := q.ContatoBloqueado(ctx, db.ContatoBloqueadoParams{TenantID: tenantID, ID: contatoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("conferir bloqueio: %w", err)
	}
	if !bloqueado {
		return nil
	}
	if !confirmar {
		return ErrBloqueado
	}
	err = q.RegistrarBloqueio(ctx, db.RegistrarBloqueioParams{
		TenantID: tenantID, ContatoID: contatoID, Motivo: "envio_confirmado", UsuarioID: usuarioID,
	})
	if err != nil {
		return fmt.Errorf("registrar envio confirmado: %w", err)
	}
	slog.WarnContext(ctx, "envio a contato bloqueado confirmado por pessoa", "tenant_id", tenantID.String(), "usuario_id", usuarioID.String())
	return nil
}

// Desbloquear libera o contato e registra quem liberou; desbloquear quem não estava bloqueado não muda nada.
func Desbloquear(ctx context.Context, tx pgx.Tx, tenantID, contatoID, usuarioID pgtype.UUID) error {
	q := db.New(tx)
	estava, err := q.DesbloquearContato(ctx, db.DesbloquearContatoParams{TenantID: tenantID, ID: contatoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("desbloquear contato: %w", err)
	}
	if !estava {
		return nil
	}
	err = q.RegistrarBloqueio(ctx, db.RegistrarBloqueioParams{
		TenantID: tenantID, ContatoID: contatoID, Motivo: "desbloqueio", UsuarioID: usuarioID,
	})
	if err != nil {
		return fmt.Errorf("registrar desbloqueio: %w", err)
	}
	slog.InfoContext(ctx, EventoDesbloqueado, "tenant_id", tenantID.String(), "contato_id", contatoID.String())
	return nil
}
