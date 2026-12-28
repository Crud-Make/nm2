package tarefa

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Consulta de um card do painel (spec 055-I; decisão 025): o mesmo montador da consulta-tarefas, com a base fixa
// (tenant, espaço privado, arquivadas), o nó e o filtro do card em E com o filtroGlobal. Sem incluirFechadas no card,
// ele conta as abertas; o filtro que cita status ou grupo decide sozinho, e o tempo (gráfico no tempo e card tempo)
// conta as fechadas também. As subtarefas contam como tarefas.

// PedidoCard é o corpo do POST consulta-card.
type PedidoCard struct {
	No           DonoVisualizacao     `json:"no"`
	FiltroGlobal *FiltrosVisualizacao `json:"filtroGlobal,omitempty"`
	Card         CardPainel           `json:"card"`
	Linhas       *LinhasDoCard        `json:"linhas,omitempty"`
	// semPrivado conta só o que é aberto a todos, seja quem for que pediu (o resumo guardado do painel do escritório).
	semPrivado bool
}

// LinhasDoCard faz o card contar o mesmo conjunto das linhas da visualização (rodapé da Tabela, 055-D2).
type LinhasDoCard struct {
	IncluirFechadas   bool   `json:"incluirFechadas,omitempty"`
	IncluirSubtarefas bool   `json:"incluirSubtarefas,omitempty"`
	Subtarefas        string `json:"subtarefas,omitempty"`
}

const tituloCardNaoConsulta = "Este card não consulta tarefas"

// ConsultarCardPainel devolve o dado do card numa transação de leitura com statement_timeout de 5 s.
func ConsultarCardPainel(ctx context.Context, b Transacional, quem sessao.Identidade, p PedidoCard) (DadosCard, error) {
	var res DadosCard
	err := pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		if err := prepararLeitura(ctx, tx); err != nil {
			return err
		}
		var err error
		res, err = ConsultarCardNaTx(ctx, tx, quem, p)
		return err
	})
	return res, err
}

// ConsultarCardNaTx confere o nó e o card e devolve o dado dentro da transação de quem chama (o resumo de IA usa
// para os números do modelo simples); não abre transação nem muda o statement_timeout.
func ConsultarCardNaTx(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, p PedidoCard) (DadosCard, error) {
	n, err := donoDaConsulta(p.No)
	if err != nil {
		return DadosCard{}, err
	}
	q := db.New(tx)
	if n.tipo != donoEscritorio {
		if _, err := carregarNo(ctx, q, quem, n.tipo, n.id); err != nil {
			return DadosCard{}, err
		}
	}
	pedida := ConfigVisualizacao{FiltroGlobal: p.FiltroGlobal, Cards: []CardPainel{p.Card}}
	if p.Linhas != nil {
		pedida.IncluirFechadas, pedida.IncluirSubtarefas, pedida.Subtarefas = p.Linhas.IncluirFechadas, p.Linhas.IncluirSubtarefas, p.Linhas.Subtarefas
	}
	cfg, err := validarConfig(ctx, q, quem, p.No, pedida)
	if err != nil {
		return DadosCard{}, comCaminhoDoPedido(err)
	}
	card := cfg.Cards[0]
	if !card.consulta() {
		return DadosCard{}, erroConfig("card.tipo", tituloCardNaoConsulta)
	}
	m := novoMontador(quem)
	if p.semPrivado {
		m.semPrivado()
	}
	onde, err := m.ondeDoCard(n, cfg, p.Linhas != nil)
	if err != nil {
		return DadosCard{}, err
	}
	return dadosDoCard(ctx, tx, quem, m, onde, card)
}

// comCaminhoDoPedido troca o cards[0] da conferência pelo card do corpo.
func comCaminhoDoPedido(err error) error {
	if e, ok := errors.AsType[*ErrRegraClickNM](err); ok {
		if resto, achou := strings.CutPrefix(e.Detalhe, "cards[0]"); achou {
			return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: e.Titulo, Detalhe: "card" + resto}
		}
	}
	return err
}

// ondeDoCard é o WHERE do card: base fixa, nó, filtroGlobal e o filtro do card. Com linhas, o filtro do card e a
// base seguem o m.onde da consulta-tarefas (fechadas e subtarefas da config), e o filtroGlobal entra em E.
func (m *montador) ondeDoCard(n noConsulta, cfg ConfigVisualizacao, linhas bool) (string, error) {
	global, card := cfg.FiltroGlobal, cfg.Cards[0]
	if linhas {
		cfg.Filtros = card.Filtro
		w, err := m.onde(cfg, n)
		if err != nil {
			return "", err
		}
		g, err := m.filtro(global, "t")
		if err != nil || g == "" {
			return w, err
		}
		return w + " AND " + g, nil
	}
	w := m.base("t", fechadasNoCard(global, card)) + m.doDono(n)
	for _, f := range []*FiltrosVisualizacao{global, card.Filtro} {
		s, err := m.filtro(f, "t")
		if err != nil {
			return "", err
		}
		if s != "" {
			w += " AND " + s
		}
	}
	return w, nil
}

// fechadasNoCard: o tempo conta tudo; nos outros, só quando algum filtro cita status ou grupo.
func fechadasNoCard(global *FiltrosVisualizacao, card CardPainel) bool {
	if card.Tipo == cardTempo || (card.Tipo == cardGrafico && card.Por == "tempo") {
		return true
	}
	for _, f := range []*FiltrosVisualizacao{global, card.Filtro} {
		if f == nil {
			continue
		}
		for _, k := range f.Condicoes {
			if k.Campo == "status" || k.Campo == "grupo" {
				return true
			}
		}
	}
	return false
}

func dadosDoCard(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, m *montador, onde string, card CardPainel) (DadosCard, error) {
	switch {
	case card.Tipo == cardContador:
		return contarCard(ctx, tx, m, onde)
	case card.Tipo == cardCarga || (card.Tipo == cardGrafico && card.Por != "tempo"):
		return serieDoCard(ctx, tx, m, onde, card.Por)
	case card.Tipo == cardLista:
		return listaDoCard(ctx, tx, quem, m, onde, card)
	case card.Tipo == cardCalculo:
		return calcularCard(ctx, tx, m, onde, card)
	case card.Tipo == cardGrafico:
		return graficoNoTempo(ctx, tx, m, onde, *card.Tempo)
	case card.Tipo == cardSprint:
		return sprintsDoCard(ctx, tx, quem, card)
	case card.Tipo == cardMetas:
		return metasDoPainel(ctx, tx, quem, card)
	}
	return tempoDoCard(ctx, tx, m, onde, card)
}
