package equipe

import (
	"context"
	"slices"
	"sync"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Lido é o que uma ferramenta devolveu; Entrada é o que o modelo pediu e não prova nada sozinha.
type Lido struct{ Ferramenta, Entrada, Texto string }

// Leitura junta o que as ferramentas devolveram na pergunta, para conferir as citações da resposta (spec 109, item 8).
type Leitura struct {
	mu    sync.Mutex
	lidos []Lido
}

type chaveLeitura struct{}

// ComLeitura liga a leitura ao pedido; nil desliga (o texto que outra IA escreveu não é fonte).
func ComLeitura(ctx context.Context, l *Leitura) context.Context {
	return context.WithValue(ctx, chaveLeitura{}, l)
}

// DaLeitura devolve a leitura do pedido ou nil.
func DaLeitura(ctx context.Context) *Leitura {
	l, _ := ctx.Value(chaveLeitura{}).(*Leitura)
	return l
}

// Leu anota o que a chamada devolveu; erro e recusa não são leitura.
func Leu(ctx context.Context, c ia.Chamada, r ia.Resultado) {
	l := DaLeitura(ctx)
	if l == nil || r.Erro || r.Conteudo == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lidos = append(l.lidos, Lido{Ferramenta: c.Nome, Entrada: string(c.Entrada), Texto: r.Conteudo})
}

// Lidos devolve uma cópia do que foi lido até aqui.
func (l *Leitura) Lidos() []Lido {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.lidos)
}
