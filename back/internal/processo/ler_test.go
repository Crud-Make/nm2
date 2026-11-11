package processo

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// msFalso responde pelo cursor; cursor sem página é falha da Microsoft.
type msFalso struct {
	mu           sync.Mutex
	paginas      map[string]microsoft.Pagina
	erros        map[string]error
	renovacoes   int
	ultimoAcesso string
	ultimoDesde  time.Time
	aoRenovar    func() // simula algo acontecendo enquanto a Microsoft responde
}

func (f *msFalso) Renovar(_ context.Context, renovacao string) (microsoft.Token, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.renovacoes++
	if f.aoRenovar != nil {
		f.aoRenovar()
	}
	return microsoft.Token{Acesso: "acesso-novo", Renovacao: renovacao + "-girado", ExpiraEm: time.Now().Add(time.Hour)}, nil
}

func (f *msFalso) LerPagina(_ context.Context, acesso, cursor string, desde time.Time) (microsoft.Pagina, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ultimoAcesso, f.ultimoDesde = acesso, desde
	if err := f.erros[cursor]; err != nil {
		return microsoft.Pagina{}, err
	}
	p, ok := f.paginas[cursor]
	if !ok {
		return microsoft.Pagina{}, errors.New("graph fora do ar")
	}
	return p, nil
}

type cenario struct {
	pool   *pgxpool.Pool
	tenant pgtype.UUID
	ms     *msFalso
	m      *Modulo
}

func novoCenario(t *testing.T, tok microsoft.Token) *cenario {
	t.Helper()
	pool := testebanco.Pool(t)
	c, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	ce := &cenario{pool: pool, tenant: novoTenant(t, pool), ms: &msFalso{paginas: map[string]microsoft.Pagina{}, erros: map[string]error{}}}
	ce.m = New(pool, c, ce.ms)
	ce.m.LigarFila(filaDeTeste(t, pool))
	if err := ce.m.Conectar(t.Context(), ce.tenant, "escritorio@outlook.com", tok); err != nil {
		t.Fatal(err)
	}
	return ce
}

func tokenValido() microsoft.Token {
	return microsoft.Token{Acesso: "acesso", Renovacao: "renova", ExpiraEm: time.Now().Add(time.Hour)}
}

// folgaDoRelogio põe o e-mail do teste depois da conexão, cujo ler_desde vem do now() do Postgres: com o relógio do
// banco adiantado em relação ao do teste (Postgres remoto), time.Now() cairia antes da conexão e o e-mail seria ignorado.
const folgaDoRelogio = time.Minute

func email(id, assunto, texto string) microsoft.Email {
	return microsoft.Email{ID: id, Remetente: "intimacao@tjsp.jus.br", Assunto: assunto, Texto: texto, RecebidoEm: time.Now().Add(folgaDoRelogio)}
}

// movimentacoes devolve email → "cnj com-cliente|sem-cliente" do tenant do cenário.
func (c *cenario) movimentacoes(t *testing.T) map[string]string {
	t.Helper()
	linhas, err := c.pool.Query(t.Context(), `
		SELECT m.email_id_externo, p.numero_cnj || CASE WHEN p.contato_id IS NULL THEN ' sem-cliente' ELSE ' com-cliente' END
		FROM movimentacoes m JOIN processos p ON p.id = m.processo_id WHERE m.tenant_id = $1`, c.tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	movs := map[string]string{}
	for linhas.Next() {
		var id, valor string
		if err := linhas.Scan(&id, &valor); err != nil {
			t.Fatal(err)
		}
		movs[id] = valor
	}
	if err := linhas.Err(); err != nil {
		t.Fatal(err)
	}
	return movs
}

func (c *cenario) cursor(t *testing.T) string {
	t.Helper()
	cursor, _ := c.conta(t)
	return cursor
}

func (c *cenario) conta(t *testing.T) (cursor string, lerDesde time.Time) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `SELECT coalesce(cursor_delta, ''), ler_desde FROM contas_email WHERE tenant_id = $1`, c.tenant).Scan(&cursor, &lerDesde)
	if err != nil {
		t.Fatal(err)
	}
	return cursor, lerDesde
}

// processoComCliente cria um processo já ligado a um contato do tenant.
func (c *cenario) processoComCliente(t *testing.T, cnj string) {
	t.Helper()
	_, err := c.pool.Exec(t.Context(), `
		WITH ct AS (INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, 'whatsapp', $2) RETURNING id)
		INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por) SELECT $1, $2, id, 'equipe' FROM ct`, c.tenant, cnj)
	if err != nil {
		t.Fatal(err)
	}
}
