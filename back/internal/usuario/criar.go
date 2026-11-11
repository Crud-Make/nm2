package usuario

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/usuario/internal/db"
)

// ErrSenhaFraca é a senha fora da regra da spec 002: de 8 a 128 caracteres e diferente do e-mail.
var ErrSenhaFraca = errors.New("senha precisa ter de 8 a 128 caracteres e ser diferente do e-mail")

// ErrEmailEmUso é o e-mail que já tem conta: o e-mail é único no sistema todo (spec 002).
var ErrEmailEmUso = errors.New("e-mail já cadastrado")

// Novo é o usuário a cadastrar; a senha chega crua e só o hash argon2id é gravado.
type Novo struct {
	Email string
	Nome  string
	Papel sessao.Papel
	Senha string
}

// CriarAdmin cria o escritório e o primeiro admin numa transação: falhou um, não fica o outro.
func CriarAdmin(ctx context.Context, pool *pgxpool.Pool, escritorio string, n Novo) (pgtype.UUID, error) {
	n.Papel = sessao.Admin
	var tenantID pgtype.UUID
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var err error
		if tenantID, err = db.New(tx).CriarTenant(ctx, escritorio); err != nil {
			return fmt.Errorf("criar escritório: %w", err)
		}
		return criar(ctx, db.New(tx), tenantID, n)
	})
	return tenantID, err
}

// Criar cadastra um usuário num escritório que já existe (usado pelos testes até o convite chegar).
func Criar(ctx context.Context, pool *pgxpool.Pool, tenantID pgtype.UUID, n Novo) error {
	return criar(ctx, db.New(pool), tenantID, n)
}

func criar(ctx context.Context, q *db.Queries, tenantID pgtype.UUID, n Novo) error {
	email := normalizarEmail(n.Email)
	if senhaFraca(n.Senha, email) {
		return ErrSenhaFraca
	}
	_, err := q.CriarUsuario(ctx, db.CriarUsuarioParams{
		TenantID:  tenantID,
		Email:     email,
		Nome:      n.Nome,
		Papel:     string(n.Papel),
		SenhaHash: gerarHash(n.Senha),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrEmailEmUso // ON CONFLICT DO NOTHING não devolve linha
	}
	if err != nil {
		return fmt.Errorf("criar usuário: %w", err)
	}
	return nil
}

// senhaFraca aplica a regra da spec 002 para o e-mail já normalizado.
func senhaFraca(senha, email string) bool {
	tamanho := utf8.RuneCountInString(senha)
	return tamanho < 8 || tamanho > 128 || normalizarEmail(senha) == email
}
