// Package chaves é a Central de chaves da plataforma (spec 025, decisão 013): a chave da Anthropic e a da OpenAI,
// trocadas pela tela pelo dono da plataforma, gravadas cifradas e lidas com cache curto. A tela vence o .env.
package chaves

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
)

// Provedor é de quem é a chave.
type Provedor string

// Os dois provedores da spec 025 ("as 2").
const (
	Anthropic Provedor = "anthropic"
	OpenAI    Provedor = "openai"
)

var provedores = []Provedor{Anthropic, OpenAI}

// Origem é de onde vem a chave em uso.
type Origem string

// Origens do schema ChavePlataforma.
const (
	Tela    Origem = "tela"
	Env     Origem = "env"
	Nenhuma Origem = "nenhuma"
)

// validade é o teto do cache (decisão 013): a troca em outro processo vale em até 60 s.
const validade = 60 * time.Second

// armazem é o que a Fonte e os casos de uso pedem ao banco; *db.Queries cumpre, o teste troca por um falso.
type armazem interface {
	ListarChaves(ctx context.Context) ([]db.ChavesPlataforma, error)
	GravarChave(ctx context.Context, arg db.GravarChaveParams) error
	RemoverChave(ctx context.Context, provedor string) (int64, error)
}

// emUso é a chave que vale agora para um provedor; a chave nunca sai deste pacote por log ou resposta.
type emUso struct {
	chave      string
	origem     Origem
	trocadaPor string
	trocadaEm  time.Time
}

// Fonte resolve a chave em uso por provedor: tela (decifrada) vence o .env; cache em memória de até 60 s.
type Fonte struct {
	banco armazem
	cifra *cifra.Cifra
	env   map[Provedor]string
	agora func() time.Time

	mu       sync.Mutex
	cache    map[Provedor]emUso
	lidaEm   time.Time
	geracao  int // sobe a cada troca: leitura iniciada antes dela não grava o cache
	recusada map[Provedor]bool
}

func novaFonte(banco armazem, c *cifra.Cifra, env map[Provedor]string) *Fonte {
	return &Fonte{banco: banco, cifra: c, env: env, agora: time.Now, recusada: map[Provedor]bool{}}
}

// De entrega o chaveiro de um provedor no formato que ia.Anthropic e embedding.OpenAI pedem.
func (f *Fonte) De(p Provedor) Chaveiro {
	return Chaveiro{f: f, p: p}
}

// Chaveiro é a chave de um provedor, pedida a cada chamada.
type Chaveiro struct {
	f *Fonte
	p Provedor
}

// Chave devolve a chave em uso, vazia quando falta.
func (c Chaveiro) Chave(ctx context.Context) string { return c.f.atual(ctx)[c.p].chave }

// Marcar guarda em memória se a última chamada real ao provedor recusou a chave (estado "invalida").
func (c Chaveiro) Marcar(recusada bool) {
	c.f.mu.Lock()
	defer c.f.mu.Unlock()
	c.f.recusada[c.p] = recusada
}

// Tem diz se há chave em uso; é o TemChaveIA da tela Agente.
func (c Chaveiro) Tem(ctx context.Context) bool { return c.Chave(ctx) != "" }

func (f *Fonte) atual(ctx context.Context) map[Provedor]emUso {
	f.mu.Lock()
	if f.cache != nil && f.agora().Sub(f.lidaEm) < validade {
		defer f.mu.Unlock()
		return f.cache
	}
	geracao := f.geracao
	f.mu.Unlock()
	return f.recarregar(ctx, geracao)
}

// lerAgora ignora o cache e o renova.
func (f *Fonte) lerAgora(ctx context.Context) map[Provedor]emUso {
	f.mu.Lock()
	geracao := f.geracao
	f.mu.Unlock()
	return f.recarregar(ctx, geracao)
}

// recarregar lê o banco fora do lock; banco fora do ar vale o .env sem guardar, para a próxima chamada tentar de novo.
func (f *Fonte) recarregar(ctx context.Context, geracao int) map[Provedor]emUso {
	linhas, err := f.banco.ListarChaves(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "chaves: ler do banco; vale o .env", "erro", err)
		return f.doEnv()
	}
	uso := f.doEnv()
	for _, l := range linhas {
		p := Provedor(l.Provedor)
		chave, err := f.cifra.Decifrar(l.Cifrada, associado(p))
		if err != nil {
			slog.ErrorContext(ctx, "chaves: decifrar a chave da tela; vale o .env", "provedor", p, "erro", err)
			continue
		}
		uso[p] = emUso{chave: string(chave), origem: Tela, trocadaPor: l.TrocadaPor, trocadaEm: l.TrocadaEm.Time}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if geracao == f.geracao {
		f.cache, f.lidaEm = uso, f.agora()
	}
	return uso
}

func (f *Fonte) doEnv() map[Provedor]emUso {
	uso := make(map[Provedor]emUso, len(provedores))
	for _, p := range provedores {
		uso[p] = emUso{origem: Nenhuma}
		if f.env[p] != "" {
			uso[p] = emUso{chave: f.env[p], origem: Env}
		}
	}
	return uso
}

// invalidar faz a próxima leitura ir ao banco: o PUT e o DELETE valem na hora neste processo.
func (f *Fonte) invalidar(p Provedor) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.geracao++
	f.cache = nil
	delete(f.recusada, p)
}

func (f *Fonte) estaRecusada(p Provedor) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.recusada[p]
}

// associado é o dado associado fixo da cifra (decisão 013): a chave de um provedor não decifra como a do outro.
func associado(p Provedor) []byte { return []byte("plataforma:" + string(p)) }
