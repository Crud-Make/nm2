package painel

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/painel/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Status do lembrete (contrato: Lembrete.status).
const (
	Pendente  = "pendente"
	Concluido = "concluido"
)

// mensagemMax é o maxLength do contrato e o CHECK da migration 0110.
const mensagemMax = 500

var (
	// ErrMensagemInvalida é a mensagem vazia ou acima de 500 caracteres (422).
	ErrMensagemInvalida = errors.New("mensagem do lembrete inválida")
	// ErrDestinatarioInvalido é o paraUsuarioId de outro tenant, inexistente ou inativo (422, nada gravado).
	ErrDestinatarioInvalido = errors.New("destinatário do lembrete inválido")
	// ErrLembreteNaoEncontrado é o lembrete inexistente, de outro tenant ou de outra pessoa (404).
	ErrLembreteNaoEncontrado = errors.New("lembrete não encontrado")
)

// Lembrete é o schema Lembrete do contrato.
type Lembrete struct {
	ID            pgtype.UUID `json:"id"`
	ParaUsuarioID pgtype.UUID `json:"paraUsuarioId"`
	CriadoPor     string      `json:"criadoPor,omitempty"`
	Mensagem      string      `json:"mensagem"`
	Status        string      `json:"status"`
	CriadoEm      time.Time   `json:"criadoEm"`
	ConcluidoEm   *time.Time  `json:"concluidoEm,omitempty"`
}

// NovoLembrete é o pedido do admin; Chave é a Idempotency-Key (nula quando ausente).
type NovoLembrete struct {
	ParaUsuarioID pgtype.UUID
	Mensagem      string
	Chave         pgtype.Text
}

// CriarLembrete grava o recado do admin para um colaborador ativo do mesmo tenant; a mesma chave devolve o mesmo.
func CriarLembrete(ctx context.Context, b Banco, quem sessao.Identidade, n NovoLembrete) (Lembrete, error) {
	if n.Mensagem == "" || utf8.RuneCountInString(n.Mensagem) > mensagemMax {
		return Lembrete{}, ErrMensagemInvalida
	}
	l, err := db.New(b).CriarLembrete(ctx, db.CriarLembreteParams{
		TenantID: quem.TenantID, ParaUsuarioID: n.ParaUsuarioID, CriadoPor: quem.UsuarioID,
		Mensagem: n.Mensagem, ChaveIdempotencia: n.Chave,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Lembrete{}, ErrDestinatarioInvalido
	}
	if err != nil {
		return Lembrete{}, fmt.Errorf("criar lembrete: %w", err)
	}
	return Lembrete{ID: l.ID, ParaUsuarioID: l.ParaUsuarioID, Mensagem: l.Mensagem,
		Status: l.Status, CriadoEm: l.CriadoEm.Time, ConcluidoEm: quando(l.ConcluidoEm)}, nil
}

// ListarLembretes devolve os lembretes para quem está logado, pendentes primeiro; status vazio traz todos.
func ListarLembretes(ctx context.Context, b Banco, quem sessao.Identidade, status string) ([]Lembrete, error) {
	linhas, err := db.New(b).ListarLembretesPara(ctx, db.ListarLembretesParaParams{
		TenantID: quem.TenantID, ParaUsuarioID: quem.UsuarioID, Status: pgtype.Text{String: status, Valid: status != ""},
	})
	if err != nil {
		return nil, fmt.Errorf("listar lembretes: %w", err)
	}
	out := make([]Lembrete, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, Lembrete{ID: l.ID, ParaUsuarioID: l.ParaUsuarioID, CriadoPor: l.CriadoPorNome,
			Mensagem: l.Mensagem, Status: l.Status, CriadoEm: l.CriadoEm.Time, ConcluidoEm: quando(l.ConcluidoEm)})
	}
	return out, nil
}

// MudarStatusLembrete conclui ou reabre um lembrete do próprio destinatário; o de outra pessoa é não encontrado.
func MudarStatusLembrete(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, status string) (Lembrete, error) {
	l, err := db.New(b).MudarStatusLembrete(ctx, db.MudarStatusLembreteParams{
		TenantID: quem.TenantID, ID: id, ParaUsuarioID: quem.UsuarioID, Status: status,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Lembrete{}, ErrLembreteNaoEncontrado
	}
	if err != nil {
		return Lembrete{}, fmt.Errorf("mudar status do lembrete: %w", err)
	}
	return Lembrete{ID: l.ID, ParaUsuarioID: l.ParaUsuarioID, Mensagem: l.Mensagem,
		Status: l.Status, CriadoEm: l.CriadoEm.Time, ConcluidoEm: quando(l.ConcluidoEm)}, nil
}

func quando(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}
