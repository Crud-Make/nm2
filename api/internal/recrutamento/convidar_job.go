package recrutamento

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/recrutamento/internal/db"
)

const (
	prazoConvite      = 30 * time.Second
	tentativasConvite = 5
	prazoGravarFalha  = 5 * time.Second // num contexto próprio: o do job pode já ter vencido
	motivoMetaFora    = "A Meta não respondeu ou recusou o envio; tentamos de novo e não deu."
)

// ConvidarArgs é o job que envia o convite pela API oficial (cenários 15 e 17).
type ConvidarArgs struct {
	TenantID     string `json:"tenant_id"`
	EntrevistaID string `json:"entrevista_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (ConvidarArgs) Kind() string { return "recrutamento.convidar_entrevista" }

// InsertOpts dá as tentativas: credencial inválida ou Meta fora tentam de novo; na última vira falhou com o motivo.
func (ConvidarArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativasConvite}
}

// Convidador é o worker do job recrutamento.convidar_entrevista.
type Convidador struct {
	river.WorkerDefaults[ConvidarArgs]
	s *Servico
}

// NovoConvidador liga o worker ao serviço.
func NovoConvidador(s *Servico) *Convidador { return &Convidador{s: s} }

// Work envia; o erro que sobra na última tentativa grava falhou com o motivo, sem dado pessoal.
func (w *Convidador) Work(ctx context.Context, job *river.Job[ConvidarArgs]) error {
	var tenant, entrevista pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || entrevista.Scan(job.Args.EntrevistaID) != nil {
		return river.JobCancel(errors.New("recrutamento.convidar_entrevista: ids inválidos"))
	}
	err := w.s.enviarConvite(ctx, tenant, entrevista)
	if err == nil || job.Attempt < job.MaxAttempts {
		return err
	}
	slog.WarnContext(ctx, "recrutamento: convite falhou", "tenant_id", tenant.String(), "entrevista_id", entrevista.String(), "erro", err)
	motivo := motivoMetaFora
	if r, ok := errors.AsType[*RecusaError](err); ok {
		motivo = r.Motivo
	}
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravarFalha)
	defer cancelar()
	_, err = w.s.q.MarcarConviteFalhou(ctx, db.MarcarConviteFalhouParams{
		Motivo: pgtype.Text{String: motivo, Valid: true}, TenantID: tenant, EntrevistaID: entrevista,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("marcar convite falhou: %w", err)
	}
	return nil
}

// enviarConvite monta os valores (nome, data por extenso em São Paulo, link) e chama a Meta fora de transação.
// A chave é a entrevista: a nova tentativa não manda duas vezes o que já saiu.
func (s *Servico) enviarConvite(ctx context.Context, tenant, entrevistaID pgtype.UUID) error {
	c, err := s.q.AcharConvite(ctx, db.AcharConviteParams{TenantID: tenant, EntrevistaID: entrevistaID})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && c.Situacao != "na_fila" {
		return nil // apagado ou já resolvido: o job repetido não envia
	}
	if err != nil {
		return fmt.Errorf("achar convite: %w", err)
	}
	e, err := s.q.AcharEntrevista(ctx, db.AcharEntrevistaParams{TenantID: tenant, ID: entrevistaID})
	if err != nil {
		return fmt.Errorf("achar entrevista: %w", err)
	}
	cand, err := s.q.AcharCandidato(ctx, db.AcharCandidatoParams{TenantID: tenant, ID: e.CandidatoID})
	if err != nil {
		return fmt.Errorf("achar candidato: %w", err)
	}
	ctxEnvio, cancelar := context.WithTimeout(ctx, prazoConvite)
	defer cancelar()
	idMeta, err := s.mensageiro.EnviarConvite(ctxEnvio, EnvioConvite{
		TenantID: tenant, Chave: entrevistaID, Whatsapp: cand.WhatsappE164, Template: c.Template,
		Valores: [3]string{cand.Nome, dataPorExtenso(e.Inicio.Time), e.LinkReuniao},
	})
	if err != nil {
		return fmt.Errorf("enviar convite: %w", err)
	}
	_, err = s.q.MarcarConviteEnviado(ctx, db.MarcarConviteEnviadoParams{
		MensagemIDMeta: pgtype.Text{String: idMeta, Valid: idMeta != ""}, TenantID: tenant, EntrevistaID: entrevistaID,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("marcar convite enviado: %w", err)
	}
	return nil
}
