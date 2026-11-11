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

// Eventos do agente da conversa (spec 029): vão ao log sem texto do cliente nem motivo.
const (
	AvisoAgenteEscolhido = "conversa.agente_escolhido.v1"
	AvisoAgenteTrocado   = "conversa.agente_trocado.v1"
)

// motivoTrocaMaximo é o maxLength do motivo no contrato do POST /trocar-agente.
const motivoTrocaMaximo = 500

// TrocarAgente solta o agente criado da conversa: o roteador escolhe outro na próxima mensagem (cenário 12).
// Sem agente, nada muda e não é erro; de outro tenant, ErrNaoEncontrada; motivo vazio ou longo, ErrMotivoInvalido.
func TrocarAgente(ctx context.Context, b Transacional, tenant, conversa pgtype.UUID, motivo string) error {
	if n := utf8.RuneCountInString(strings.TrimSpace(motivo)); n == 0 || n > motivoTrocaMaximo {
		return ErrMotivoInvalido
	}
	err := pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		mudou, err := soltarAgente(ctx, tx, tenant, conversa)
		if err != nil {
			return err
		}
		if err := avisarConversa(ctx, db.New(tx), tenant, conversa, AvisoAgenteTrocado); err != nil || !mudou {
			return err // sem agente para soltar, o barramento não recebe fato
		}
		return publicarNaConversa(ctx, tx, tenant, conversa, eventoAgenteTrocado)
	})
	if err != nil {
		return err
	}
	// Sem o motivo no log: o agente pode ter escrito nele o que o cliente disse.
	slog.InfoContext(ctx, AvisoAgenteTrocado, "tenant_id", tenant.String(), "conversa_id", conversa.String())
	return nil
}

// SoltarAgente zera o agente criado da conversa (arquivado, desligado ou trocado); de outro tenant, ErrNaoEncontrada.
func SoltarAgente(ctx context.Context, b Banco, tenant, conversa pgtype.UUID) error {
	_, err := soltarAgente(ctx, b, tenant, conversa)
	return err
}

// soltarAgente diz se havia agente: a query só regrava quando o agente muda.
func soltarAgente(ctx context.Context, b Banco, tenant, conversa pgtype.UUID) (bool, error) {
	r, err := db.New(b).SoltarAgente(ctx, db.SoltarAgenteParams{TenantID: tenant, ID: conversa})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNaoEncontrada
	}
	if err != nil {
		return false, fmt.Errorf("soltar agente da conversa: %w", err)
	}
	return r.Mudou, nil
}

// GrudarAgente põe o agente escolhido pelo roteador na conversa ainda sem agente e avisa as telas (cenário 12).
// Falso: a conversa já tinha agente ou não é do tenant.
func GrudarAgente(ctx context.Context, b Transacional, tenant, conversa, agente pgtype.UUID) (bool, error) {
	var grudou bool
	err := pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.GrudarAgente(ctx, db.GrudarAgenteParams{TenantID: tenant, ID: conversa, AgenteID: agente})
		if err != nil {
			return fmt.Errorf("grudar agente na conversa: %w", err)
		}
		if grudou = n == 1; !grudou {
			return nil
		}
		return avisarConversa(ctx, q, tenant, conversa, AvisoAgenteEscolhido)
	})
	return grudou, err
}
