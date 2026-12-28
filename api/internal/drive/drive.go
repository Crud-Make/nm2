// Package drive conecta o Google Drive do escritório e importa os arquivos para a base de conhecimento (spec 076).
package drive

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/drive/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Base é o pedaço da base de conhecimento que o Drive usa; o teste troca por um falso.
type Base interface {
	EnviarVersao(ctx context.Context, quem sessao.Identidade, anterior pgtype.UUID, nome, nomeArquivo string, dados []byte) (conhecimento.Fonte, error)
	Arquivar(ctx context.Context, tenant, id pgtype.UUID) error
}

// Modulo junta o app OAuth, a cifra do token e a base que recebe os arquivos.
type Modulo struct {
	pool   *pgxpool.Pool
	cifra  *cifra.Cifra
	google *gdrive.Cliente // nil: Drive sem credencial do Google
	chave  []byte          // assina o state do OAuth
	base   Base
}

// New monta o módulo; google nil deixa as rotas respondendo 503 e o job parado.
func New(pool *pgxpool.Pool, c *cifra.Cifra, google *gdrive.Cliente, chave []byte, base Base) *Modulo {
	return &Modulo{pool: pool, cifra: c, google: google, chave: chave, base: base}
}

var errDesligado = errors.New("drive sem credencial do google configurada")

// Estado é o GET /v1/conexoes/drive.
type Estado struct {
	Configurada bool    `json:"configurada"`
	Conectada   bool    `json:"conectada"`
	Endereco    *string `json:"endereco,omitempty"`
	Erro        *string `json:"erro,omitempty"`
}

// Ver diz se o servidor tem o app do Google e se o escritório conectou o Drive.
func (m *Modulo) Ver(ctx context.Context, tenantID pgtype.UUID) (Estado, error) {
	out := Estado{Configurada: m.google != nil}
	c, err := db.New(m.pool).LerConta(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("ler conta do drive: %w", err)
	}
	out.Conectada, out.Endereco = true, &c.Endereco
	if c.Erro.Valid {
		out.Erro = &c.Erro.String
	}
	return out, nil
}

// Desconectar apaga o token; o que já entrou na base fica.
func (m *Modulo) Desconectar(ctx context.Context, tenantID pgtype.UUID) error {
	if err := db.New(m.pool).ApagarConta(ctx, tenantID); err != nil {
		return fmt.Errorf("apagar conta do drive: %w", err)
	}
	slog.InfoContext(ctx, "drive desconectado", "tenant_id", tenantID.String())
	return nil
}
