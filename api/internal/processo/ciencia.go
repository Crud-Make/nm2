package processo

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// corpoMaxLote cabe 200 uuids com folga (contrato: corpo-max 16384).
const corpoMaxLote = 16384

// Ciencia é quem tomou ciência da movimentação e quando; nula = pendente.
type Ciencia struct {
	Em  time.Time
	Por Cliente
}

type cienciaJSON struct {
	Em  time.Time   `json:"em"`
	Por clienteJSON `json:"por"`
}

func cienciaDe(em pgtype.Timestamptz, por pgtype.UUID, nome string) *Ciencia {
	if !em.Valid {
		return nil
	}
	return &Ciencia{Em: em.Time, Por: Cliente{ID: por, Nome: nome}}
}

func pessoaDe(id pgtype.UUID, nome string) *Cliente {
	if !id.Valid {
		return nil
	}
	return &Cliente{ID: id, Nome: nome}
}

// DarCiencia marca as pendentes do tenant; as já dadas e as de outro tenant ficam como estão.
func DarCiencia(ctx context.Context, b Banco, tenantID, por pgtype.UUID, ids []pgtype.UUID) (int64, error) {
	n, err := db.New(b).DarCiencia(ctx, db.DarCienciaParams{TenantID: tenantID, Por: por, Ids: ids})
	if err != nil {
		return 0, fmt.Errorf("dar ciência: %w", err)
	}
	return n, nil
}

// DesfazerCiencia volta a movimentação para pendente.
func DesfazerCiencia(ctx context.Context, b Banco, tenantID, id pgtype.UUID) error {
	if err := db.New(b).DesfazerCiencia(ctx, db.DesfazerCienciaParams{TenantID: tenantID, ID: id}); err != nil {
		return fmt.Errorf("desfazer ciência: %w", err)
	}
	return nil
}

func darCienciaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := movimentacaoDaRota(w, r, b)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := DarCiencia(r.Context(), b, quem.TenantID, quem.UsuarioID, []pgtype.UUID{id}); err != nil {
			falhar(w, r, "dar ciência", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func desfazerCienciaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := movimentacaoDaRota(w, r, b)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if err := DesfazerCiencia(r.Context(), b, tenant, id); err != nil {
			falhar(w, r, "desfazer ciência", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func cienciaEmLoteHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Ids []pgtype.UUID `json:"ids"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, "Lista inválida")
			return
		}
		if len(c.Ids) < 1 || len(c.Ids) > 200 {
			sessao.Problema(w, http.StatusBadRequest, "Lista inválida: de 1 a 200 ids")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		n, err := DarCiencia(r.Context(), b, quem.TenantID, quem.UsuarioID, c.Ids)
		if err != nil {
			falhar(w, r, "ciência em lote", err)
			return
		}
		responder(w, map[string]int64{"atualizadas": n})
	}
}
