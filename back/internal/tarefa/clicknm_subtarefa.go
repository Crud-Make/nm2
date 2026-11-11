package tarefa

import (
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

type corpoSubtarefa struct {
	Descricao      string            `json:"descricao"`
	ResponsavelIDs *[]string         `json:"responsavelIds"`
	Prazo          *string           `json:"prazo"`
	Prioridade     *string           `json:"prioridade"`
	DescricaoRica  *DescricaoRica    `json:"descricaoRica"`
	Campos         *[]corpoValorNovo `json:"campos"`
}

// nova monta a subtarefa com o mesmo conferidor do POST /v1/tarefas; o pai é o {id} do caminho.
func (c corpoSubtarefa) nova(pai string) (Nova, int, string) {
	cc := corpoCriar{Descricao: c.Descricao, Prioridade: c.Prioridade, Prazo: c.Prazo,
		corpoCriarClickNM: corpoCriarClickNM{ResponsavelIDs: c.ResponsavelIDs, DescricaoRica: c.DescricaoRica, TarefaPaiID: &pai,
			Campos: c.Campos}}
	return cc.nova()
}

// criarSubtarefaHTTP cria na lista da pai, no primeiro não iniciado; acima de 7 níveis é 422 (spec 055, item 11).
func criarSubtarefaHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		pai, ok := tarefaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c corpoSubtarefa
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		n, st, titulo := c.nova(pai.String())
		if titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		n.Chave = idOuVazio(chave)
		quem, _ := sessao.Ler(r.Context())
		t, err := Criar(r.Context(), b, d, quem, n)
		if err != nil {
			falhar(w, r, "criar subtarefa", err)
			return
		}
		responder(w, http.StatusCreated, t)
	}
}
