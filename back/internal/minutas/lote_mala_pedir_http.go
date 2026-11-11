package minutas

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// pedirLoteMalaDiretaHTTP é o POST /v1/lotes com tipo mala_direta (o pedirLoteHTTP desvia para cá depois de ler o corpo).
func (m *Modulo) pedirLoteMalaDiretaHTTP(w http.ResponseWriter, r *http.Request, c corpoLote) {
	id := identidade(r)
	p := PedidoMalaDireta{TenantID: id.TenantID, CriadoPor: id.UsuarioID, Titulo: c.Titulo,
		ContatoIDs: c.ContatoIDs != nil, ComColunas: c.Colunas != nil}
	if p.Chave.Scan(c.ChaveIdempotencia) != nil || (c.ModeloID != "" && p.ModeloID.Scan(c.ModeloID) != nil) ||
		(c.PlanilhaID != "" && p.PlanilhaID.Scan(c.PlanilhaID) != nil) {
		sessao.Problema(w, http.StatusBadRequest, "pedido invalido")
		return
	}
	lote, err := m.PedirLoteMalaDireta(r.Context(), p)
	var fora CamposFaltando
	var naoPronto DocumentoNaoPronto
	switch {
	case errors.As(err, &fora):
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "campos do modelo fora da planilha",
			"o modelo usa campos que não são colunas da planilha: "+strings.Join(fora, ", "))
	case errors.Is(err, ErrPedidoInvalido):
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "pedido de mala direta invalido",
			"a mala direta precisa de título, modelo e planilha, sem contatos nem colunas")
	case errors.Is(err, ErrMoldeSemDocx):
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "modelo sem docx", "a mala direta precisa do modelo em .docx")
	case errors.Is(err, errModeloSemCampo):
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "modelo sem campos", "o modelo não tem nenhum campo {{coluna}} para trocar")
	case errors.Is(err, errDocxNaoAbre):
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "modelo nao abre", "o modelo .docx não abre (arquivo ou XML corrompido)")
	case errors.As(err, &naoPronto):
		problemaComDetalhe(w, http.StatusConflict, "modelo nao pronto", "documento "+naoPronto.ID.String()+" em "+naoPronto.Estado)
	case errors.Is(err, ErrNaoEncontrada), errors.Is(err, ErrModeloSumiu):
		sessao.Problema(w, http.StatusNotFound, "modelo ou planilha nao encontrado")
	case err != nil:
		responderErro(w, r, "pedir mala direta", err)
	default:
		responder(w, http.StatusAccepted, lote)
	}
}
