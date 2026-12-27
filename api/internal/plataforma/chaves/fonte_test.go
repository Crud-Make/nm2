package chaves

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
)

const (
	chaveTela    = "chave-da-tela-0123456789-ABCD"
	chaveEnv     = "chave-do-env-0123456789-WXYZ"
	chaveMinutas = "chave-minutas-env-0123456789"
)

// bancoFalso guarda as linhas em memória e conta as leituras, para o teste ver o cache.
type bancoFalso struct {
	linhas   map[string]db.ChavesPlataforma
	leituras int
	gravadas int
	falha    error
}

func novoBanco() *bancoFalso { return &bancoFalso{linhas: map[string]db.ChavesPlataforma{}} }

func (b *bancoFalso) ListarChaves(context.Context) ([]db.ChavesPlataforma, error) {
	b.leituras++
	var r []db.ChavesPlataforma
	for _, l := range b.linhas {
		r = append(r, l)
	}
	return r, b.falha
}

func (b *bancoFalso) GravarChave(_ context.Context, a db.GravarChaveParams) error {
	b.gravadas++
	b.linhas[a.Provedor] = db.ChavesPlataforma{Provedor: a.Provedor, Cifrada: a.Cifrada,
		TrocadaPor: a.TrocadaPor, TrocadaEm: pgtype.Timestamptz{Time: time.Now(), Valid: true}}
	return nil
}

func (b *bancoFalso) RemoverChave(_ context.Context, p string) (int64, error) {
	_, havia := b.linhas[p]
	delete(b.linhas, p)
	if havia {
		return 1, nil
	}
	return 0, nil
}

func novaCifra(t *testing.T) *cifra.Cifra {
	t.Helper()
	c, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func gravada(t *testing.T, c *cifra.Cifra, p Provedor, chave string) db.ChavesPlataforma {
	t.Helper()
	cifrada, err := c.Cifrar([]byte(chave), associado(p))
	if err != nil {
		t.Fatal(err)
	}
	return db.ChavesPlataforma{Provedor: string(p), Cifrada: cifrada, TrocadaPor: "dono@x.com"}
}

func TestFonte_Precedencia(t *testing.T) {
	c := novaCifra(t)
	b := novoBanco()
	b.linhas["openai"] = gravada(t, c, OpenAI, chaveTela)
	f := novaFonte(b, c, map[Provedor]string{OpenAI: chaveEnv, MinutoNM: chaveMinutas})
	if got := f.De(OpenAI).Chave(t.Context()); got != chaveTela {
		t.Errorf("com tela e .env, chave = %q, quero a da tela", got)
	}
	if got := f.De(MinutoNM).Chave(t.Context()); got != chaveMinutas {
		t.Errorf("sem linha na tabela, chave = %q, quero a do .env", got)
	}
}

func TestFonte_DecifrarFalhaValeEnv(t *testing.T) {
	c := novaCifra(t)
	// Cifrada com o dado associado do outro provedor: não decifra, como uma CHAVE_CIFRA trocada.
	l := gravada(t, c, MinutoNM, chaveTela)
	l.Provedor = string(OpenAI)
	b := novoBanco()
	b.linhas["openai"] = l
	f := novaFonte(b, c, map[Provedor]string{OpenAI: chaveEnv})
	if got := f.De(OpenAI).Chave(t.Context()); got != chaveEnv {
		t.Errorf("decifrar falhou, chave = %q, quero a do .env", got)
	}
}

func TestFonte_BancoForaValeEnvPorUmRespiro(t *testing.T) {
	b := novoBanco()
	b.falha = errors.New("conexão recusada")
	f := novaFonte(b, novaCifra(t), map[Provedor]string{OpenAI: chaveEnv})
	agora := time.Now()
	f.agora = func() time.Time { return agora }
	for range 2 {
		if got := f.De(OpenAI).Chave(t.Context()); got != chaveEnv {
			t.Errorf("banco fora, chave = %q, quero a do .env", got)
		}
	}
	if b.leituras != 1 {
		t.Errorf("leituras = %d, quero 1: com o banco fora, o .env vale por um respiro", b.leituras)
	}
	agora = agora.Add(respiro)
	f.De(OpenAI).Chave(t.Context())
	if b.leituras != 2 {
		t.Errorf("depois do respiro, leituras = %d, quero 2", b.leituras)
	}
	m := &Modulo{fonte: f}
	if _, err := m.Listar(t.Context()); err == nil {
		t.Error("tela com o banco fora = nil, quero erro (503), não a origem do .env")
	}
}

func listar(t *testing.T, m *Modulo) []Estado {
	t.Helper()
	itens, err := m.Listar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return itens
}

func TestFonte_CacheDe60s(t *testing.T) {
	b := novoBanco()
	f := novaFonte(b, novaCifra(t), nil)
	agora := time.Now()
	f.agora = func() time.Time { return agora }
	f.De(OpenAI).Chave(t.Context())
	f.De(MinutoNM).Chave(t.Context())
	if b.leituras != 1 {
		t.Errorf("dentro de 60 s, leituras = %d, quero 1", b.leituras)
	}
	agora = agora.Add(validade)
	f.De(OpenAI).Chave(t.Context())
	if b.leituras != 2 {
		t.Errorf("depois de 60 s, leituras = %d, quero 2", b.leituras)
	}
}

func TestFonte_MarcarRecusadaViraInvalida(t *testing.T) {
	m := &Modulo{fonte: novaFonte(novoBanco(), novaCifra(t), map[Provedor]string{OpenAI: chaveEnv})}
	m.fonte.De(OpenAI).Resultado(http.StatusUnauthorized)
	m.fonte.De(OpenAI).Resultado(http.StatusInternalServerError) // 5xx não diz nada da chave
	if e := listar(t, m)[0]; e.Estado != "invalida" || e.Origem != Env || e.Final != "WXYZ" {
		t.Errorf("depois de 401, estado = %+v, quero invalida, env, WXYZ", e)
	}
	m.fonte.De(OpenAI).Resultado(http.StatusOK)
	if e := listar(t, m)[0]; e.Estado != "configurada" {
		t.Errorf("depois de 200, estado = %q, quero configurada", e.Estado)
	}
	m.fonte.De(OpenAI).Resultado(http.StatusPaymentRequired)
	m.fonte.De(OpenAI).Resultado(http.StatusTooManyRequests) // 429 de ritmo não limpa nem muda
	if e := listar(t, m)[0]; e.Estado != "sem_credito" || e.Final != "WXYZ" {
		t.Errorf("depois de 402, estado = %+v, quero sem_credito, WXYZ", e)
	}
	m.fonte.De(OpenAI).Resultado(http.StatusOK)
	if e := listar(t, m)[0]; e.Estado != "configurada" {
		t.Errorf("200 depois de 402, estado = %q, quero configurada", e.Estado)
	}
	m.fonte.De(OpenAI).Resultado(http.StatusTooManyRequests)
	if e := listar(t, m)[0]; e.Estado != "configurada" {
		t.Errorf("429 de ritmo, estado = %q, quero configurada", e.Estado)
	}
	if e := listar(t, m)[1]; e.Estado != "faltando" || e.Origem != Nenhuma || e.Final != "" {
		t.Errorf("sem chave, estado = %+v, quero faltando, nenhuma, sem final", e)
	}
}
