package recrutamento

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// ErrSemTemplate é o 409 do cenário 15: o template não existe, não está aprovado ou não tem as 3 variáveis.
var ErrSemTemplate = errors.New("recrutamento: template de convite indisponível")

// OrientacaoTemplate é o detalhe do 409 (primeira execução): o passo para criar o template (spec 009).
const OrientacaoTemplate = "Crie e aprove na Meta um template de convite com 3 variáveis no corpo, nesta ordem: " +
	"nome do candidato, data por extenso e link da reunião. Depois escolha esse template aqui."

// EnvioConvite é o que sai pela API oficial: template com nome, data por extenso e link, nessa ordem.
type EnvioConvite struct {
	TenantID, Chave pgtype.UUID
	Whatsapp        string // E.164 +55
	Template        string
	Valores         [3]string
}

// RecusaError é a falha com motivo já em português e sem dado pessoal (cenário 17).
type RecusaError struct{ Motivo string }

func (e *RecusaError) Error() string { return e.Motivo }

// Mensageiro é a fronteira com o envio por template das specs 005 e 009 (módulos conversa e whatsapp).
type Mensageiro interface {
	ConferirTemplate(ctx context.Context, tenant pgtype.UUID, nome string) error
	EnviarConvite(ctx context.Context, e EnvioConvite) (mensagemIDMeta string, err error)
}

// LigarMensageiro entrega o envio por template ao convite.
func (s *Servico) LigarMensageiro(m Mensageiro) { s.mensageiro = m }

// Convidar põe o convite na fila (cenário 15); convite já pedido para a entrevista volta como está, sem reenviar
// (cenário 16); o que falhou volta à fila com o novo pedido (cenário 17). O envio sai pelo job, fora da transação.
func (s *Servico) Convidar(ctx context.Context, tenant, entrevistaID pgtype.UUID, template string) (Convite, error) {
	template = strings.TrimSpace(template)
	if template == "" || len(template) > 512 {
		return Convite{}, ErrInvalido
	}
	if _, err := s.q.AcharEntrevista(ctx, db.AcharEntrevistaParams{TenantID: tenant, ID: entrevistaID}); errors.Is(err, pgx.ErrNoRows) {
		return Convite{}, ErrNaoEncontrado
	} else if err != nil {
		return Convite{}, fmt.Errorf("achar entrevista: %w", err)
	}
	ja, err := s.q.AcharConvite(ctx, db.AcharConviteParams{TenantID: tenant, EntrevistaID: entrevistaID})
	if err == nil && ja.Situacao != "falhou" {
		return paraConvite(ja), nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Convite{}, fmt.Errorf("achar convite: %w", err)
	}
	if s.mensageiro == nil || s.fila == nil {
		return Convite{}, errors.New("convite sem envio ligado")
	}
	if err := s.mensageiro.ConferirTemplate(ctx, tenant, template); err != nil {
		return Convite{}, err
	}
	var c db.ConvitesEntrevistum
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var novo bool
		if c, novo, err = s.porNaFila(ctx, s.q.WithTx(tx), tenant, entrevistaID, template); err != nil || !novo {
			return err
		}
		_, err = s.fila.InsertTx(ctx, tx, ConvidarArgs{TenantID: tenant.String(), EntrevistaID: entrevistaID.String()}, nil)
		return err
	})
	if err != nil {
		return Convite{}, fmt.Errorf("pôr convite na fila: %w", err)
	}
	return paraConvite(c), nil
}

// porNaFila cria o convite ou reabre o que falhou (nova tentativa pela tela); novo = false quando outro clique ganhou
// a corrida e o convite já está na fila ou enviado: devolve o dele, sem outro job.
func (s *Servico) porNaFila(ctx context.Context, q *db.Queries, tenant, entrevistaID pgtype.UUID, template string) (db.ConvitesEntrevistum, bool, error) {
	c, err := q.CriarConvite(ctx, db.CriarConviteParams{TenantID: tenant, EntrevistaID: entrevistaID, Template: template})
	if !errors.Is(err, pgx.ErrNoRows) {
		return c, err == nil, err
	}
	c, err = q.ReabrirConvite(ctx, db.ReabrirConviteParams{Template: template, TenantID: tenant, EntrevistaID: entrevistaID})
	if !errors.Is(err, pgx.ErrNoRows) {
		return c, err == nil, err
	}
	c, err = q.AcharConvite(ctx, db.AcharConviteParams{TenantID: tenant, EntrevistaID: entrevistaID})
	return c, false, err
}

func paraConvite(c db.ConvitesEntrevistum) Convite {
	out := Convite{Situacao: c.Situacao, Motivo: c.Motivo.String}
	if c.EnviadoEm.Valid {
		t := c.EnviadoEm.Time
		out.EnviadoEm = &t
	}
	return out
}
