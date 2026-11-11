package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/agenda"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/whatsapp"
)

// confirmadorAgenda manda a confirmação do agendamento (spec 047) pela Meta oficial: texto na janela de 24 h,
// fora dela o template aprovado com o nome da configuração (specs 005 e 009).
type confirmadorAgenda struct {
	pool      *pgxpool.Pool
	conversas *conversa.Modulo
	templates *whatsapp.Templates
}

func (c confirmadorAgenda) Confirmar(ctx context.Context, p agenda.Confirmacao) error {
	conv, err := conversa.VerConversa(ctx, c.pool, p.TenantID, p.ConversaID)
	if err != nil {
		return fmt.Errorf("ver conversa da confirmação: %w", err)
	}
	envio := conversa.EnvioAutomacao{TenantID: p.TenantID, ConversaID: p.ConversaID, Chave: p.Chave, Texto: p.Texto}
	if !conv.JanelaAbertaAte.After(time.Now()) {
		if p.Template == "" || conv.Canal != "whatsapp" {
			return &agenda.ConfirmacaoRecusadaError{Motivo: "fora da janela de 24 horas e sem template de confirmação configurado"}
		}
		modelo, err := c.modeloPorNome(ctx, p.TenantID, p.Template)
		if err != nil {
			return err
		}
		envio.Template = &conversa.PedidoTemplate{Modelo: modelo, Valores: p.Valores}
	}
	item, err := c.conversas.EnviarDaAutomacao(ctx, envio)
	if _, longo := errors.AsType[*conversa.TextoLongoError](err); longo {
		return &agenda.ConfirmacaoRecusadaError{Motivo: "mensagem longa demais"}
	}
	switch {
	case err != nil:
		return fmt.Errorf("enviar confirmação: %w", err)
	case item.Status != "falhou":
		return nil
	case item.ErroCodigo != 0, item.ErroMotivo == conversa.MotivoCanalSemAcesso:
		return &agenda.ConfirmacaoRecusadaError{Motivo: "a Meta recusou o envio"}
	}
	return fmt.Errorf("meta fora ou sem resposta: %s", item.ErroMotivo)
}

func (c confirmadorAgenda) modeloPorNome(ctx context.Context, tenant pgtype.UUID, nome string) (conversa.Modelo, error) {
	lista, err := c.templates.Listar(ctx, tenant)
	if err != nil {
		return conversa.Modelo{}, fmt.Errorf("listar templates: %w", err)
	}
	for _, t := range lista {
		if t.Nome != nome || t.Situacao != "aprovado" {
			continue
		}
		var id pgtype.UUID
		if err := id.Scan(t.ID); err != nil {
			return conversa.Modelo{}, fmt.Errorf("id do template: %w", err)
		}
		m, err := c.templates.Modelo(ctx, tenant, id)
		if err != nil {
			return conversa.Modelo{}, fmt.Errorf("modelo do template: %w", err)
		}
		if !m.Suportado {
			break
		}
		return m, nil
	}
	return conversa.Modelo{}, &agenda.ConfirmacaoRecusadaError{Motivo: "o template de confirmação " + nome + " não está aprovado ou não é suportado"}
}
