package conversa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Contagem é o número de cada aba com os mesmos filtros da lista.
type Contagem struct {
	Precisa int64 `json:"precisa"`
	Todas   int64 `json:"todas"`
}

// ContarConversas usa canal, não lidas, busca, tipo e parada do filtro; aba, cursor e limite não contam.
func ContarConversas(ctx context.Context, b Banco, tenantID pgtype.UUID, f Filtro) (Contagem, error) {
	if !filtroValido(f) {
		return Contagem{}, ErrFiltroInvalido
	}
	texto, digitos, err := termosDaBusca(f.Busca)
	if err != nil {
		return Contagem{}, err
	}
	r, err := db.New(b).ContarConversas(ctx, db.ContarConversasParams{
		TenantID: tenantID, Canal: textoOuNulo(f.Canal), SoNaoLidas: f.SoNaoLidas, Busca: texto, Digitos: digitos,
		Tipo: textoOuNulo(f.Tipo), SoParadas: f.Parada, Janela: janelaSQL(),
	})
	if err != nil {
		return Contagem{}, fmt.Errorf("contar conversas: %w", err)
	}
	return Contagem{Precisa: r.Precisa, Todas: r.Todas}, nil
}

// contar é o GET /v1/conversas/contagem.
func (m *Modulo) contar(w http.ResponseWriter, r *http.Request) {
	f, err := filtroDaURL(r.URL.Query())
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	c, err := ContarConversas(r.Context(), m.pool, tenant, f)
	if errors.Is(err, ErrFiltroInvalido) {
		sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
		return
	}
	if err != nil {
		falhar(w, r, "contar conversas", err)
		return
	}
	responder(w, http.StatusOK, c)
}
