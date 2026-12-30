package orquestrador

import (
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 116, item 15: quem pede para pesquisar na internet sem um tema fica sabendo que nada foi pesquisado, e a recusa aparece para a
// direção. Nada sai, a pergunta não fica guardada e o dia não é gasto. Sem o pedido claro, a resposta sai como antes.
func TestInternet_PedidoSemTemaAvisaERegistra(t *testing.T) {
	const resposta = "Na base temos a ficha dela."
	for pergunta, pediu := range map[string]bool{
		"Pesquise na internet para mim, por favor":                        true,
		"procura o telefone da Marta Teles no google":                     true,
		"Não precisa pesquisar na internet, só diga o que temos da Marta": false,
		"O cliente viu na internet que o prazo mudou":                     false,
	} {
		leituras := 0
		a := novoInterno(t, comTema("nenhum", "", "false"), iateste.Texto(resposta)).comInternet(&leituras, "Marta Teles")
		e := a.equipe(t)
		a.trocarPergunta(t, e, pergunta)
		a.perguntar(t, e)
		quer := resposta
		if pediu {
			quer = avisoSemAssunto + "\n\n" + resposta
		}
		if got := a.respostas(t, e); !slices.Equal(got, []string{quer}) {
			t.Errorf("%q: respostas = %q", pergunta, got)
		}
		ps := a.modelo.Pedidos()
		if len(ps) != 2 || leituras != 0 || slices.ContainsFunc(ps, func(p ia.Pedido) bool { return p.PesquisaWeb }) ||
			strings.Contains(ps[1].Volatil, blocoSemInternet) != pediu {
			t.Errorf("%q: %d chamadas ao modelo e %d leituras de nomes", pergunta, len(ps), leituras)
		}
		ls := a.pesquisas(t, e)
		if !pediu {
			if len(ls) != 0 {
				t.Errorf("%q: registro = %+v", pergunta, ls)
			}
			continue
		}
		if len(ls) != 1 || ls[0].resultado != internetRecusada || ls[0].motivo != minutas.TemaSemAssunto || ls[0].tema != "" || ls[0].usuario != e.usuario ||
			strings.Contains(ls[0].linha, "Marta") {
			t.Errorf("%q: registro = %+v", pergunta, ls)
		}
		a.encher(t, e, pesquisasPorDia-1, "now()")
		if ok, err := a.n.navegador().reservarPesquisa(t.Context(), a.pedidosNovos(t, e, 1)[0], "teto do INSS"); !ok || err != nil {
			t.Errorf("%q: a recusa contou no limite do dia: %v", pergunta, err)
		}
	}
}
