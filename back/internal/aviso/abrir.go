package aviso

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso/internal/db"
)

// ErrTipoInvalido indica tipo ou gravidade fora da lista fechada.
var ErrTipoInvalido = errors.New("aviso: tipo ou gravidade invalido")

// Novo descreve o aviso; Titulo e Corpo não levam dado pessoal do cliente. Exceção: o nome, quando a spec pede (o
// "Ligar o processo a quem?" da spec 026, cenário 29a, lista os candidatos); CPF, telefone e e-mail nunca. O log
// aviso.aberto.v1 não grava título nem corpo.
type Novo struct {
	TenantID  pgtype.UUID
	Tipo      Tipo
	Gravidade Gravidade
	Titulo    string
	Corpo     string
	RefTipo   string
	RefID     pgtype.UUID // inválido (Valid false) quando o aviso é do tenant inteiro
}

// Abrir é idempotente: com um aviso igual aberto, o índice único do banco descarta o novo.
func Abrir(ctx context.Context, d DBTX, n Novo) error {
	if !n.Tipo.valido() || !slices.Contains(gravidades, n.Gravidade) {
		return ErrTipoInvalido
	}
	criados, err := db.New(d).AbrirAviso(ctx, db.AbrirAvisoParams{
		TenantID:  n.TenantID,
		Tipo:      string(n.Tipo),
		Gravidade: string(n.Gravidade),
		Titulo:    n.Titulo,
		Corpo:     n.Corpo,
		RefTipo:   pgtype.Text{String: n.RefTipo, Valid: n.RefTipo != ""},
		RefID:     n.RefID,
	})
	if err != nil {
		return fmt.Errorf("abrir aviso: %w", err)
	}
	if criados > 0 {
		slog.InfoContext(ctx, "aviso.aberto.v1", "tipo", n.Tipo, "gravidade", n.Gravidade)
	}
	return nil
}
