package usuario

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// DefinirCerebro grava a primeira senha; quem define vira o dono (spec 065).
func (m *Modulo) DefinirCerebro(ctx context.Context, quem sessao.Identidade, senha string) error {
	if senhaFraca(senha, normalizarEmail(quem.Email)) {
		return ErrSenhaFraca
	}
	n, err := db.New(m.pool).DefinirCerebroSenha(ctx, db.DefinirCerebroSenhaParams{
		TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, SenhaHash: gerarHash(senha)})
	if err != nil {
		return fmt.Errorf("definir senha do cérebro: %w", err)
	}
	if n == 0 {
		return errCerebroDefinida
	}
	return nil
}

// TrocarCerebro pede a senha atual e só aceita o dono.
func (m *Modulo) TrocarCerebro(ctx context.Context, quem sessao.Identidade, atual, nova string) error {
	if err := m.conferirCerebro(ctx, quem, atual); err != nil {
		return err
	}
	if senhaFraca(nova, normalizarEmail(quem.Email)) {
		return ErrSenhaFraca
	}
	_, err := db.New(m.pool).TrocarCerebroSenha(ctx, db.TrocarCerebroSenhaParams{
		TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, SenhaHash: gerarHash(nova)})
	if err != nil {
		return fmt.Errorf("trocar senha do cérebro: %w", err)
	}
	return nil
}

// DestravarCerebro libera a sessão do dono por 30 min.
func (m *Modulo) DestravarCerebro(ctx context.Context, quem sessao.Identidade, senha string) (time.Time, error) {
	if err := m.conferirCerebro(ctx, quem, senha); err != nil {
		return time.Time{}, err
	}
	ate := time.Now().Add(prazoDestrava)
	err := db.New(m.pool).DestravarCerebro(ctx, db.DestravarCerebroParams{
		SessaoID: quem.SessaoID, TenantID: quem.TenantID, ExpiraEm: pgtype.Timestamptz{Time: ate, Valid: true}})
	if err != nil {
		return time.Time{}, fmt.Errorf("destravar cérebro: %w", err)
	}
	return ate, nil
}

// conferirCerebro aplica o limite de tentativas por escritório antes do argon2 e só conta o erro de senha.
func (m *Modulo) conferirCerebro(ctx context.Context, quem sessao.Identidade, senha string) error {
	s, err := db.New(m.pool).CerebroSenha(ctx, quem.TenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errCerebroSemSenha
	}
	if err != nil {
		return fmt.Errorf("ler senha do cérebro: %w", err)
	}
	if s.UsuarioID != quem.UsuarioID {
		return errCerebroNaoDono
	}
	chave := fmt.Sprintf("%x", quem.TenantID.Bytes)
	if esgotado, espera := m.falhasCerebro.Esgotado(chave); esgotado {
		return errEsgotado{espera}
	}
	m.argon <- struct{}{}
	certa, err := m.conferir(s.SenhaHash, senha)
	<-m.argon
	if err != nil {
		return fmt.Errorf("conferir senha do cérebro: %w", err)
	}
	if !certa {
		m.falhasCerebro.Somar(chave)
		return errSenhaAtual
	}
	m.falhasCerebro.Zerar(chave)
	return nil
}

type errEsgotado struct{ espera time.Duration }

func (errEsgotado) Error() string { return "muitas tentativas" }
