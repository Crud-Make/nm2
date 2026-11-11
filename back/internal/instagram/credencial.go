package instagram

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/instagram/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
)

// Envio fala com a Graph API do Instagram em nome do escritório; o token fica cifrado no canal.
type Envio struct {
	pool  *pgxpool.Pool
	cifra *cifra.Cifra
	http  *http.Client
	base  string // GraphURL; o teste aponta para a Meta falsa
}

// NovoEnvio recebe o cliente HTTP de fora para o teste trocar a Meta por um httptest.
func NovoEnvio(pool *pgxpool.Pool, c *cifra.Cifra, cliente *http.Client, base string) *Envio {
	return &Envio{pool: pool, cifra: c, http: cliente, base: base}
}

type canalEnvio struct {
	igContaID string
	token     string
}

// canal lê a conta e o token do escritório; sem token, meta.ErrSemCredencial.
func (e *Envio) canal(ctx context.Context, tenantID pgtype.UUID) (canalEnvio, error) {
	c, err := db.New(e.pool).CanalDeEnvio(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && len(c.TokenCifrado) == 0 {
		return canalEnvio{}, meta.ErrSemCredencial
	}
	if err != nil {
		return canalEnvio{}, fmt.Errorf("canal de envio do instagram: %w", err)
	}
	// O tenant é o dado associado: token copiado para a linha de outro escritório não decifra.
	token, err := e.cifra.Decifrar(c.TokenCifrado, tenantID.Bytes[:])
	if err != nil {
		return canalEnvio{}, fmt.Errorf("token do instagram: %w", err)
	}
	return canalEnvio{igContaID: c.IgContaID, token: string(token)}, nil
}

// ErrCanalDesconhecido é a conta que não pertence ao escritório informado.
var ErrCanalDesconhecido = errors.New("conta do instagram não é deste escritório")

// GravarToken cifra e guarda o access token da conta do escritório.
func (e *Envio) GravarToken(ctx context.Context, tenantID pgtype.UUID, igContaID, token string) error {
	cifrado, err := e.cifra.Cifrar([]byte(token), tenantID.Bytes[:])
	if err != nil {
		return fmt.Errorf("cifrar token do instagram: %w", err)
	}
	return pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
		ids, err := db.New(tx).GravarToken(ctx, db.GravarTokenParams{
			TokenCifrado: cifrado, TenantID: tenantID, IgContaID: igContaID,
		})
		if err != nil {
			return fmt.Errorf("gravar token do instagram: %w", err)
		}
		if len(ids) == 0 {
			return ErrCanalDesconhecido
		}
		return resolverQueda(ctx, tx, tenantID, ids)
	})
}
