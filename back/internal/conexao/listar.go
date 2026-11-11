package conexao

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Situações do contrato (schema Conexao).
const (
	Conectado    = "conectado"
	NaoConectado = "nao_conectado"
	Caiu         = "caiu"
	VenceLogo    = "vence_logo"
)

const (
	validadeInstagram = 60 * 24 * time.Hour // token de 60 dias, contado da gravação (spec 007, item 4)
	avisoVencimento   = 7 * 24 * time.Hour
)

// Cartao é um dos 4 cartões da tela; zero em Conta, UltimaEm e VenceEm = ausente.
type Cartao struct {
	Tipo     string
	Situacao string
	Conta    string
	UltimaEm time.Time
	VenceEm  time.Time
}

// Listar monta os cartões na ordem da tela: WhatsApp, Instagram, Outlook, Google Agenda.
func (m *Modulo) Listar(ctx context.Context, tenantID pgtype.UUID) ([]Cartao, error) {
	wa, err := m.cartaoMeta(ctx, tenantID, "whatsapp", m.whatsapp)
	if err != nil {
		return nil, err
	}
	ig, err := m.cartaoMeta(ctx, tenantID, "instagram", m.instagram)
	if err != nil {
		return nil, err
	}
	ol, err := m.cartaoOutlook(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	ga, err := m.cartaoAgenda(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return []Cartao{wa, ig, ol, ga}, nil
}

func (m *Modulo) cartaoMeta(ctx context.Context, tenantID pgtype.UUID, tipo string, c Canal) (Cartao, error) {
	s, err := c.Situacao(ctx, tenantID)
	if err != nil {
		return Cartao{}, err
	}
	cartao := Cartao{Tipo: tipo, Situacao: NaoConectado}
	if !s.Existe || !s.TemToken {
		return cartao, nil
	}
	cartao.Conta, cartao.Situacao = s.Conta, Conectado
	if cartao.UltimaEm, err = m.conversas.UltimaEntrada(ctx, tenantID, tipo); err != nil {
		return Cartao{}, err
	}
	if tipo == "instagram" && !s.GravadoEm.IsZero() {
		cartao.VenceEm = s.GravadoEm.Add(validadeInstagram)
		if cartao.VenceEm.Sub(m.agora()) <= avisoVencimento {
			cartao.Situacao = VenceLogo
		}
	}
	if !s.CaiuEm.IsZero() {
		cartao.Situacao = Caiu
	}
	return cartao, nil
}

func (m *Modulo) cartaoOutlook(ctx context.Context, tenantID pgtype.UUID) (Cartao, error) {
	s, err := m.email.SituacaoEmail(ctx, tenantID)
	if err != nil {
		return Cartao{}, err
	}
	if s.Endereco == "" {
		return Cartao{Tipo: "outlook", Situacao: NaoConectado}, nil
	}
	return Cartao{Tipo: "outlook", Situacao: Conectado, Conta: s.Endereco, UltimaEm: s.UltimaEm}, nil
}

func (m *Modulo) cartaoAgenda(ctx context.Context, tenantID pgtype.UUID) (Cartao, error) {
	e, err := m.agenda.VerAgenda(ctx, tenantID)
	if err != nil {
		return Cartao{}, err
	}
	cartao := Cartao{Tipo: "google_agenda", Situacao: NaoConectado}
	switch e.Status {
	case "conectada":
		cartao.Situacao, cartao.Conta = Conectado, e.CalendarioNome
	case "desconectada": // o Google revogou a autorização (spec 006, cenário 4)
		cartao.Situacao = Caiu
	}
	return cartao, nil
}
