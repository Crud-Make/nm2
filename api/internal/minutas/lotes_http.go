package minutas

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type corpoLote struct {
	ContatoIDs        []string `json:"contatoIds"`
	ModeloID          string   `json:"modeloId"`
	Titulo            string   `json:"titulo"`
	Instrucao         string   `json:"instrucao"`
	ChaveIdempotencia string   `json:"chaveIdempotencia"`
	Planejamento      string   `json:"planejamento"`
	Tipo              string   `json:"tipo"`
	Colunas           []string `json:"colunas"`
	PlanilhaID        string   `json:"planilhaId"`
}

// pedido converte os ids do corpo; id malformado é 400.
func (c corpoLote) pedido(tenant, usuario pgtype.UUID) (PedidoLote, bool) {
	p := PedidoLote{TenantID: tenant, CriadoPor: usuario, Titulo: c.Titulo, Instrucao: c.Instrucao, Planejamento: c.Planejamento,
		Tipo: c.Tipo, Colunas: c.Colunas}
	if p.Chave.Scan(c.ChaveIdempotencia) != nil || (c.ModeloID != "" && p.ModeloID.Scan(c.ModeloID) != nil) ||
		(c.PlanilhaID != "" && p.PlanilhaID.Scan(c.PlanilhaID) != nil) {
		return PedidoLote{}, false
	}
	for _, s := range c.ContatoIDs {
		var id pgtype.UUID
		if id.Scan(s) != nil {
			return PedidoLote{}, false
		}
		p.ContatoIDs = append(p.ContatoIDs, id)
	}
	return p, true
}

func (m *Modulo) pedirLoteHTTP(w http.ResponseWriter, r *http.Request) {
	var c corpoLote
	if !lerJSON(w, r, &c) {
		return
	}
	if c.Tipo == TipoLoteMalaDireta {
		m.pedirLoteMalaDiretaHTTP(w, r, c)
		return
	}
	id := identidade(r)
	p, ok := c.pedido(id.TenantID, id.UsuarioID)
	if !ok {
		sessao.Problema(w, http.StatusBadRequest, "pedido invalido")
		return
	}
	lote, err := m.PedirLote(r.Context(), p)
	var naoPronto DocumentoNaoPronto
	switch {
	case errors.As(err, &naoPronto):
		problemaComDetalhe(w, http.StatusConflict, "modelo nao pronto", "documento "+naoPronto.ID.String()+" em "+naoPronto.Estado)
	case errors.Is(err, ErrPedidoInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "contatos, colunas, titulo ou instrucao fora do limite")
	case errors.Is(err, ErrDocumentoSumiu):
		sessao.Problema(w, http.StatusUnprocessableEntity, "documento nao existe mais")
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "contato ou modelo nao encontrado")
	case err != nil:
		responderErro(w, r, "pedir lote", err)
	default:
		responder(w, http.StatusAccepted, lote)
	}
}

func (m *Modulo) verLoteHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	lote, err := m.VerLote(r.Context(), identidade(r).TenantID, id)
	m.responderLote(w, r, http.StatusOK, lote, err)
}

func (m *Modulo) aprovarMoldeHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	lote, err := m.AprovarMolde(r.Context(), identidade(r).TenantID, id)
	m.responderLote(w, r, http.StatusAccepted, lote, err)
}

func (m *Modulo) responderLote(w http.ResponseWriter, r *http.Request, status int, lote Lote, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "lote nao encontrado")
	case errors.Is(err, ErrEstado):
		problemaComDetalhe(w, http.StatusConflict, "molde nao pronto", "aprove o molde depois que ele estiver pronto")
	case err != nil:
		responderErro(w, r, "lote", err)
	default:
		responder(w, status, lote)
	}
}
