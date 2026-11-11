package recrutamento

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

const linkMaximo = 500

var eventoAgendada = eventos.Declarar("entrevista.agendada.v1")

// NovaEntrevista é o horário combinado e o link da reunião informado à mão (spec 048, decisões).
type NovaEntrevista struct {
	Inicio      time.Time `json:"inicio"`
	Fim         time.Time `json:"fim"`
	LinkReuniao string    `json:"linkReuniao"`
}

func (n NovaEntrevista) valida() bool {
	return !n.Inicio.IsZero() && n.Fim.After(n.Inicio) && strings.HasPrefix(n.LinkReuniao, "https://") &&
		len(n.LinkReuniao) <= linkMaximo && !strings.ContainsAny(n.LinkReuniao, " \t\r\n")
}

// Agendar marca a entrevista de quem está registrado (cenário 14): status agendado, tarefa do responsável com prazo no
// início e o evento, tudo na mesma transação. Sem usuário na identidade, quem agendou foi o agente.
func (s *Servico) Agendar(ctx context.Context, quem sessao.Identidade, candidatoID pgtype.UUID, n NovaEntrevista) (Entrevista, error) {
	n.LinkReuniao = strings.TrimSpace(n.LinkReuniao)
	if !n.valida() {
		return Entrevista{}, ErrInvalido
	}
	c, err := s.q.AcharCandidato(ctx, db.AcharCandidatoParams{TenantID: quem.TenantID, ID: candidatoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Entrevista{}, ErrNaoEncontrado
	}
	if err != nil {
		return Entrevista{}, fmt.Errorf("achar candidato: %w", err)
	}
	var e db.Entrevista
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		e, err = s.gravarAgendamento(ctx, tx, quem, c, n)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Entrevista{}, ErrConflito
	}
	if err != nil {
		return Entrevista{}, fmt.Errorf("agendar entrevista: %w", err)
	}
	return paraEntrevista(e), nil
}

func (s *Servico) gravarAgendamento(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, c db.Candidato, n NovaEntrevista) (db.Entrevista, error) {
	q := s.q.WithTx(tx)
	if _, err := q.MudarStatusCandidatoDe(ctx, db.MudarStatusCandidatoDeParams{
		Novo: "agendado", TenantID: quem.TenantID, ID: c.ID, Esperados: []string{"registrado"},
	}); err != nil {
		return db.Entrevista{}, err
	}
	responsavel := c.ResponsavelID
	if !responsavel.Valid {
		responsavel = quem.UsuarioID
	}
	tarefaID, err := tarefa.CriarNaTransacao(ctx, tx, quem.TenantID, quem.UsuarioID, tarefa.Nova{
		Descricao: recortar("Entrevista com "+c.Nome+" ("+c.Vaga+")", 500), ResponsavelID: responsavel,
		Prazo: pgtype.Timestamptz{Time: n.Inicio, Valid: true}, Prioridade: "alta",
	})
	if err != nil {
		return db.Entrevista{}, fmt.Errorf("tarefa da entrevista: %w", err)
	}
	e, err := q.CriarEntrevista(ctx, db.CriarEntrevistaParams{
		TenantID: quem.TenantID, CandidatoID: c.ID, Inicio: pgtype.Timestamptz{Time: n.Inicio, Valid: true},
		Fim: pgtype.Timestamptz{Time: n.Fim, Valid: true}, LinkReuniao: n.LinkReuniao, TarefaID: tarefaID, CriadoPor: quem.UsuarioID,
	})
	if err != nil {
		return db.Entrevista{}, fmt.Errorf("criar entrevista: %w", err)
	}
	return e, eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{
		Nome: eventoAgendada, Chave: e.ID.String(),
		Dados: eventos.Dados{"entrevistaId": e.ID.String(), "candidatoId": c.ID.String()}.ComID("tarefaId", tarefaID),
	})
}

// recortar corta por runa: a descrição da tarefa tem até 500 caracteres.
func recortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
