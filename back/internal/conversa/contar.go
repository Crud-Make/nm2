package conversa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Contagem é o número de cada aba com os mesmos filtros auxiliares da lista, menos a busca (spec 012, item 7).
type Contagem struct {
	Fila       int64 `json:"fila"`
	Minhas     int64 `json:"minhas"`
	Automatico int64 `json:"automatico"`
	Todas      int64 `json:"todas"`
}

// ContarConversas usa canal, não lidas, tipo, parada, consulta aberta, número, etiquetas e quem está logado; aba, busca, cursor e limite
// não contam.
func ContarConversas(ctx context.Context, b Banco, tenantID pgtype.UUID, f Filtro) (Contagem, error) {
	f.Aba = "" // a contagem é de todas as abas de uma vez
	if err := f.validar(); err != nil {
		return Contagem{}, err
	}
	r, err := db.New(b).ContarConversas(ctx, db.ContarConversasParams{
		TenantID: tenantID, Canal: textoOuNulo(f.Canal), SoNaoLidas: f.SoNaoLidas, Tipo: textoOuNulo(f.Tipo),
		SoParadas: f.Parada, ComConsulta: f.ComConsulta, Agente: f.Agente, Janela: janelaSQL(), Numero: f.Numero,
		Etiquetas: etiquetasOuNulo(f.Etiquetas), ModoOu: f.ModoOu, UsuarioID: f.UsuarioID,
	})
	if err != nil {
		return Contagem{}, fmt.Errorf("contar conversas: %w", err)
	}
	return Contagem{Fila: r.Fila, Minhas: r.Minhas, Automatico: r.Automatico, Todas: r.Todas}, nil
}

// contar é o GET /v1/conversas/contagem.
func (m *Modulo) contar(w http.ResponseWriter, r *http.Request) {
	f, err := filtroDaURL(r)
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
