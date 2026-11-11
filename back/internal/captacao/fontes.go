package captacao

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// Fonte é uma porta de entrada de leads do escritório.
type Fonte struct {
	ID               pgtype.UUID
	Nome             string
	Token            string
	Ativa            bool
	TemSegredo       bool
	TemplateID       pgtype.UUID
	IAChama          bool
	RedirecionarPara string
	UltimaChegadaEm  time.Time
}

// Dados são os campos que o admin muda; nulo = não muda.
type Dados struct {
	Nome             *string
	Ativa            *bool
	TemplateID       *pgtype.UUID
	IAChama          *bool
	RedirecionarPara *string
}

// novoSegredoAleatorio devolve 32 bytes aleatórios em base64url: serve de token da URL e de segredo da assinatura.
func novoSegredoAleatorio() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("sortear bytes: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// ListarFontes devolve as fontes do escritório, da mais antiga para a mais nova.
func (m *Modulo) ListarFontes(ctx context.Context, tenantID pgtype.UUID) ([]Fonte, error) {
	linhas, err := db.New(m.pool).ListarFontes(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar fontes: %w", err)
	}
	fontes := make([]Fonte, len(linhas))
	for i, l := range linhas {
		fontes[i] = Fonte{
			ID: l.ID, Nome: l.Nome, Token: l.Token, Ativa: l.Ativa, TemSegredo: l.TemSegredo, TemplateID: l.TemplateID,
			IAChama: l.IaChama, RedirecionarPara: l.RedirecionarPara.String, UltimaChegadaEm: l.UltimaChegadaEm.Time,
		}
	}
	return fontes, nil
}

// CriarFonte grava a fonte com um token novo; devolve a fonte já com a URL montável.
func (m *Modulo) CriarFonte(ctx context.Context, tenantID pgtype.UUID, d Dados) (Fonte, error) {
	token, err := novoSegredoAleatorio()
	if err != nil {
		return Fonte{}, err
	}
	p := db.CriarFonteParams{TenantID: tenantID, Nome: *d.Nome, Token: token, Ativa: true}
	if d.Ativa != nil {
		p.Ativa = *d.Ativa
	}
	if d.TemplateID != nil {
		p.TemplateID = *d.TemplateID
	}
	p.IaChama = d.IAChama != nil && *d.IAChama
	if d.RedirecionarPara != nil && *d.RedirecionarPara != "" {
		p.RedirecionarPara = pgtype.Text{String: *d.RedirecionarPara, Valid: true}
	}
	r, err := db.New(m.pool).CriarFonte(ctx, p)
	if err != nil {
		return Fonte{}, fmt.Errorf("criar fonte: %w", err)
	}
	return m.fonteDe(ctx, tenantID, r.ID)
}

// AlterarFonte muda só o que veio; fonte de outro escritório é ErrNaoEncontrada.
func (m *Modulo) AlterarFonte(ctx context.Context, tenantID, id pgtype.UUID, d Dados) (Fonte, error) {
	p := db.AlterarFonteParams{TenantID: tenantID, ID: id}
	if d.Nome != nil {
		p.Nome = pgtype.Text{String: *d.Nome, Valid: true}
	}
	if d.Ativa != nil {
		p.Ativa = pgtype.Bool{Bool: *d.Ativa, Valid: true}
	}
	if d.TemplateID != nil {
		p.TemplateID = *d.TemplateID
	}
	if d.IAChama != nil {
		p.IaChama = pgtype.Bool{Bool: *d.IAChama, Valid: true}
	}
	if d.RedirecionarPara != nil {
		p.RedirecionarPara = pgtype.Text{String: *d.RedirecionarPara, Valid: true}
	}
	if _, err := db.New(m.pool).AlterarFonte(ctx, p); errors.Is(err, pgx.ErrNoRows) {
		return Fonte{}, ErrNaoEncontrada
	} else if err != nil {
		return Fonte{}, fmt.Errorf("alterar fonte: %w", err)
	}
	return m.fonteDe(ctx, tenantID, id)
}

func (m *Modulo) fonteDe(ctx context.Context, tenantID, id pgtype.UUID) (Fonte, error) {
	fontes, err := m.ListarFontes(ctx, tenantID)
	if err != nil {
		return Fonte{}, err
	}
	for _, f := range fontes {
		if f.ID == id {
			return f, nil
		}
	}
	return Fonte{}, ErrNaoEncontrada
}
