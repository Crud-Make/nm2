// Package limite conta tentativas por chave numa janela fixa, na memória do processo (spec 002, decisão 000).
package limite

import (
	"sync"
	"time"
)

// varrerAcima limita a memória: passou disso, as janelas vencidas são apagadas.
const varrerAcima = 10_000

// Contador aceita até max eventos por chave em cada janela; perder a contagem num deploy é aceitável.
type Contador struct {
	max    int
	janela time.Duration
	mu     sync.Mutex
	contas map[string]conta
}

type conta struct {
	n      int
	inicio time.Time
}

// Novo devolve um contador vazio.
func Novo(maximo int, janela time.Duration) *Contador {
	return &Contador{max: maximo, janela: janela, contas: map[string]conta{}}
}

// Esgotado diz se a chave já gastou a janela e quanto falta para ela abrir de novo.
func (c *Contador) Esgotado(chave string) (bool, time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.esgotado(c.vigente(chave))
}

// Somar registra um evento da chave.
func (c *Contador) Somar(chave string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.somar(chave, c.vigente(chave))
}

// Tentar soma um evento e diz se ele passou do limite: atalho para limite por requisição.
func (c *Contador) Tentar(chave string) (bool, time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	atual := c.vigente(chave)
	esgotado, espera := c.esgotado(atual)
	if !esgotado {
		c.somar(chave, atual)
	}
	return esgotado, espera
}

// Zerar apaga a contagem da chave (login certo zera as falhas do e-mail).
func (c *Contador) Zerar(chave string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.contas, chave)
}

func (c *Contador) vigente(chave string) conta {
	atual, ok := c.contas[chave]
	if !ok || time.Since(atual.inicio) >= c.janela {
		return conta{inicio: time.Now()}
	}
	return atual
}

func (c *Contador) esgotado(atual conta) (bool, time.Duration) {
	if atual.n < c.max {
		return false, 0
	}
	return true, time.Until(atual.inicio.Add(c.janela))
}

func (c *Contador) somar(chave string, atual conta) {
	atual.n++
	c.contas[chave] = atual
	if len(c.contas) <= varrerAcima {
		return
	}
	for k, outra := range c.contas {
		if time.Since(outra.inicio) >= c.janela {
			delete(c.contas, k)
		}
	}
}
