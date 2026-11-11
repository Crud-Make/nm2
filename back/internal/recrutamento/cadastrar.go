package recrutamento

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// Novo é o corpo de POST /v1/candidatos.
type Novo struct {
	Nome     string `json:"nome"`
	Vaga     string `json:"vaga"`
	Whatsapp string `json:"whatsapp"`
	Email    string `json:"email"`
	Notas    string `json:"notas"`
}

// Criado é o CandidatoCriado: o link só aparece aqui.
type Criado struct {
	Candidato
	Link         string    `json:"link"`
	LinkExpiraEm time.Time `json:"linkExpiraEm"`
}

// Cadastrar cria o candidato e o link de 7 dias na mesma transação (cenários 1 e 2).
func (s *Servico) Cadastrar(ctx context.Context, quem sessao.Identidade, n Novo) (Criado, error) {
	p, err := validarNovo(quem, n)
	if err != nil {
		return Criado{}, err
	}
	token, hash, err := novoToken()
	if err != nil {
		return Criado{}, fmt.Errorf("gerar token: %w", err)
	}
	var out Criado
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		c, err := q.CriarCandidato(ctx, p)
		if err != nil {
			return fmt.Errorf("criar candidato: %w", err)
		}
		l, err := q.CriarLinkCandidato(ctx, db.CriarLinkCandidatoParams{TenantID: quem.TenantID, CandidatoID: c.ID, TokenHash: hash})
		if err != nil {
			return fmt.Errorf("criar link: %w", err)
		}
		out = Criado{Candidato: paraCandidato(c), Link: "/interview/" + token, LinkExpiraEm: l.ExpiraEm.Time}
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{
			Nome: eventoCadastrado, Chave: c.ID.String(), Dados: eventos.Dados{"candidatoId": c.ID.String()},
		})
	})
	return out, err
}

func validarNovo(quem sessao.Identidade, n Novo) (db.CriarCandidatoParams, error) {
	nome, vaga := strings.TrimSpace(n.Nome), strings.TrimSpace(n.Vaga)
	if nome == "" || vaga == "" || len(nome) > 120 || len(vaga) > 120 || len(n.Notas) > 2000 {
		return db.CriarCandidatoParams{}, ErrInvalido
	}
	tel, err := normalizarWhatsapp(n.Whatsapp)
	if err != nil {
		return db.CriarCandidatoParams{}, ErrInvalido
	}
	email := pgtype.Text{}
	if e := strings.TrimSpace(n.Email); e != "" {
		if _, err := mail.ParseAddress(e); err != nil || len(e) > 254 {
			return db.CriarCandidatoParams{}, ErrInvalido
		}
		email = pgtype.Text{String: strings.ToLower(e), Valid: true}
	}
	return db.CriarCandidatoParams{
		TenantID: quem.TenantID, Nome: nome, Email: email, WhatsappE164: tel, Vaga: vaga,
		Notas: strings.TrimSpace(n.Notas), CriadoPor: quem.UsuarioID,
	}, nil
}
