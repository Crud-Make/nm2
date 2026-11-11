package conversa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// AvisoConversaPassada é o evento da conversa que o agente passou ao humano (x-agente de passarConversa).
const AvisoConversaPassada = "conversa.passada.v1"

// motivoMaximo é o maxLength do motivo no contrato, em caracteres.
const motivoMaximo = 300

// ErrMotivoInvalido vira 400: motivo vazio ou acima de 300 caracteres.
var ErrMotivoInvalido = errors.New("motivo inválido")

// Passar tira a conversa da IA com o motivo, abre o aviso, avisa as telas e roda junto (se houver) na mesma transação.
// Só de ia: senão ErrNaoEstaComIA; de outro tenant, ErrNaoEncontrada.
func Passar(ctx context.Context, b Transacional, tenant, conversa pgtype.UUID, motivo string, junto AoPassar) (Resumo, error) {
	motivo = strings.TrimSpace(motivo)
	if n := utf8.RuneCountInString(motivo); n == 0 || n > motivoMaximo {
		return Resumo{}, ErrMotivoInvalido
	}
	var c Resumo
	err := pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		passadas, err := q.PassarAoHumano(ctx, db.PassarAoHumanoParams{TenantID: tenant, ID: conversa, Motivo: pgtype.Text{String: motivo, Valid: true}})
		if err != nil {
			return fmt.Errorf("passar ao humano: %w", err)
		}
		if c, err = VerConversa(ctx, tx, tenant, conversa); err != nil {
			return err
		}
		if len(passadas) == 0 {
			return ErrNaoEstaComIA
		}
		if err := abrirAguardando(ctx, tx, tenant, motivo, []pgtype.UUID{conversa}); err != nil {
			return err
		}
		if junto != nil {
			if err := junto(ctx, tx, tenant, conversa); err != nil {
				return err
			}
		}
		return avisarConversa(ctx, q, tenant, conversa, AvisoConversaPassada)
	})
	if err != nil {
		return Resumo{}, err
	}
	// Sem o motivo no log: o agente pode ter escrito nele o que o cliente disse.
	slog.InfoContext(ctx, AvisoConversaPassada, "tenant_id", tenant.String(), "conversa_id", conversa.String())
	return c, nil
}
