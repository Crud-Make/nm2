package captacao

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/captacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/contato"
)

// formatoCodigo é o mesmo CHECK da 0103.
var formatoCodigo = regexp.MustCompile(`^[A-Za-z0-9_-]{6,32}$`)

// AbrirTrack acha o link pelo código, conta o clique (um por IP por link a cada 30 min) e devolve o nome do escritório.
func (m *Modulo) AbrirTrack(ctx context.Context, codigo, ip string) (string, error) {
	link, nome, err := m.linkPorCodigo(ctx, codigo)
	if err != nil {
		return "", err
	}
	if esgotado, _ := m.cliques.Tentar(link.ID.String() + "|" + ip); !esgotado {
		h := sha256.Sum256([]byte(ip))
		err = db.New(m.pool).RegistrarCliqueUtm(ctx, db.RegistrarCliqueUtmParams{TenantID: link.TenantID, LinkID: link.ID, IpHash: h[:]})
		if err != nil {
			return "", fmt.Errorf("registrar clique: %w", err)
		}
	}
	return nome, nil
}

// EnviarTrack cria ou acha o contato do tenant do link, grava a primeira origem e devolve o wa.me do escritório.
func (m *Modulo) EnviarTrack(ctx context.Context, codigo, nome, whatsapp string) (string, error) {
	nome = strings.TrimSpace(nome)
	if nome == "" {
		return "", ErrCampo{"nome"}
	}
	fone := foneBrasil(whatsapp)
	if fone == "" {
		return "", ErrCampo{"whatsapp"}
	}
	link, _, err := m.linkPorCodigo(ctx, codigo)
	if err != nil {
		return "", err
	}
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("abrir transação: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // sem efeito depois do commit
	contatoID, err := contato.Garantir(ctx, tx, contato.Dados{TenantID: link.TenantID, Canal: "whatsapp", IDExterno: fone, Nome: nome})
	if err == nil {
		_, err = db.New(tx).GravarOrigemContato(ctx, db.GravarOrigemContatoParams{ContatoID: contatoID, TenantID: link.TenantID, LinkID: link.ID})
	}
	if err = commitar(ctx, tx, err); err != nil {
		return "", fmt.Errorf("gravar contato do track: %w", err)
	}
	return "https://wa.me/" + strings.TrimPrefix(link.WhatsappE164, "+"), nil
}

// linkPorCodigo devolve o link e o nome do escritório; o tenant sai do link, nunca do pedido.
func (m *Modulo) linkPorCodigo(ctx context.Context, codigo string) (db.LinksUtm, string, error) {
	if !formatoCodigo.MatchString(codigo) {
		return db.LinksUtm{}, "", ErrNaoEncontrada // nem consulta o banco
	}
	l, err := db.New(m.pool).LinkUtmPorCodigo(ctx, codigo)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.LinksUtm{}, "", ErrNaoEncontrada
	}
	if err != nil {
		return db.LinksUtm{}, "", fmt.Errorf("link por código: %w", err)
	}
	return l.LinksUtm, l.NomeEscritorio, nil
}
