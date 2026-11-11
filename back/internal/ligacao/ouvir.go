package ligacao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/ligacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/transcricao"
)

const (
	tentativasOuvir = 3  // provedor fora: o River tenta 3 vezes com espera (cenários de falha)
	minimoSegundos  = 10 // abaixo disso a ligação fica nao_gravada sem chamar a IA (item 3)
)

// OuvirArgs é o job que transcreve e escreve o parecer de uma ligação.
type OuvirArgs struct {
	TenantID  string `json:"tenant_id"`
	LigacaoID string `json:"ligacao_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (OuvirArgs) Kind() string { return "ligacao.ouvir" }

// InsertOpts dá um job por ligação enquanto ouvindo (item 9); o já concluído não barra o "Gerar de novo".
func (OuvirArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativasOuvir, UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: unicoNaFila}}
}

var unicoNaFila = []rivertype.JobState{rivertype.JobStateAvailable, rivertype.JobStatePending,
	rivertype.JobStateRunning, rivertype.JobStateRetryable, rivertype.JobStateScheduled}

func (s *Servico) enfileirar(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID) error {
	if _, err := s.fila.InsertTx(ctx, tx, OuvirArgs{TenantID: tenant.String(), LigacaoID: id.String()}, nil); err != nil {
		return fmt.Errorf("enfileirar ligação: %w", err)
	}
	return nil
}

// Ouvinte é o worker do job ligacao.ouvir.
type Ouvinte struct {
	river.WorkerDefaults[OuvirArgs]
	s *Servico
}

// NovoOuvinte liga o worker ao serviço.
func NovoOuvinte(s *Servico) *Ouvinte { return &Ouvinte{s: s} }

// Work ouve; falha temporária repete até a última tentativa, e o que sobrou vira falhou com o motivo.
func (w *Ouvinte) Work(ctx context.Context, job *river.Job[OuvirArgs]) error {
	var tenant, id pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || id.Scan(job.Args.LigacaoID) != nil {
		return river.JobCancel(errors.New("ligacao.ouvir: ids inválidos"))
	}
	err := w.s.Ouvir(ctx, tenant, id)
	if err == nil {
		return nil
	}
	f, ok := errors.AsType[*falha](err)
	if ok && (!f.temporaria || job.Attempt >= job.MaxAttempts) {
		return w.s.encerrar(ctx, tenant, id, f)
	}
	if !ok && job.Attempt >= job.MaxAttempts {
		slog.WarnContext(ctx, "ligacao: ouvir falhou", "tenant_id", tenant.String(), "ligacao_id", id.String(), "erro", err)
		return w.s.encerrar(ctx, tenant, id, falhaInterna)
	}
	return err
}

// Ouvir confere duração e teto, transcreve se ainda não há transcrição e escreve o parecer; IA sempre fora de transação.
func (s *Servico) Ouvir(ctx context.Context, tenant, id pgtype.UUID) error {
	l, err := s.q.VerLigacao(ctx, db.VerLigacaoParams{ID: id, TenantID: tenant})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && l.Estado != EstadoOuvindo {
		return nil // apagada ou já encerrada: o job repetido não chama a IA
	}
	if err != nil {
		return fmt.Errorf("achar ligação: %w", err)
	}
	if l.DuracaoSegundos.Int32 < minimoSegundos {
		return falhaCurta
	}
	if s.ia.Teto.Estourado(ctx, tenant) {
		return falhaTeto
	}
	texto := l.Transcricao.String
	if !l.Transcricao.Valid {
		if texto, err = s.transcrever(ctx, tenant, id, l.MidiaID); err != nil {
			return err
		}
	}
	p, modelo, err := s.escreverParecer(ctx, tenant, texto)
	if err != nil {
		return err
	}
	return s.concluir(ctx, tenant, id, p, modelo)
}

// transcrever guarda a transcrição na hora: se o parecer falhar, o reprocessar refaz só ele (falha parcial).
func (s *Servico) transcrever(ctx context.Context, tenant, id, midia pgtype.UUID) (string, error) {
	audio, f, err := s.lerAudio(tenant, midia)
	if errors.Is(err, ErrNaoEncontrado) {
		return "", falhaSemAudio
	}
	if err != nil {
		return "", err
	}
	r, err := s.ia.Transcritor.Transcrever(ctx, "ligacao"+f.ext, audio)
	s.ia.Teto.Somar(ctx, tenant, r.CustoCentavos)
	switch {
	case errors.Is(err, transcricao.ErrSemChave):
		slog.WarnContext(ctx, "ligacao: chave da transcrição recusada", "tenant_id", tenant.String())
		return "", falhaCredencial
	case errors.Is(err, transcricao.ErrIndisponivel), errors.Is(err, context.DeadlineExceeded):
		return "", falhaTranscricaoFora
	case err != nil:
		return "", fmt.Errorf("transcrever: %w", err)
	}
	err = s.q.GravarTranscricao(ctx, db.GravarTranscricaoParams{Transcricao: pgtype.Text{String: r.Texto, Valid: true}, ID: id, TenantID: tenant})
	if err != nil {
		return "", fmt.Errorf("gravar transcrição: %w", err)
	}
	return r.Texto, nil
}
