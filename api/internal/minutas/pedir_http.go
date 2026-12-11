package minutas

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type corpoPedido struct {
	ContatoID         string            `json:"contatoId"`
	ModeloID          string            `json:"modeloId"`
	Titulo            string            `json:"titulo"`
	Instrucao         string            `json:"instrucao"`
	DocumentoIDs      []string          `json:"documentoIds"`
	ChaveIdempotencia string            `json:"chaveIdempotencia"`
	Sigilosa          bool              `json:"sigilosa"`
	Esforco           string            `json:"esforco"`
	Tamanho           string            `json:"tamanho"`
	Planejamento      string            `json:"planejamento"`
	Modo              string            `json:"modo"`
	OrigemID          string            `json:"origemId"`
	PerfilID          string            `json:"perfilId"`
	Aderencia         string            `json:"aderencia"`
	Artigos           []ArtigoEscolhido `json:"artigos"`
	PesquisaWeb       bool              `json:"pesquisaWeb"`
	Julgados          []Julgado         `json:"julgados"`
	BibliotecaItemIDs []string          `json:"bibliotecaItemIds"`
	PesquisaID        string            `json:"pesquisaId"`
}

func (m *Modulo) pedirHTTP(w http.ResponseWriter, r *http.Request) {
	var c corpoPedido
	if !lerJSON(w, r, &c) {
		return
	}
	id := identidade(r)
	p, ok := c.pedido(id.TenantID, id.UsuarioID)
	p.Admin = id.Papel == sessao.Admin
	if !ok {
		sessao.Problema(w, http.StatusBadRequest, "pedido invalido")
		return
	}
	minuta, err := m.Pedir(r.Context(), p)
	var naoPronto DocumentoNaoPronto
	var fora ArtigoForaDoAcervo
	switch {
	case errors.As(err, &fora):
		sessao.Problema(w, http.StatusUnprocessableEntity, fora.Error())
	case errors.Is(err, ErrPesquisaWebNaoSeAplica):
		sessao.Problema(w, http.StatusUnprocessableEntity, "pesquisa web não se aplica ao chat nem ao Molde")
	case errors.Is(err, ErrArtigosNoMolde):
		sessao.Problema(w, http.StatusUnprocessableEntity, "artigos e julgados não se aplicam ao Molde")
	case errors.As(err, &naoPronto):
		problemaComDetalhe(w, http.StatusConflict, "documento nao pronto", "documento "+naoPronto.ID.String()+" em "+naoPronto.Estado)
	case errors.Is(err, ErrDocumentoSumiu):
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "documento nao existe", "documento não existe mais")
	case errors.Is(err, ErrMoldeSemDocx):
		sessao.Problema(w, http.StatusUnprocessableEntity, "o Molde precisa do modelo em .docx")
	case errors.Is(err, ErrPedidoInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "titulo, instrucao, documentos, modo, aderencia ou perfil fora do limite")
	case errors.Is(err, ErrPerfilNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "perfil nao encontrado")
	case errors.Is(err, ErrOrigemInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "origem precisa ser chat ou analise do mesmo cliente")
	case err != nil:
		responderErro(w, r, "pedir minuta", err)
	default:
		responder(w, http.StatusAccepted, minuta)
	}
}

// pedido converte os ids do corpo; id malformado é 400.
func (c corpoPedido) pedido(tenant, usuario pgtype.UUID) (Pedido, bool) {
	p := Pedido{TenantID: tenant, CriadaPor: usuario, Titulo: c.Titulo, Instrucao: c.Instrucao, DocumentoIDs: []pgtype.UUID{},
		Sigilosa: c.Sigilosa, Esforco: c.Esforco, Tamanho: c.Tamanho, Planejamento: c.Planejamento, Modo: c.Modo, Aderencia: c.Aderencia,
		Artigos: c.Artigos, PesquisaWeb: c.PesquisaWeb, Julgados: c.Julgados}
	if p.ContatoID.Scan(c.ContatoID) != nil || p.Chave.Scan(c.ChaveIdempotencia) != nil {
		return Pedido{}, false
	}
	if (c.ModeloID != "" && p.ModeloID.Scan(c.ModeloID) != nil) || (c.OrigemID != "" && p.OrigemID.Scan(c.OrigemID) != nil) ||
		(c.PerfilID != "" && p.PerfilID.Scan(c.PerfilID) != nil) || (c.PesquisaID != "" && p.PesquisaID.Scan(c.PesquisaID) != nil) {
		return Pedido{}, false
	}
	for _, s := range c.DocumentoIDs {
		var d pgtype.UUID
		if d.Scan(s) != nil {
			return Pedido{}, false
		}
		p.DocumentoIDs = append(p.DocumentoIDs, d)
	}
	var ok bool
	p.BibliotecaItemIDs, ok = lerIDs(c.BibliotecaItemIDs)
	return p, ok
}
