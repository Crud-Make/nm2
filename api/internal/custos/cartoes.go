package custos

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ultimos4Valido   = regexp.MustCompile(`^[0-9]{4}$`)
	vencimentoValido = regexp.MustCompile(`^(0[1-9]|1[0-2])/[0-9]{2}$`)
)

// CartaoEntrada é o schema CartaoDaContaEntrada.
type CartaoEntrada struct {
	Apelido    string  `json:"apelido"`
	Bandeira   *string `json:"bandeira,omitempty"`
	Ultimos4   *string `json:"ultimos4,omitempty"`
	Vencimento *string `json:"vencimento,omitempty"`
	Ativo      bool    `json:"ativo"`
	Observacao *string `json:"observacao,omitempty"`
}

// Cartao é o schema CartaoDaConta.
type Cartao struct {
	ID pgtype.UUID `json:"id"`
	CartaoEntrada
	CriadoEm time.Time `json:"criadoEm"`
}

func (e CartaoEntrada) valida() error {
	switch {
	case e.Apelido == "" || len([]rune(e.Apelido)) > 60,
		e.Bandeira != nil && len([]rune(*e.Bandeira)) > 30,
		e.Ultimos4 != nil && !ultimos4Valido.MatchString(*e.Ultimos4),
		e.Vencimento != nil && !vencimentoValido.MatchString(*e.Vencimento),
		e.Observacao != nil && len([]rune(*e.Observacao)) > 300:
		return ErrInvalido
	}
	return nil
}

const colunasCartao = `id, apelido, bandeira, ultimos4, vencimento, ativo, observacao, criado_em`

func lerCartao(r pgx.Row) (Cartao, error) {
	var c Cartao
	err := r.Scan(&c.ID, &c.Apelido, &c.Bandeira, &c.Ultimos4, &c.Vencimento, &c.Ativo, &c.Observacao, &c.CriadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNaoEncontrado
	}
	return c, err
}

// ListarCartoes devolve os cartões do tenant.
func ListarCartoes(ctx context.Context, b Banco, tenant pgtype.UUID) ([]Cartao, error) {
	rows, err := b.Query(ctx, `SELECT `+colunasCartao+` FROM cartoes_conta WHERE tenant_id = $1 ORDER BY apelido LIMIT 200`, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar cartões: %w", err)
	}
	defer rows.Close()
	out := []Cartao{}
	for rows.Next() {
		c, err := lerCartao(rows)
		if err != nil {
			return nil, fmt.Errorf("ler cartão: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CriarCartao registra um cartão no tenant.
func CriarCartao(ctx context.Context, b Banco, tenant pgtype.UUID, e CartaoEntrada) (Cartao, error) {
	if err := e.valida(); err != nil {
		return Cartao{}, err
	}
	c, err := lerCartao(b.QueryRow(ctx, `INSERT INTO cartoes_conta (tenant_id, apelido, bandeira, ultimos4, vencimento, ativo, observacao)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+colunasCartao,
		tenant, e.Apelido, e.Bandeira, e.Ultimos4, e.Vencimento, e.Ativo, e.Observacao))
	if err != nil {
		return c, fmt.Errorf("criar cartão: %w", err)
	}
	return c, nil
}

// AtualizarCartao troca os dados de um cartão do tenant.
func AtualizarCartao(ctx context.Context, b Banco, tenant, id pgtype.UUID, e CartaoEntrada) (Cartao, error) {
	if err := e.valida(); err != nil {
		return Cartao{}, err
	}
	c, err := lerCartao(b.QueryRow(ctx, `UPDATE cartoes_conta SET apelido = $3, bandeira = $4, ultimos4 = $5, vencimento = $6,
		ativo = $7, observacao = $8 WHERE tenant_id = $1 AND id = $2 RETURNING `+colunasCartao,
		tenant, id, e.Apelido, e.Bandeira, e.Ultimos4, e.Vencimento, e.Ativo, e.Observacao))
	if err != nil {
		return c, fmt.Errorf("atualizar cartão: %w", err)
	}
	return c, nil
}

// ApagarCartao apaga um cartão do tenant; os custos ligados ficam sem cartão (FK).
func ApagarCartao(ctx context.Context, b Banco, tenant, id pgtype.UUID) error {
	t, err := b.Exec(ctx, `DELETE FROM cartoes_conta WHERE tenant_id = $1 AND id = $2`, tenant, id)
	if err != nil {
		return fmt.Errorf("apagar cartão: %w", err)
	}
	if t.RowsAffected() == 0 {
		return ErrNaoEncontrado
	}
	return nil
}
