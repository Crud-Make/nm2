package funil

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrEtapaComContatos vira 409: apagar etapa com contatos sem dizer para onde movê-los.
var ErrEtapaComContatos = errors.New("etapa com contatos")

// OrdenarEtapas grava a ordem pela posição; a lista tem de trazer todas as etapas, sem repetir (senão 422).
func OrdenarEtapas(ctx context.Context, b Transacional, tenant pgtype.UUID, ids []pgtype.UUID) error {
	vistos := map[pgtype.UUID]bool{}
	for _, id := range ids {
		if vistos[id] {
			return ErrAjusteInvalido
		}
		vistos[id] = true
	}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		total, err := q.ContarEtapas(ctx, tenant)
		if err != nil {
			return fmt.Errorf("contar etapas: %w", err)
		}
		n, err := q.OrdenarEtapas(ctx, db.OrdenarEtapasParams{TenantID: tenant, Ids: ids})
		if err != nil {
			return fmt.Errorf("ordenar etapas: %w", err)
		}
		if n != total || int64(len(ids)) != total {
			return ErrAjusteInvalido // faltou ou sobrou id (o rollback desfaz)
		}
		return nil
	})
}

// ApagarEtapa apaga a etapa não fixa; com contatos, move-os antes para moverPara.
func ApagarEtapa(ctx context.Context, b Transacional, tenant, id, moverPara pgtype.UUID) error {
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		e, err := q.EtapaParaApagar(ctx, db.EtapaParaApagarParams{TenantID: tenant, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrEtapaNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("ler etapa: %w", err)
		}
		if e.Fixa {
			return ErrAjusteInvalido
		}
		if e.Contatos > 0 {
			if !moverPara.Valid {
				return ErrEtapaComContatos
			}
			if moverPara == id {
				return ErrAjusteInvalido
			}
			if _, err := q.EtapaAtiva(ctx, db.EtapaAtivaParams{TenantID: tenant, ID: moverPara}); err != nil {
				return errors.Join(ErrAjusteInvalido, err) // destino de outro escritório ou inexistente
			}
			if err := q.MoverContatosDeEtapa(ctx, db.MoverContatosDeEtapaParams{Para: moverPara, TenantID: tenant, De: id}); err != nil {
				return fmt.Errorf("mover contatos: %w", err)
			}
		}
		if err := q.ApagarEtapa(ctx, db.ApagarEtapaParams{TenantID: tenant, ID: id}); err != nil {
			return fmt.Errorf("apagar etapa: %w", err)
		}
		return nil
	})
}

func ordenarEtapasHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Ids []pgtype.UUID `json:"ids"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		responderEtapa(w, r, http.StatusNoContent, nil, OrdenarEtapas(r.Context(), b, tenant, c.Ids))
	}
}

func apagarEtapaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id, para pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, "Etapa não encontrada")
			return
		}
		if v := r.URL.Query().Get("moverPara"); v != "" && para.Scan(v) != nil {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Etapa de destino inválida")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		responderEtapa(w, r, http.StatusNoContent, nil, ApagarEtapa(r.Context(), b, tenant, id, para))
	}
}
