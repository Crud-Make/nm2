package tarefa

import (
	"crypto/rand"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"
)

// Modelo simples do painel (spec 055-I, item 55): o painel criado sem cards nasce com o resumo de IA, os contadores
// (sem responsável, em andamento, concluídas na semana), a carga por status, as tarefas por responsável, as que vencem
// e as atrasadas, e a atividade recente. O filtro não tem "concluída em", então as concluídas na semana são o gráfico
// no tempo de concluídas com um período (a semana atual).

const tipoPainel = "painel"

func condicaoDoModelo(campo, operador string, valores ...string) CondicaoFiltro {
	k := CondicaoFiltro{Campo: campo, Operador: operador}
	for _, v := range valores {
		b, _ := json.Marshal(v)
		k.Valores = append(k.Valores, b)
	}
	return k
}

func filtroDoModelo(ligacao string, ks ...CondicaoFiltro) *FiltrosVisualizacao {
	return &FiltrosVisualizacao{Ligacao: ligacao, Condicoes: ks}
}

// idDeCard é um uuid v4 novo (o id do card é da tela; aqui só no modelo).
func idDeCard() string {
	id := pgtype.UUID{Valid: true}
	_, _ = rand.Read(id.Bytes[:]) // crypto/rand.Read nunca falha (doc do pacote)
	id.Bytes[6] = id.Bytes[6]&0x0f | 0x40
	id.Bytes[8] = id.Bytes[8]&0x3f | 0x80
	return id.String()
}

// ModeloSimplesPainel são os cards do modelo simples, com ids novos a cada chamada.
func ModeloSimplesPainel() []CardPainel {
	card := func(tipo, titulo string, largura int) CardPainel {
		return CardPainel{ID: idDeCard(), Tipo: tipo, Titulo: titulo, Largura: largura}
	}
	semResp, andamento := card(cardContador, "Sem responsável", 1), card(cardContador, "Em andamento", 1)
	semResp.Filtro = filtroDoModelo("e", condicaoDoModelo("responsavel", "vazio"))
	andamento.Filtro = filtroDoModelo("e", condicaoDoModelo("grupo", "e", GrupoAtivo))
	concluidas := card(cardGrafico, "Concluídas na semana", 2)
	concluidas.Forma, concluidas.Por = "barras", "tempo"
	concluidas.Tempo = &TempoGraficoCard{Medida: "concluidas", Periodo: "semana", Periodos: 1}
	porStatus, porResp := card(cardCarga, "Carga por status", 2), card(cardCarga, "Tarefas por responsável", 2)
	porStatus.Por, porResp.Por = "status", "responsavel"
	vencendo := card(cardLista, "Vencendo e atrasadas", 2)
	vencendo.Filtro = filtroDoModelo("ou", condicaoDoModelo("prazo", "atrasada"), condicaoDoModelo("prazo", "hoje"))
	vencendo.Ordenar, vencendo.Limite = []OrdenacaoVisualizacao{{Campo: "prazo", Direcao: "asc"}}, 10
	recentes := card(cardLista, "Atividade recente", 2)
	recentes.Ordenar, recentes.Limite = []OrdenacaoVisualizacao{{Campo: "atualizadaEm", Direcao: "desc"}}, 10
	return []CardPainel{card(cardResumoIA, "Resumo", 4), semResp, andamento, concluidas, porStatus, porResp, vencendo, recentes}
}
