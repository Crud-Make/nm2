package custos

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// CustoEntrada é o schema CustoPlataformaEntrada.
type CustoEntrada struct {
	Servico     string       `json:"servico"`
	Ativo       bool         `json:"ativo"`
	Valor       *float64     `json:"valor,omitempty"`
	Moeda       string       `json:"moeda"`
	Ciclo       string       `json:"ciclo"`
	DiaCobranca *int16       `json:"diaCobranca,omitempty"`
	MesCobranca *int16       `json:"mesCobranca,omitempty"`
	CartaoID    *pgtype.UUID `json:"cartaoId,omitempty"`
	Observacao  *string      `json:"observacao,omitempty"`
}

// Custo é o schema CustoPlataforma.
type Custo struct {
	ID pgtype.UUID `json:"id"`
	CustoEntrada
	CartaoApelido *string   `json:"cartaoApelido,omitempty"`
	CriadoEm      time.Time `json:"criadoEm"`
}

func (e CustoEntrada) valida() error {
	switch {
	case e.Servico == "" || len([]rune(e.Servico)) > 80,
		e.Valor != nil && *e.Valor < 0,
		e.Moeda != "BRL" && e.Moeda != "USD",
		e.Ciclo != "mensal" && e.Ciclo != "anual" && e.Ciclo != "consumo",
		e.DiaCobranca != nil && (*e.DiaCobranca < 1 || *e.DiaCobranca > 31),
		e.MesCobranca != nil && (*e.MesCobranca < 1 || *e.MesCobranca > 12),
		e.Observacao != nil && len([]rune(*e.Observacao)) > 500:
		return ErrInvalido
	}
	return nil
}

// selecaoCusto lê o custo com o apelido do cartão; $1 é o tenant.
const selecaoCusto = `SELECT c.id, c.servico, c.ativo, c.valor::float8, c.moeda, c.ciclo, c.dia_cobranca, c.mes_cobranca,
	c.cartao_id, c.observacao, k.apelido, c.criado_em
	FROM custos_plataforma c LEFT JOIN cartoes_conta k ON k.tenant_id = c.tenant_id AND k.id = c.cartao_id
	WHERE c.tenant_id = $1`

func lerCusto(r pgx.Row) (Custo, error) {
	var c Custo
	var cartao pgtype.UUID
	err := r.Scan(&c.ID, &c.Servico, &c.Ativo, &c.Valor, &c.Moeda, &c.Ciclo, &c.DiaCobranca, &c.MesCobranca,
		&cartao, &c.Observacao, &c.CartaoApelido, &c.CriadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNaoEncontrado
	}
	if cartao.Valid {
		c.CartaoID = &cartao
	}
	return c, err
}

// ListarCustos devolve os custos da plataforma do tenant.
func ListarCustos(ctx context.Context, b Banco, tenant pgtype.UUID) ([]Custo, error) {
	rows, err := b.Query(ctx, selecaoCusto+` ORDER BY c.servico LIMIT 500`, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar custos: %w", err)
	}
	defer rows.Close()
	out := []Custo{}
	for rows.Next() {
		c, err := lerCusto(rows)
		if err != nil {
			return nil, fmt.Errorf("ler custo: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SalvarCusto cria (id inválido) ou atualiza um custo do tenant; cartão de outro tenant falha na FK e vira 400.
func SalvarCusto(ctx context.Context, b Banco, tenant, id pgtype.UUID, e CustoEntrada) (Custo, error) {
	if err := e.valida(); err != nil {
		return Custo{}, err
	}
	sql := `INSERT INTO custos_plataforma (tenant_id, servico, ativo, valor, moeda, ciclo, dia_cobranca, mes_cobranca, cartao_id, observacao)
		SELECT $1, $3, $4, $5, $6, $7, $8, $9, $10, $11 WHERE $2::uuid IS NULL RETURNING id`
	if id.Valid {
		sql = `UPDATE custos_plataforma SET servico = $3, ativo = $4, valor = $5, moeda = $6, ciclo = $7, dia_cobranca = $8,
			mes_cobranca = $9, cartao_id = $10, observacao = $11 WHERE tenant_id = $1 AND id = $2 RETURNING id`
	}
	var salvo pgtype.UUID
	err := b.QueryRow(ctx, sql, tenant, id, e.Servico, e.Ativo, e.Valor, e.Moeda, e.Ciclo, e.DiaCobranca, e.MesCobranca,
		e.CartaoID, e.Observacao).Scan(&salvo)
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return Custo{}, ErrNaoEncontrado
	case errors.As(err, &pg) && pg.Code == "23503":
		return Custo{}, ErrInvalido
	case err != nil:
		return Custo{}, fmt.Errorf("salvar custo: %w", err)
	}
	return lerCusto(b.QueryRow(ctx, selecaoCusto+` AND c.id = $2`, tenant, salvo))
}

// ApagarCusto apaga um custo do tenant.
func ApagarCusto(ctx context.Context, b Banco, tenant, id pgtype.UUID) error {
	t, err := b.Exec(ctx, `DELETE FROM custos_plataforma WHERE tenant_id = $1 AND id = $2`, tenant, id)
	if err != nil {
		return fmt.Errorf("apagar custo: %w", err)
	}
	if t.RowsAffected() == 0 {
		return ErrNaoEncontrado
	}
	return nil
}
