package conhecimento

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// Arquivar tira a fonte da busca na hora; repetir dá o mesmo resultado (cenário 11).
func (s *Servico) Arquivar(ctx context.Context, tenant, id pgtype.UUID) error {
	n, err := db.New(s.pool).ArquivarFonte(ctx, db.ArquivarFonteParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("arquivar fonte: %w", err)
	}
	if n == 0 {
		_, err = lerFonte(ctx, s.pool, tenant, id) // já arquivada passa; inexistente ou de outro tenant é 404
		return err
	}
	return nil
}

// arquivarPelaTela recusa a fonte do ClickUp e a ligada à pasta de um cliente. A do Drive sai: a importação só a traz de
// volta se o arquivo mudar lá (spec 076).
func (s *Servico) arquivarPelaTela(ctx context.Context, tenant, id pgtype.UUID) error {
	atual, err := lerFonte(ctx, s.pool, tenant, id)
	if err != nil {
		return err
	}
	if atual.ClienteID.Valid || strings.HasPrefix(atual.Nome, "ClickUp · ") {
		return errImportada
	}
	if err := s.Arquivar(ctx, tenant, id); err != nil || atual.Nome != FonteCorrecoes {
		return err
	}
	return acertarComATela(ctx, s, tenant)
}

// acertarComATela leva à tabela das correções e à memória do Caco o que a direção mudou na FAQ pela tela, sem esperar a próxima
// correção (spec 116, item 28).
func acertarComATela(ctx context.Context, s *Servico, tenant pgtype.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := correcoesTravadas(ctx, tx, tenant); err != nil {
			return err
		}
		return esquecerAsQueSairam(ctx, tx, s, tenant)
	})
}

func esquecerAsQueSairam(ctx context.Context, tx pgx.Tx, s *Servico, tenant pgtype.UUID) error {
	if s.esquecer == nil {
		return nil
	}
	mensagens, err := db.New(tx).MensagensSemEnsinamento(ctx, tenant)
	if err != nil {
		return fmt.Errorf("correções que já não valem: %w", err)
	}
	return s.esquecer(ctx, tx, tenant, mensagens)
}
