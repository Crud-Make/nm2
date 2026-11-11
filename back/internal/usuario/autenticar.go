package usuario

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/usuario/internal/db"
)

// errCredenciais cobre senha errada, e-mail inexistente e usuário desativado: a resposta não diz qual.
var errCredenciais = errors.New("credenciais invalidas")

// credencial é o que o login sabe do e-mail antes de conferir a senha.
type credencial struct {
	achou bool
	ativo bool
	hash  string
}

// autenticar confere a senha e abre a sessão; devolve o token cru, que só vai para o cookie.
func (m *Modulo) autenticar(ctx context.Context, email, senha, ip string) (string, db.BuscarUsuarioPorEmailRow, error) {
	q := db.New(m.pool)
	u, err := q.BuscarUsuarioPorEmail(ctx, email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", u, fmt.Errorf("buscar usuário: %w", err)
	}
	c := credencial{achou: err == nil, ativo: u.Ativo, hash: u.SenhaHash}
	if err := m.verificar(ctx, c, senha); err != nil {
		return "", u, err
	}
	token := novoToken()
	_, err = q.CriarSessao(ctx, db.CriarSessaoParams{TenantID: u.TenantID, UsuarioID: u.ID, TokenHash: sessao.HashToken(token), Ip: ip})
	if err != nil {
		return "", u, fmt.Errorf("criar sessão: %w", err)
	}
	return token, u, nil
}

// verificar roda o argon2 uma vez em todo caso, inclusive para e-mail inexistente: o tempo não revela a conta.
func (m *Modulo) verificar(ctx context.Context, c credencial, senha string) error {
	hash := c.hash
	if !c.achou {
		hash = hashFalso()
	}
	certa, err := m.conferirLimitado(ctx, hash, senha)
	if err != nil {
		return err
	}
	if !c.achou || !c.ativo || !certa {
		return errCredenciais
	}
	return nil
}

// conferirLimitado segura no máximo verificacoesJunto argon2 ao mesmo tempo.
func (m *Modulo) conferirLimitado(ctx context.Context, hash, senha string) (bool, error) {
	select {
	case m.argon <- struct{}{}:
	case <-ctx.Done():
		return false, fmt.Errorf("esperar vez do argon2: %w", ctx.Err())
	}
	defer func() { <-m.argon }()
	return m.conferir(hash, senha)
}

// novoToken tem 32 bytes de crypto/rand em base64url (spec 002).
func novoToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand nunca devolve erro: falhando, derruba o processo
	return base64.RawURLEncoding.EncodeToString(b)
}
