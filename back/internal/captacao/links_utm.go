package captacao

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// ErrCampo é a entrada recusada (422); a mensagem diz qual campo.
type ErrCampo struct{ Campo string }

func (e ErrCampo) Error() string { return "campo inválido: " + e.Campo }

// NovoLinkUtm é o pedido do gerador de links de campanha (spec 047, B1).
type NovoLinkUtm struct {
	Source, Medium, Campaign, Term, Content, WhatsApp string
	CriadoPor                                         string // id do usuário ou "ia"
}

// LinkUtm é o link gravado com a contagem de cliques.
type LinkUtm struct {
	db.LinksUtm
	Cliques int64
}

const tentativasCodigo = 3

// CriarLinkUtm valida, normaliza o WhatsApp em E.164 +55 e grava com um código curto aleatório.
func (m *Modulo) CriarLinkUtm(ctx context.Context, tenant pgtype.UUID, n NovoLinkUtm) (LinkUtm, error) {
	fone, err := validarLinkUtm(n)
	if err != nil {
		return LinkUtm{}, err
	}
	p := db.CriarLinkUtmParams{
		TenantID: tenant, UtmSource: strings.TrimSpace(n.Source), UtmMedium: texto(strings.TrimSpace(n.Medium)),
		UtmCampaign: texto(strings.TrimSpace(n.Campaign)), UtmTerm: texto(strings.TrimSpace(n.Term)),
		UtmContent: texto(strings.TrimSpace(n.Content)), WhatsappE164: "+" + fone, CriadoPor: n.CriadoPor,
	}
	for range tentativasCodigo {
		if p.Codigo, err = codigoCurto(); err != nil {
			return LinkUtm{}, err
		}
		l, err := db.New(m.pool).CriarLinkUtm(ctx, p)
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			continue // código repetido: sorteia outro
		}
		if err != nil {
			return LinkUtm{}, fmt.Errorf("criar link utm: %w", err)
		}
		return LinkUtm{LinksUtm: l}, nil
	}
	return LinkUtm{}, errors.New("criar link utm: código repetido em todas as tentativas")
}

// ListarLinksUtm devolve os links do escritório, mais novo primeiro, com os cliques.
func (m *Modulo) ListarLinksUtm(ctx context.Context, tenant pgtype.UUID) ([]LinkUtm, error) {
	linhas, err := db.New(m.pool).ListarLinksUtm(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar links utm: %w", err)
	}
	links := make([]LinkUtm, len(linhas))
	for i, l := range linhas {
		links[i] = LinkUtm{LinksUtm: db.LinksUtm{
			ID: l.ID, TenantID: l.TenantID, Codigo: l.Codigo, UtmSource: l.UtmSource, UtmMedium: l.UtmMedium,
			UtmCampaign: l.UtmCampaign, UtmTerm: l.UtmTerm, UtmContent: l.UtmContent,
			WhatsappE164: l.WhatsappE164, CriadoPor: l.CriadoPor, CriadoEm: l.CriadoEm,
		}, Cliques: l.Cliques}
	}
	return links, nil
}

func validarLinkUtm(n NovoLinkUtm) (string, error) {
	obrigatorios := []struct{ campo, valor string }{
		{"utmSource", n.Source}, {"utmMedium", n.Medium}, {"utmCampaign", n.Campaign}, {"whatsapp", n.WhatsApp},
	}
	for _, o := range obrigatorios {
		if strings.TrimSpace(o.valor) == "" {
			return "", ErrCampo{o.campo}
		}
	}
	fone := foneBrasil(n.WhatsApp)
	if fone == "" {
		return "", ErrCampo{"whatsapp"}
	}
	return fone, nil
}

// foneBrasil devolve os dígitos 55DDDNNNN quando o número é do Brasil; vazio se não for.
func foneBrasil(bruto string) string {
	d := normalizarTelefone(bruto)
	if !strings.HasPrefix(d, "55") || (len(d) != 12 && len(d) != 13) {
		return ""
	}
	return d
}

// codigoCurto são 6 bytes aleatórios em base64url: 8 caracteres, cabe no CHECK da 0103.
func codigoCurto() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("sortear código: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
