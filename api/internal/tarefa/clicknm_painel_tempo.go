package tarefa

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// Cards no tempo (spec 055-I), no fuso de São Paulo: o gráfico de criadas ou concluídas por dia ou semana (até 12
// períodos até o atual, os vazios com 0) e o card tempo, que soma tempo_lancamentos (055-G) por pessoa ou por dia
// na semana (segunda a domingo) ou no mês corrente. Só os lançamentos fechados (com duração) entram.

// unidadesDeTempo e colunasDoTempo fecham o que entra no SQL.
var (
	unidadesDeTempo = map[string]string{"dia": "day", "semana": "week", "mes": "month"}
	colunasDoTempo  = map[string]string{"criadas": "t.criada_em", "concluidas": "t.concluida_em"}
)

// localSP é o instante na hora de São Paulo.
func localSP(expr string) string { return "(" + expr + " AT TIME ZONE '" + fusoClickNM + "')" }

// instanteSP converte uma hora local de São Paulo (sem fuso) no instante (timestamptz). Comparar a coluna crua com o
// limite convertido deixa o Postgres usar o índice, o que localSP(coluna) impede.
func instanteSP(expr string) string { return localSP("(" + expr + ")") }

// inicioDoPeriodo é o começo do período atual em São Paulo (dia, semana ou mês).
func inicioDoPeriodo(unidade string) string {
	return "date_trunc('" + unidade + "', " + localSP("now()") + ")"
}

// graficoNoTempo conta as criadas ou concluídas por período, uma série com os n períodos até o atual.
func graficoNoTempo(ctx context.Context, tx pgx.Tx, m *montador, onde string, tg TempoGraficoCard) (DadosCard, error) {
	unidade, ok := unidadesDeTempo[tg.Periodo]
	col, okCol := colunasDoTempo[tg.Medida]
	if !ok || !okCol || tg.Periodo == "mes" || tg.Periodos < 1 || tg.Periodos > 12 {
		return DadosCard{}, erroCard("card.tempo")
	}
	passo := "interval '1 " + unidade + "'"
	desde := "(" + inicioDoPeriodo(unidade) + " - (" + m.param(tg.Periodos) + "::int - 1) * " + passo + ")"
	sql := `SELECT p.ini::date::text, '', NULL::text, coalesce(c.n, 0)::float8
FROM generate_series(` + desde + `, ` + inicioDoPeriodo(unidade) + `, ` + passo + `) AS p (ini)
LEFT JOIN (SELECT date_trunc('` + unidade + `', ` + localSP(col) + `) AS ini, count(*) AS n FROM tarefas t
  WHERE ` + onde + ` AND ` + col + ` IS NOT NULL AND ` + col + ` >= ` + instanteSP(desde) + ` GROUP BY 1) c USING (ini)
ORDER BY p.ini`
	d, err := lerSerie(ctx, tx, sql, m.args)
	if err != nil {
		return d, err
	}
	return DadosCard{Tipo: dadoSeries, Series: []SerieCard{{Chave: tg.Medida, Pontos: d.Serie}}}, nil
}

// lancamentosDoCard são os lançamentos fechados do período atual nas tarefas que casam (l e t).
func lancamentosDoCard(onde, unidade string) string {
	return `tempo_lancamentos l JOIN tarefas t ON t.tenant_id = l.tenant_id AND t.id = l.tarefa_id
  WHERE l.tenant_id = $1 AND l.duracao_seg IS NOT NULL AND l.inicio >= ` + instanteSP(inicioDoPeriodo(unidade)) +
		` AND l.inicio < ` + instanteSP(inicioDoPeriodo(unidade)+` + interval '1 `+unidade+`'`) + ` AND ` + onde
}

// tempoDoCard soma os segundos lançados por pessoa (a que mais lançou primeiro) ou por dia do período (todos os dias).
func tempoDoCard(ctx context.Context, tx pgx.Tx, m *montador, onde string, card CardPainel) (DadosCard, error) {
	unidade, ok := unidadesDeTempo[card.Periodo]
	if !ok || card.Periodo == "dia" {
		return DadosCard{}, erroCard("card.periodo")
	}
	de := lancamentosDoCard(onde, unidade)
	switch card.Por {
	case "pessoa":
		return lerSerie(ctx, tx, `SELECT l.usuario_id::text,
  coalesce((SELECT u.nome FROM usuarios u WHERE u.tenant_id = l.tenant_id AND u.id = l.usuario_id), ''), NULL::text,
  sum(l.duracao_seg)::float8
FROM `+de+` GROUP BY l.tenant_id, l.usuario_id ORDER BY 4 DESC, 2, 1 LIMIT `+strconv.Itoa(maxPontosSerie), m.args)
	case "dia":
		return lerSerie(ctx, tx, `SELECT p.dia::date::text, '', NULL::text, coalesce(c.s, 0)::float8
FROM generate_series(`+inicioDoPeriodo(unidade)+`, `+inicioDoPeriodo(unidade)+` + interval '1 `+unidade+`' - interval '1 day',
  interval '1 day') AS p (dia)
LEFT JOIN (SELECT date_trunc('day', `+localSP("l.inicio")+`) AS dia, sum(l.duracao_seg) AS s FROM `+de+` GROUP BY 1) c USING (dia)
ORDER BY p.dia`, m.args)
	}
	return DadosCard{}, erroCard("card.por")
}
