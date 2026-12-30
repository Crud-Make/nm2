// Package iateste tem o Modelo falso para teste: respostas roteirizadas, sem rede.
package iateste

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// ErrRoteiroAcabou é uma chamada a mais do que o teste previu.
var ErrRoteiroAcabou = errors.New("iateste: roteiro acabou")

// Passo é o que o falso devolve numa chamada.
type Passo struct {
	Resposta ia.Resposta
	Erro     error
}

// Falso devolve os passos na ordem e guarda os pedidos recebidos.
type Falso struct {
	mu      sync.Mutex
	roteiro []Passo
	pedidos []ia.Pedido
}

// Novo monta o falso com o roteiro das chamadas.
func Novo(roteiro ...Passo) *Falso {
	return &Falso{roteiro: roteiro}
}

// Texto é o passo de uma resposta só com texto.
func Texto(t string) Passo {
	return Passo{Resposta: ia.Resposta{Texto: t}}
}

// Chamadas é o passo de uma resposta que pede ferramentas.
func Chamadas(c ...ia.Chamada) Passo {
	return Passo{Resposta: ia.Resposta{Chamadas: c}}
}

// Falha é o passo que devolve erro.
func Falha(err error) Passo {
	return Passo{Erro: err}
}

// Conversar devolve o próximo passo do roteiro; o Uso.Modelo vem do pedido quando o passo não diz.
func (f *Falso) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pedidos = append(f.pedidos, p)
	if err := ctx.Err(); err != nil {
		return ia.Resposta{}, err
	}
	if len(f.roteiro) == 0 {
		return ia.Resposta{}, ErrRoteiroAcabou
	}
	passo := f.roteiro[0]
	f.roteiro = f.roteiro[1:]
	if passo.Resposta.Uso.Modelo == "" {
		passo.Resposta.Uso.Modelo = p.Modelo
	}
	return passo.Resposta, passo.Erro
}

// Pedidos devolve uma cópia do que o falso recebeu, na ordem.
func (f *Falso) Pedidos() []ia.Pedido {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]ia.Pedido(nil), f.pedidos...)
}

var _ ia.Modelo = (*Falso)(nil)

// Dentro tira o delimitador do conteúdo de fora (ia.Conteudo), para o teste ler o JSON que a ferramenta devolveu.
func Dentro(conteudo string) string {
	_, dentro, _ := strings.Cut(conteudo, "\">\n")
	return strings.TrimSuffix(dentro, "\n</conteudo>")
}
