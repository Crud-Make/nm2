package clickup

import (
	"context"
	"sync"
	"time"
)

const (
	// TetoPorMinuto é o máximo de pedidos por minuto por Cliente (o ClickUp aceita 100 no plano mais baixo).
	TetoPorMinuto  = 90
	minimoRestante = 5
	janela         = time.Minute
)

// limitador guarda os instantes dos últimos pedidos e a pausa pedida pelos cabeçalhos do ClickUp.
type limitador struct {
	mu      sync.Mutex
	feitos  []time.Time
	pausaAt time.Time
}

func (l *limitador) pausarAte(t time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if t.After(l.pausaAt) {
		l.pausaAt = t
	}
}

// reservar registra o pedido e devolve zero, ou devolve quanto falta esperar sem registrar.
func (l *limitador) reservar(agora time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if agora.Before(l.pausaAt) {
		return l.pausaAt.Sub(agora)
	}
	corte := agora.Add(-janela)
	i := 0
	for i < len(l.feitos) && !l.feitos[i].After(corte) {
		i++
	}
	l.feitos = l.feitos[i:]
	if len(l.feitos) >= TetoPorMinuto {
		return l.feitos[0].Add(janela).Sub(agora)
	}
	l.feitos = append(l.feitos, agora)
	return 0
}

// esperarVez bloqueia até o limitador liberar um pedido.
func (c *Cliente) esperarVez(ctx context.Context) error {
	for {
		falta := c.limitador.reservar(c.agora())
		if falta <= 0 {
			return nil
		}
		if err := c.dormir(ctx, falta); err != nil {
			return err
		}
	}
}
