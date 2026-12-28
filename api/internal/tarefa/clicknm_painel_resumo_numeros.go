package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Números do modelo simples para o resumo de IA (spec 055-I): os cards do modelo pela consulta-card (a mesma base
// fixa: tenant, espaço privado, arquivadas), no nó e com o filtro global do painel; das tarefas, só o nome das
// atrasadas.

// Limites do que vai para a IA.
const (
	maxAtrasadasResumo = 20
	maxPontosResumo    = 20
)

// pontoResumo é um item de uma carga por status com quantas tarefas tem.
type pontoResumo struct {
	Rotulo string  `json:"rotulo"`
	Valor  float64 `json:"valor"`
}

// cargaPessoas é a carga por responsável só em números agregados: nenhum nome de pessoa vai para a IA.
type cargaPessoas struct {
	PessoasComCarga int     `json:"pessoasComCarga"`
	Maior           float64 `json:"maior"`
	Menor           float64 `json:"menor"`
	SemResponsavel  float64 `json:"semResponsavel"`
}

// numerosPainel é tudo o que vai para a IA: números por título de card e os nomes das atrasadas, nunca descrição,
// comentário nem nome de pessoa.
type numerosPainel struct {
	Contadores     map[string]float64       `json:"contadores"`
	Cargas         map[string][]pontoResumo `json:"cargas"`
	CargasPessoas  map[string]cargaPessoas  `json:"cargasPessoas"`
	Atrasadas      int64                    `json:"atrasadas"`
	NomesAtrasadas []string                 `json:"nomesAtrasadas"`
	lidoEm         pgtype.Timestamptz       // a hora do banco em que os números foram lidos
}

// cardAtrasadas é a lista das atrasadas mais antigas, só para os nomes e o total.
func cardAtrasadas() CardPainel {
	return CardPainel{ID: idDeCard(), Tipo: cardLista, Titulo: "Atrasadas", Largura: 1, Limite: maxAtrasadasResumo,
		Filtro:  filtroDoModelo("e", condicaoDoModelo("prazo", "atrasada")),
		Ordenar: []OrdenacaoVisualizacao{{Campo: "prazo", Direcao: "asc"}}}
}

// lidoPorQuemNaoVe: o resumo é um por painel, e só o do escritório (sem nó) junta espaços que nem todo leitor vê. O de um
// nó só tem tarefas do espaço dele, que o leitor já vê para abrir o painel, e o privado só o criador lê.
func lidoPorQuemNaoVe(v db.Visualizaco) bool {
	return !v.Privada && !v.EspacoID.Valid && !v.PastaID.Valid && !v.ListaID.Valid
}

// numerosDoPainel consulta os cards do modelo simples numa transação de leitura com statement_timeout de 5 s.
func numerosDoPainel(ctx context.Context, b Transacional, quem sessao.Identidade, v db.Visualizaco) (numerosPainel, error) {
	var cfg ConfigVisualizacao
	if err := json.Unmarshal(v.Config, &cfg); err != nil {
		return numerosPainel{}, fmt.Errorf("ler config do painel: %w", err)
	}
	n := numerosPainel{Contadores: map[string]float64{}, Cargas: map[string][]pontoResumo{},
		CargasPessoas: map[string]cargaPessoas{}, NomesAtrasadas: []string{}}
	err := pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		if err := prepararLeitura(ctx, tx); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT now()").Scan(&n.lidoEm); err != nil {
			return fmt.Errorf("hora da leitura: %w", err)
		}
		consultar := func(c CardPainel) (DadosCard, error) {
			return ConsultarCardNaTx(ctx, tx, quem, PedidoCard{No: donoDaLinha(v), FiltroGlobal: cfg.FiltroGlobal, Card: c,
				semPrivado: lidoPorQuemNaoVe(v)})
		}
		for _, c := range ModeloSimplesPainel() {
			if c.Tipo == cardResumoIA || (c.Tipo == cardLista && c.Filtro == nil) {
				continue // o próprio resumo e a atividade recente não têm número para a IA
			}
			d, err := consultar(c)
			if err != nil {
				return fmt.Errorf("card %s do resumo: %w", c.Titulo, err)
			}
			if c.Por == "responsavel" {
				n.CargasPessoas[c.Titulo] = agregarPessoas(d)
			} else {
				n.somar(c.Titulo, d)
			}
		}
		d, err := consultar(cardAtrasadas())
		if err != nil {
			return fmt.Errorf("atrasadas do resumo: %w", err)
		}
		n.atrasadas(d)
		return nil
	})
	return n, err
}

// somar guarda o dado do card pelo título: valor e total viram contador, a série vira carga e as séries somam.
func (n *numerosPainel) somar(titulo string, d DadosCard) {
	switch {
	case d.Tipo == dadoValor && d.Valor != nil:
		n.Contadores[titulo] = *d.Valor
	case d.Tipo == dadoTarefas && d.Total != nil:
		n.Contadores[titulo] = float64(*d.Total)
	case len(d.Serie) > 0:
		ps := make([]pontoResumo, 0, min(len(d.Serie), maxPontosResumo))
		for _, p := range d.Serie[:min(len(d.Serie), maxPontosResumo)] {
			ps = append(ps, pontoResumo{Rotulo: rotuloDoPonto(p), Valor: p.Valor})
		}
		n.Cargas[titulo] = ps
	default:
		var soma float64
		for _, s := range d.Series {
			for _, p := range s.Pontos {
				soma += p.Valor
			}
		}
		n.Contadores[titulo] = soma
	}
}

// agregarPessoas resume a série por responsável: quantas pessoas têm carga, a maior e a menor, e o sem responsável.
func agregarPessoas(d DadosCard) cargaPessoas {
	var c cargaPessoas
	for _, p := range d.Serie {
		if p.Chave == chaveVazio {
			c.SemResponsavel += p.Valor
			continue
		}
		if c.PessoasComCarga == 0 || p.Valor > c.Maior {
			c.Maior = p.Valor
		}
		if c.PessoasComCarga == 0 || p.Valor < c.Menor {
			c.Menor = p.Valor
		}
		c.PessoasComCarga++
	}
	return c
}

// rotuloDoPonto é o nome do status; o grupo sem valor vem sem rótulo.
func rotuloDoPonto(p PontoSerie) string {
	if p.Chave == chaveVazio {
		return "sem valor"
	}
	if p.Rotulo == "" {
		return p.Chave
	}
	return p.Rotulo
}

// atrasadas guarda o total e só o nome (a coluna descricao é o título da tarefa) das atrasadas.
func (n *numerosPainel) atrasadas(d DadosCard) {
	if d.Total != nil {
		n.Atrasadas = *d.Total
	}
	for _, t := range d.Tarefas[:min(len(d.Tarefas), maxAtrasadasResumo)] {
		n.NomesAtrasadas = append(n.NomesAtrasadas, t.Descricao)
	}
}
