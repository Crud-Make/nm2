// Package chaves é a Central de chaves da plataforma (spec 025, decisões 013 e 038): as chaves da OpenAI, trocadas pela
// tela pelo dono da plataforma, gravadas cifradas e lidas com cache curto. A tela vence o .env.
package chaves

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
)

// Provedor é de quem é a chave.
type Provedor string

// A chave da OpenAI dos agentes, da voz e da base (decisão 038) e a própria do MinutoNM, também da OpenAI (spec 019, item 19).
const (
	OpenAI   Provedor = "openai"
	MinutoNM Provedor = "minutonm"
	// O app OAuth do Google (Gmail, Drive, Agenda), para quem não consegue pôr no .env da VPS.
	GoogleClientID     Provedor = "google_client_id"
	GoogleClientSecret Provedor = "google_client_secret"
)

var provedores = []Provedor{OpenAI, MinutoNM, GoogleClientID, GoogleClientSecret}

// Origem é de onde vem a chave em uso.
type Origem string

// Origens do schema ChavePlataforma.
const (
	Tela    Origem = "tela"
	Env     Origem = "env"
	Nenhuma Origem = "nenhuma"
)

// validade é o teto do cache (decisão 013): a troca em outro processo vale em até 60 s. respiro é quanto o .env vale
// sozinho com o banco fora, para cada chamada à IA não virar uma consulta que falha.
const (
	validade = 60 * time.Second
	respiro  = 10 * time.Second
)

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

	mu        sync.Mutex
	cache     map[Provedor]emUso
	validoAte time.Time
	geracao   int                 // sobe a cada troca: leitura iniciada antes dela não grava o cache
	problema  map[Provedor]string // o estado que a última chamada real deixou; vazio, nada contra a chave
}

func novaFonte(banco armazem, c *cifra.Cifra, env map[Provedor]string) *Fonte {
	return &Fonte{banco: banco, cifra: c, env: env, agora: time.Now, problema: map[Provedor]string{}}
}

// De entrega o chaveiro de um provedor no formato que ia.OpenAI e embedding.OpenAI pedem.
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

// Resultado recebe o status HTTP da última chamada real ao provedor: 401/403 deixam a chave "invalida", 402
// "sem_credito" (é como ia e embedding avisam a falta de crédito), 200 limpa; o resto (429, 5xx) não diz nada da chave.
func (c Chaveiro) Resultado(status int) {
	c.f.mu.Lock()
	defer c.f.mu.Unlock()
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		c.f.problema[c.p] = estadoInvalida
	case http.StatusPaymentRequired:
		c.f.problema[c.p] = estadoSemCredito
	case http.StatusOK:
		delete(c.f.problema, c.p)
	}
}

// Tem diz se há chave em uso; é o TemChaveIA da tela Agente.
func (c Chaveiro) Tem(ctx context.Context) bool { return c.Chave(ctx) != "" }

func (f *Fonte) atual(ctx context.Context) map[Provedor]emUso {
	f.mu.Lock()
	if f.cache != nil && f.agora().Before(f.validoAte) {
		defer f.mu.Unlock()
		return f.cache
	}
	geracao := f.geracao
	f.mu.Unlock()
	uso, err := f.ler(ctx)
	prazo := validade
	if err != nil {
		// Quem usa a chave não para: vale o .env, e o banco só é tentado de novo depois de um respiro.
		slog.ErrorContext(ctx, "chaves: ler do banco; vale o .env", "erro", err)
		uso, prazo = f.doEnv(), respiro
	}
	f.guardar(geracao, uso, prazo)
	return uso
}

// lerAgora ignora o cache e o renova; banco fora vira erro, para a tela não mostrar origem errada.
func (f *Fonte) lerAgora(ctx context.Context) (map[Provedor]emUso, error) {
	f.mu.Lock()
	geracao := f.geracao
	f.mu.Unlock()
	uso, err := f.ler(ctx)
	if err != nil {
		return nil, err
	}
	f.guardar(geracao, uso, validade)
	return uso, nil
}

// ler consulta o banco fora do lock; a chave que não decifra (CHAVE_CIFRA trocada) cede ao .env.
func (f *Fonte) ler(ctx context.Context) (map[Provedor]emUso, error) {
	linhas, err := f.banco.ListarChaves(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar chaves: %w", err)
	}
	uso := f.doEnv()
	for _, l := range linhas {
		p := Provedor(l.Provedor)
		if !slices.Contains(provedores, p) {
			continue // a linha antiga da Anthropic fica no banco sem uso (decisão 038)
		}
		chave, err := f.cifra.Decifrar(l.Cifrada, associado(p))
		if err != nil {
			slog.ErrorContext(ctx, "chaves: decifrar a chave da tela; vale o .env", "provedor", p, "erro", err)
			continue
		}
		uso[p] = emUso{chave: string(chave), origem: Tela, trocadaPor: l.TrocadaPor, trocadaEm: l.TrocadaEm.Time}
	}
	return uso, nil
}

// guardar só grava se nenhuma troca aconteceu durante a leitura.
func (f *Fonte) guardar(geracao int, uso map[Provedor]emUso, prazo time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if geracao == f.geracao {
		f.cache, f.validoAte = uso, f.agora().Add(prazo)
	}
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
	delete(f.problema, p)
}

func (f *Fonte) problemaDe(p Provedor) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.problema[p]
}

// associado é o dado associado fixo da cifra (decisão 013): a chave de um provedor não decifra como a do outro.
func associado(p Provedor) []byte { return []byte("plataforma:" + string(p)) }

// Getenv devolve o getenv do Google: o .env vale; vazio, vale o client id e o secret cadastrados na tela.
func (f *Fonte) Getenv(ctx context.Context, getenv func(string) string) func(string) string {
	tela := map[string]Provedor{"GOOGLE_CLIENT_ID": GoogleClientID, "GOOGLE_CLIENT_SECRET": GoogleClientSecret}
	return func(k string) string {
		if v := getenv(k); v != "" {
			return v
		}
		if p, ok := tela[k]; ok {
			return f.De(p).Chave(ctx)
		}
		return ""
	}
}
