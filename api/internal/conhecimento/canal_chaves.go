package conhecimento

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// prefixoCanal marca a chave do canal do Claude (decisão 034); o resto são 32 bytes em base64url.
const prefixoCanal = "nmcc_"

// ChaveCanal é o schema ChaveCanal do contrato; o segredo só sai no ChaveCanalCriada.
type ChaveCanal struct {
	ID         string     `json:"id"`
	Nome       string     `json:"nome"`
	CriadaEm   time.Time  `json:"criadaEm"`
	UsadaEm    *time.Time `json:"usadaEm"`
	RevogadaEm *time.Time `json:"revogadaEm"`
	Segredo    string     `json:"segredo,omitempty"`
}

// CriarChaveCanal gera a chave, grava só o SHA-256 e devolve o segredo, que não volta a aparecer (spec 095, item 1).
func (s *Servico) CriarChaveCanal(ctx context.Context, quem sessao.Identidade, nome string) (ChaveCanal, error) {
	bruto := make([]byte, 32)
	_, _ = rand.Read(bruto) // crypto/rand.Read não falha (Go 1.24+)
	segredo := prefixoCanal + base64.RawURLEncoding.EncodeToString(bruto)
	l, err := db.New(s.pool).CriarTokenCanal(ctx, db.CriarTokenCanalParams{
		TenantID: quem.TenantID, Nome: nome, Hash: hashDaChave(segredo), CriadoPor: quem.UsuarioID,
	})
	if err != nil {
		return ChaveCanal{}, fmt.Errorf("criar chave do canal: %w", err)
	}
	c := deChave(db.ListarTokensCanalRow(l))
	c.Segredo = segredo
	return c, nil
}

// ListarChavesCanal devolve as chaves do tenant, sem segredo nem hash.
func (s *Servico) ListarChavesCanal(ctx context.Context, tenant pgtype.UUID) ([]ChaveCanal, error) {
	ls, err := db.New(s.pool).ListarTokensCanal(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar chaves do canal: %w", err)
	}
	itens := make([]ChaveCanal, 0, len(ls))
	for _, l := range ls {
		itens = append(itens, deChave(l))
	}
	return itens, nil
}

// RevogarChaveCanal vale na próxima chamada; revogar de novo passa, a de outro tenant é 404.
func (s *Servico) RevogarChaveCanal(ctx context.Context, tenant, id pgtype.UUID) error {
	q := db.New(s.pool)
	n, err := q.RevogarTokenCanal(ctx, db.RevogarTokenCanalParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("revogar chave do canal: %w", err)
	}
	if n > 0 {
		return nil
	}
	existe, err := q.ExisteTokenCanal(ctx, db.ExisteTokenCanalParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("conferir chave do canal: %w", err)
	}
	if !existe {
		return ErrNaoEncontrada
	}
	return nil
}

func hashDaChave(segredo string) []byte {
	soma := sha256.Sum256([]byte(segredo))
	return soma[:]
}

func deChave(l db.ListarTokensCanalRow) ChaveCanal {
	return ChaveCanal{ID: l.ID.String(), Nome: l.Nome, CriadaEm: l.CriadoEm.Time, UsadaEm: momento(l.UsadoEm), RevogadaEm: momento(l.RevogadoEm)}
}
