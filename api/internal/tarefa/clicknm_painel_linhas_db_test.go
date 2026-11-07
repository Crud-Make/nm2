package tarefa

import (
	"encoding/json"
	"testing"
)

// Rodapé da Tabela (055-D2): o card com linhas conta o mesmo conjunto que o total da grade. Na Entrada há Alfa e
// Bravo abertas, Charlie fechada e a Sub (filha da Alfa).

func TestCardComLinhasBateComAGrade(t *testing.T) {
	s := novoCenarioConsulta(t)
	lista := DonoVisualizacao{Tipo: noLista, ID: s.c.lista.String()}
	fechado := filtroDe("grupo", "", "e", q(GrupoFechado))
	baixa := filtroDe("prioridade", "", "e", q("baixa"))
	casos := []struct {
		linhas LinhasDoCard
		cfg    string
		quer   float64
	}{
		{LinhasDoCard{}, `{}`, 2},
		{LinhasDoCard{IncluirFechadas: true}, `{}`, 3},
		{LinhasDoCard{Subtarefas: modoComoLinhas}, `{}`, 3},
		{LinhasDoCard{Subtarefas: modoComoLinhas, IncluirFechadas: true}, `{}`, 4},
		{LinhasDoCard{}, fechado, 0},
		{LinhasDoCard{IncluirFechadas: true}, fechado, 1},
		{LinhasDoCard{}, baixa, 0},
		{LinhasDoCard{IncluirSubtarefas: true}, baixa, 1},
	}
	for _, k := range casos {
		var cfg ConfigVisualizacao
		if err := json.Unmarshal([]byte(k.cfg), &cfg); err != nil {
			t.Fatal(err)
		}
		cfg.IncluirFechadas, cfg.IncluirSubtarefas, cfg.Subtarefas = k.linhas.IncluirFechadas, k.linhas.IncluirSubtarefas, k.linhas.Subtarefas
		r, err := ConsultarTarefasClickNM(t.Context(), s.pool, s.atendente, PedidoConsulta{Dono: lista, Config: cfg, Pagina: 1})
		if err != nil {
			t.Fatalf("grade %+v %s: %v", k.linhas, k.cfg, err)
		}
		linhas := k.linhas
		card := CardPainel{ID: idCardTeste, Tipo: cardContador, Titulo: "Contagem", Largura: 1, Filtro: cfg.Filtros}
		d, err := ConsultarCardPainel(t.Context(), s.pool, s.atendente, PedidoCard{No: lista, Card: card, Linhas: &linhas})
		if err != nil {
			t.Fatalf("card %+v %s: %v", k.linhas, k.cfg, err)
		}
		if d.Valor == nil || *d.Valor != float64(r.Total) || r.Total != int64(k.quer) {
			t.Errorf("%+v %s: card %v, grade %d, quero %v", k.linhas, k.cfg, d.Valor, r.Total, k.quer)
		}
	}
	// sem linhas, o card do painel segue a regra dele: o filtro que cita grupo traz a fechada
	d, err := ConsultarCardPainel(t.Context(), s.pool, s.atendente, PedidoCard{No: lista,
		Card: CardPainel{ID: idCardTeste, Tipo: cardContador, Titulo: "C", Largura: 1, Filtro: filtroDoCard(t, fechado)}})
	if err != nil || d.Valor == nil || *d.Valor != 1 {
		t.Errorf("card do painel sem linhas: %+v %v", d, err)
	}
}

func filtroDoCard(t *testing.T, cfg string) *FiltrosVisualizacao {
	t.Helper()
	var c ConfigVisualizacao
	if err := json.Unmarshal([]byte(cfg), &c); err != nil {
		t.Fatal(err)
	}
	return c.Filtros
}
