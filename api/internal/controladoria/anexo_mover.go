package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrProcessoDeFora é o processo que não é deste escritório.
var ErrProcessoDeFora = errors.New("processo de outro escritório")

// MoverAnexo liga o documento a um processo do escritório (zero tira) e registra no histórico (spec 077, item 1).
func MoverAnexo(ctx context.Context, b Transacional, tenant, cliente, anexo, processo pgtype.UUID, a Autor) error {
	n, err := db.New(b).DefinirProcessoAnexo(ctx, db.DefinirProcessoAnexoParams{ProcessoID: processo, TenantID: tenant, ClienteID: cliente, ID: anexo})
	if err != nil {
		return fmt.Errorf("mover anexo: %w", err)
	}
	if n == 0 {
		if processo.Valid {
			return ErrProcessoDeFora
		}
		return ErrClienteNaoEncontrado
	}
	return registrarHistorico(ctx, b, tenant, cliente, a, "documento_movido", nil, map[string]string{"anexoId": anexo.String(), "processoId": processo.String()})
}

func moverAnexoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		var anexo pgtype.UUID
		if !ok {
			return
		}
		if anexo.Scan(r.PathValue("aid")) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		var corpo struct {
			ProcessoID *string `json:"processoId"`
		}
		if err := lerCorpo(r, &corpo); err != nil {
			recusarCorpo(w, err, "corpo invalido")
			return
		}
		var processo pgtype.UUID
		if corpo.ProcessoID != nil && processo.Scan(*corpo.ProcessoID) != nil {
			sessao.Problema(w, http.StatusBadRequest, "processoId invalido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		err := MoverAnexo(r.Context(), b, quem.TenantID, cliente, anexo, processo, Autor{UsuarioID: quem.UsuarioID})
		switch {
		case errors.Is(err, ErrProcessoDeFora):
			sessao.Problema(w, http.StatusUnprocessableEntity, "O processo não é deste escritório")
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case err != nil:
			falhar(w, r, "mover anexo", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
