package tarefa

import (
	"cmp"
	"context"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Dado dos cards contador, carga (e gráfico por categoria), lista e cálculo (spec 055-I): SQL do montador da 025,
// valores só como $n e expressões tiradas dos mapas fechados abaixo.

// maxPontosSerie é o teto da série do contrato (DadosCardSerie.serie maxItems 500).
const maxPontosSerie = 500

func contarCard(ctx context.Context, tx pgx.Tx, m *montador, onde string) (DadosCard, error) {
	var n int64
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM tarefas t WHERE "+onde, m.args...).Scan(&n); err != nil {
		return DadosCard{}, fmt.Errorf("contador do card: %w", err)
	}
	v := float64(n)
	return DadosCard{Tipo: dadoValor, Valor: &v, Unidade: "tarefas", Total: &n}, nil
}

// serieDoCard conta as tarefas por chave (status, responsável, prioridade ou tag), na ordem dos grupos da consulta.
func serieDoCard(ctx context.Context, tx pgx.Tx, m *montador, onde, por string) (DadosCard, error) {
	chaves, err := m.chaves(&AgrupamentoVisualizacao{Tipo: por}, nil)
	if err != nil || !porCarga[por] {
		return DadosCard{}, erroCard("card.por")
	}
	sql := `SELECT k.chave, max(k.rotulo), max(k.cor), count(*) FROM tarefas t
  CROSS JOIN LATERAL (` + chaves + `) AS k (chave, rotulo, cor, limite, peso)
  WHERE ` + onde + ` GROUP BY k.chave
  ORDER BY k.chave = 'vazio', min(k.peso) NULLS LAST, lower(max(k.rotulo)), k.chave LIMIT ` + strconv.Itoa(maxPontosSerie)
	return lerSerie(ctx, tx, sql, m.args)
}

// lerSerie lê (chave, rótulo, cor, valor) e devolve a série.
func lerSerie(ctx context.Context, tx pgx.Tx, sql string, args []any) (DadosCard, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return DadosCard{}, fmt.Errorf("série do card: %w", err)
	}
	var (
		p   PontoSerie
		cor pgtype.Text
	)
	serie := []PontoSerie{}
	_, err = pgx.ForEachRow(rows, []any{&p.Chave, &p.Rotulo, &cor, &p.Valor}, func() error {
		p.Cor = cor.String
		serie = append(serie, p)
		return nil
	})
	if err != nil {
		return DadosCard{}, fmt.Errorf("ler série do card: %w", err)
	}
	return DadosCard{Tipo: dadoSerie, Serie: serie}, nil
}

// listaDoCard traz as primeiras tarefas pela ordenação do card (sem ordenar, a manual) e o total que casa.
func listaDoCard(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, m *montador, onde string, card CardPainel) (DadosCard, error) {
	var total int64
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM tarefas t WHERE "+onde, m.args...).Scan(&total); err != nil {
		return DadosCard{}, fmt.Errorf("total da lista do card: %w", err)
	}
	ordem, err := m.ordenacao(card.Ordenar)
	if err != nil {
		return DadosCard{}, err
	}
	ts, err := lerFilhas(ctx, tx, "SELECT "+colunasConsulta+" FROM tarefas t WHERE "+onde+" ORDER BY "+ordem+
		" LIMIT "+strconv.Itoa(min(max(card.Limite, 1), 20)), m.args)
	if err != nil {
		return DadosCard{}, err
	}
	pg := novaPagina(ts)
	if err := pg.completar(ctx, tx, quem, nil); err != nil {
		return DadosCard{}, err
	}
	if pg.ts == nil {
		pg.ts = []ItemDaConsulta{}
	}
	return DadosCard{Tipo: dadoTarefas, Tarefas: pg.ts, Total: &total}, nil
}

// agregacoes e camposDoCalculo fecham o que entra no SQL do cálculo.
var agregacoes = map[string]string{"soma": "sum", "media": "avg", "minimo": "min", "maximo": "max"}

var camposDoCalculo = map[string]struct{ expr, unidade string }{
	"estimativa": {"t.estimativa_min::numeric", "minutos"},
	"pontos":     {"t.pontos::numeric", "pontos"},
	"tempoLancado": {`(SELECT sum(l.duracao_seg) FROM tempo_lancamentos l
    WHERE l.tenant_id = t.tenant_id AND l.tarefa_id = t.id AND l.duracao_seg IS NOT NULL)::numeric`, "segundos"},
}

// calcularCard faz a soma, média, mínimo ou máximo do número das tarefas que casam; sem número, 0 com total 0.
func calcularCard(ctx context.Context, tx pgx.Tx, m *montador, onde string, card CardPainel) (DadosCard, error) {
	agg, ok := agregacoes[card.Operacao]
	if !ok {
		return DadosCard{}, erroCard("card.operacao")
	}
	expr, unidade, moeda, err := m.exprDoCalculo(card)
	if err != nil {
		return DadosCard{}, err
	}
	var (
		v float64
		n int64
	)
	sql := "SELECT coalesce(" + agg + "(s.x), 0)::float8, count(s.x) FROM (SELECT " + expr + " AS x FROM tarefas t WHERE " +
		onde + ") s"
	if err := tx.QueryRow(ctx, sql, m.args...).Scan(&v, &n); err != nil {
		return DadosCard{}, fmt.Errorf("cálculo do card: %w", err)
	}
	return DadosCard{Tipo: dadoValor, Valor: &v, Unidade: unidade, Moeda: moeda, Total: &n}, nil
}

// exprDoCalculo é a expressão do número: coluna fixa, tempo lançado ou o valor do campo número ou moeda ($n).
func (m *montador) exprDoCalculo(card CardPainel) (expr, unidade, moeda string, err error) {
	if c, ok := camposDoCalculo[card.Campo]; ok {
		return c.expr, c.unidade, "", nil
	}
	if card.Campo != "campo" || !calculaveis[card.TipoCampo] {
		return "", "", "", erroCard("card.campo")
	}
	expr = "(SELECT " + numeroDoValor + " FROM tarefas_campos_valores v WHERE v.tenant_id = t.tenant_id" +
		" AND v.tarefa_id = t.id AND v.campo_id = " + m.param(card.CampoID) + "::uuid)"
	if card.TipoCampo == tipoCampoMoeda {
		return expr, "moeda", cmp.Or(card.moeda, "BRL"), nil // o campo gravado sem moeda é BRL (padrão do tipo)
	}
	return expr, "numero", "", nil
}
