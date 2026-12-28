package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/whatsapp/internal/db"
)

// Envio fala com a Cloud API em nome do escritório; o token fica cifrado no canal.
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
	id            pgtype.UUID
	phoneNumberID string
	token         string
}

// canal lê o número padrão do escritório e o token dele; sem token, meta.ErrSemCredencial.
func (e *Envio) canal(ctx context.Context, tenantID pgtype.UUID) (canalEnvio, error) {
	return e.canalDoNumero(ctx, tenantID, pgtype.UUID{})
}

// canalDoNumero lê o número da conversa, só dentro do tenant; numero zero é o padrão (spec 012, item 13).
func (e *Envio) canalDoNumero(ctx context.Context, tenantID, numero pgtype.UUID) (canalEnvio, error) {
	c, err := db.New(e.pool).CanalDeEnvio(ctx, db.CanalDeEnvioParams{TenantID: tenantID, CanalID: numero})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && len(c.TokenCifrado) == 0 {
		return canalEnvio{}, meta.ErrSemCredencial
	}
	if err != nil {
		return canalEnvio{}, fmt.Errorf("canal de envio do whatsapp: %w", err)
	}
	// O tenant é o dado associado: token copiado para a linha de outro escritório não decifra.
	token, err := e.cifra.Decifrar(c.TokenCifrado, tenantID.Bytes[:])
	if err != nil {
		return canalEnvio{}, fmt.Errorf("token do whatsapp: %w", err)
	}
	return canalEnvio{id: c.ID, phoneNumberID: c.PhoneNumberID, token: string(token)}, nil
}

// Token é o access token do escritório, para baixar a mídia recebida (GET /{media-id}).
func (e *Envio) Token(ctx context.Context, tenantID pgtype.UUID) (string, error) {
	c, err := e.canal(ctx, tenantID)
	return c.token, err
}

// ErrCanalDesconhecido é o número que não pertence ao escritório informado.
var ErrCanalDesconhecido = errors.New("número do whatsapp não é deste escritório")

// GravarToken cifra e guarda o access token do número do escritório.
func (e *Envio) GravarToken(ctx context.Context, tenantID pgtype.UUID, phoneNumberID, token string) error {
	cifrado, err := e.cifra.Cifrar([]byte(token), tenantID.Bytes[:])
	if err != nil {
		return fmt.Errorf("cifrar token do whatsapp: %w", err)
	}
	return pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
		ids, err := db.New(tx).GravarToken(ctx, db.GravarTokenParams{
			TokenCifrado: cifrado, TenantID: tenantID, PhoneNumberID: phoneNumberID,
		})
		if err != nil {
			return fmt.Errorf("gravar token do whatsapp: %w", err)
		}
		if len(ids) == 0 {
			return ErrCanalDesconhecido
		}
		return resolverQueda(ctx, tx, tenantID, ids)
	})
}
