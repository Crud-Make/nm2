package dossie

import (
	"math"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

const parteFeito = "feito"

// nomesDasPartes são as listas do Historico, como o JSON as chama e na ordem dele.
var nomesDasPartes = []string{"tarefasAbertas", "pendencias", "documentosFaltando", "itensDeChecklistAbertos", "prazos",
	"proximasAudiencias", "processos", "tarefasSemPasta", parteFeito}

// pagina é o pedaço pedido (spec 116, item 35): sem parte, o começo de todas; com ela, só a parte, depois dos itens de antes.
type pagina struct {
	parte string
	antes int
}

// lerPagina recusa, antes de ler, a parte e a posição que não dá para atender.
func lerPagina(p acervo.PedidoDoHistorico) (pagina, error) {
	chave := chaveDaParte(p.Parte)
	i := slices.IndexFunc(nomesDasPartes, func(nome string) bool { return chaveDaParte(nome) == chave })
	switch nomes := strings.Join(nomesDasPartes, ", "); {
	case p.APartirDe < 0:
		return pagina{}, acervo.RecusaDoHistorico("aPartirDe é a posição do primeiro item, a partir de 1.")
	case chave == "" && p.APartirDe > 0:
		return pagina{}, acervo.RecusaDoHistorico("aPartirDe vale para uma parte só; mande também parte, que é uma destas: " + nomes + ".")
	case chave == "":
		return pagina{}, nil
	case i < 0:
		return pagina{}, acervo.RecusaDoHistorico("O histórico não tem essa parte; parte é uma destas: " + nomes + ".")
	}
	return pagina{nomesDasPartes[i], min(max(p.APartirDe-1, 0), math.MaxInt32-tetoDeFatos)}, nil // o teto da leitura é int32
}

// chaveDaParte compara o nome da parte sem acento, caixa, espaço nem pontuação.
func chaveDaParte(nome string) string { return strings.Join(tarefa.Palavras(nome), "") }

// quer diz se a parte sai: a pedida ou, sem nenhuma, todas.
func (p pagina) quer(parte string) bool { return p.parte == "" || p.parte == parte }

// teto é quanto cada leitura traz: a página e tudo o que vem antes dela, para a ordem e o total serem os mesmos em toda página.
func (p pagina) teto(limite int) int32 { return int32(p.antes + limite) }

// Lista é uma parte com teto: Total conta tudo, ForaDaLista, o que ainda não saiu, e ContinuaEm, a posição do próximo item.
type Lista[T any] struct {
	Total       int  `json:"total"`
	ForaDaLista int  `json:"foraDaLista,omitempty"`
	ContinuaEm  int  `json:"continuaEm,omitempty"`
	Itens       []T  `json:"itens,omitempty"`
	antes       int  // quantos itens vieram antes desta página
	incompleta  bool // uma das leituras falhou: a posição não valeria na próxima
}

func lista[T any](itens []T, total int) *Lista[T] { return folha(pagina{}, itens, total, len(itens)) }

// folha tira a página do que foi lido desde o começo da parte.
func folha[T any](p pagina, lidos []T, total, limite int) *Lista[T] {
	antes := min(p.antes, len(lidos))
	return Lista[T]{Total: total, Itens: lidos[antes:], antes: antes}.cortar(limite)
}

func (l Lista[T]) cortar(n int) *Lista[T] {
	l.Itens = l.Itens[:min(len(l.Itens), n)]
	ditos := l.antes + len(l.Itens)
	l.ForaDaLista, l.ContinuaEm = l.Total-ditos, 0
	if l.ForaDaLista > 0 && !l.incompleta {
		l.ContinuaEm = ditos + 1
	}
	return &l
}
