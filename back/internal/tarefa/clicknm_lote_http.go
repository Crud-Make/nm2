package tarefa

import (
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

var acoesDoLote = map[string]bool{"status": true, "responsaveis": true, "prazo": true, "prioridade": true, "tags": true,
	"lista": true, "duplicar": true, "arquivar": true, "apagar": true}

type corpoLote struct {
	IDs            []string `json:"ids"`
	Acao           string   `json:"acao"`
	StatusID       *string  `json:"statusId"`
	ResponsavelIDs []string `json:"responsavelIds"`
	Prazo          opcional `json:"prazo"`
	Prioridade     *string  `json:"prioridade"`
	TagIDs         []string `json:"tagIds"`
	ListaID        *string  `json:"listaId"`
}

// pedido confere o formato (400) e o valor que a ação exige (422).
func (c corpoLote) pedido() (PedidoLote, int) {
	p := PedidoLote{Acao: c.Acao}
	var ok [4]bool
	p.IDs, ok[0] = uuidsUnicos(c.IDs, loteMax)
	p.ResponsavelIDs, ok[1] = uuidsUnicos(c.ResponsavelIDs, 20)
	p.TagIDs, ok[2] = uuidsUnicos(c.TagIDs, 50)
	ok[3] = uuidOpcional(c.StatusID, &p.StatusID) && uuidOpcional(c.ListaID, &p.ListaID) &&
		(c.Prazo.valor == nil || prazoDe(*c.Prazo.valor, &p.Prazo))
	if !ok[0] || !ok[1] || !ok[2] || !ok[3] || len(p.IDs) == 0 || !acoesDoLote[c.Acao] {
		return p, http.StatusBadRequest
	}
	if c.Prioridade != nil {
		p.Prioridade = *c.Prioridade
	}
	faltaValor := map[string]bool{
		"status": !p.StatusID.Valid, "lista": !p.ListaID.Valid || !p.StatusID.Valid, "prazo": !c.Prazo.presente,
		"prioridade": !prioridades[p.Prioridade], "responsaveis": c.ResponsavelIDs == nil, "tags": len(p.TagIDs) == 0,
	}
	if faltaValor[c.Acao] {
		return p, http.StatusUnprocessableEntity
	}
	return p, 0
}

func loteHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		var c corpoLote
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		p, status := c.pedido()
		if status != 0 {
			sessao.Problema(w, status, "Ação do lote sem o valor que ela pede")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		itens, err := Lote(r.Context(), b, d, quem, p)
		if err != nil {
			falharConversa(w, r, "lote de tarefas", err)
			return
		}
		responder(w, http.StatusOK, map[string][]ItemLote{"itens": itens})
	}
}
