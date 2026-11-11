package agente

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxModoAssistido é o corpo-max do contrato no PUT do modo assistido.
const corpoMaxModoAssistido = 256

// DefinirModoAssistido liga ou desliga o modo assistido do agente da chave, para todo o atendimento dele (spec 053,
// cenário 8); vale no próximo turno. Desligar não mexe nos rascunhos pendentes: a equipe ainda decide cada um.
func (m *Modulo) DefinirModoAssistido(ctx context.Context, tenant pgtype.UUID, chave string, ligado bool) (Agente, error) {
	var id pgtype.UUID
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := GarantirPapeis(ctx, tx, tenant, m.nicho); err != nil {
			return err
		}
		c, err := chaveParaEscrever(ctx, tx, tenant, chave)
		if err != nil {
			return err
		}
		id = c.ID
		_, err = db.New(tx).DefinirModoAssistido(ctx, db.DefinirModoAssistidoParams{ModoAssistido: ligado, TenantID: tenant, ID: c.ID})
		if err != nil {
			return fmt.Errorf("definir modo assistido: %w", err)
		}
		return nil
	})
	if err != nil {
		return Agente{}, err
	}
	slog.InfoContext(ctx, "agente: modo assistido", "agente_id", id.String(), "ligado", ligado)
	return m.Ler(ctx, tenant, id)
}

func (m *Modulo) modoAssistidoHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		ModoAssistido *bool `json:"modoAssistido"`
	}
	if !m.agenteDoCaminho(w, r) || !lerCorpo(w, r, corpoMaxModoAssistido, &corpo) {
		return
	}
	if corpo.ModoAssistido == nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	a, err := m.DefinirModoAssistido(r.Context(), tenant, r.PathValue("papel"), *corpo.ModoAssistido)
	if err != nil {
		falhar(w, r, "modo assistido", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(a))
}
