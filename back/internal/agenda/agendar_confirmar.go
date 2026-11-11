package agenda

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/conversa"
)

const prazoConfirmacao = 30 * time.Second

// ConfirmarArgs é o job da confirmação ao cliente, enfileirado na transação da reserva.
type ConfirmarArgs struct {
	TenantID   string `json:"tenantId"`
	ConversaID string `json:"conversaId"`
	LinkID     string `json:"linkId"`
	Texto      string `json:"texto"`
	Template   string `json:"template,omitempty"`
	Nome       string `json:"nome"`
	Quando     string `json:"quando"`
	Endereco   string `json:"endereco"`
}

// Kind identifica o job na fila.
func (ConfirmarArgs) Kind() string { return "agenda_confirmar_agendamento" }

// Confirmacao é a mensagem ao cliente: Texto dentro da janela de 24 h, o template de nome Template fora dela.
type Confirmacao struct {
	TenantID, ConversaID, Chave pgtype.UUID
	Texto, Template             string
	Valores                     map[string]string
}

// ConfirmacaoRecusadaError é a falha que repetir não resolve (sem template, Meta recusou, cliente bloqueou).
type ConfirmacaoRecusadaError struct{ Motivo string }

func (e *ConfirmacaoRecusadaError) Error() string { return e.Motivo }

// Confirmador manda pela Meta oficial; quem implementa é o envio do módulo conversa (cmd/nm).
type Confirmador interface {
	Confirmar(ctx context.Context, c Confirmacao) error
}

// Confirmadora é o worker: falha temporária volta para a fila; recusa vira nota para a equipe e a reserva segue valendo.
type Confirmadora struct {
	river.WorkerDefaults[ConfirmarArgs]
	pool *pgxpool.Pool
	c    Confirmador
}

// NovaConfirmadora monta o worker da confirmação.
func NovaConfirmadora(pool *pgxpool.Pool, c Confirmador) *Confirmadora {
	return &Confirmadora{pool: pool, c: c}
}

// Work manda a confirmação com timeout; a chave (o link) faz a repetição do job não mandar duas vezes.
func (w *Confirmadora) Work(ctx context.Context, job *river.Job[ConfirmarArgs]) error {
	a := job.Args
	var c Confirmacao
	for _, par := range []struct {
		dst *pgtype.UUID
		src string
	}{{&c.TenantID, a.TenantID}, {&c.ConversaID, a.ConversaID}, {&c.Chave, a.LinkID}} {
		if err := par.dst.Scan(par.src); err != nil {
			return fmt.Errorf("id do job de confirmação: %w", err)
		}
	}
	c.Texto, c.Template = a.Texto, a.Template
	c.Valores = map[string]string{"1": a.Nome, "2": a.Quando, "3": a.Endereco, "nome": a.Nome, "quando": a.Quando, "endereco": a.Endereco}
	ctx, cancelar := context.WithTimeout(ctx, prazoConfirmacao)
	defer cancelar()
	err := w.c.Confirmar(ctx, c)
	recusa, recusada := errors.AsType[*ConfirmacaoRecusadaError](err)
	if !recusada {
		return err
	}
	nota := "A confirmação do agendamento não foi enviada ao cliente: " + recusa.Motivo + ". O atendimento continua marcado."
	return pgx.BeginTxFunc(ctx, w.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		return conversa.CriarNotaDoSistema(ctx, tx, c.TenantID, c.ConversaID, "agendamento", nota)
	})
}
