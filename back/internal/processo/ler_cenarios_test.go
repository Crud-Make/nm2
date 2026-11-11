package processo

import (
	"maps"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
)

const (
	cnjCliente = "0001234-71.2024.8.26.0100"
	cnjNovo    = "50012341720234047100"
)

// duasPaginas: e-mail do processo com cliente, e-mail sem CNJ e, na página seguinte, um processo novo.
func duasPaginas(c *cenario) {
	c.ms.paginas[""] = microsoft.Pagina{Proxima: "p2", Emails: []microsoft.Email{
		email("m1", "Intimação no processo "+cnjCliente, "Juntada de petição"),
		email("m2", "Reunião amanhã", "sem número"),
	}}
	c.ms.paginas["p2"] = microsoft.Pagina{Proxima: "delta1", Fim: true, Emails: []microsoft.Email{
		email("m3", "Movimentação", "Processo nº "+cnjNovo+" concluso"),
	}}
}

var queroDuasPaginas = map[string]string{
	"m1": "00012347120248260100 com-cliente",
	"m3": cnjNovo + " sem-cliente",
}

func TestLer_GravaMovimentacoesEIgnoraSemCNJ(t *testing.T) {
	c := novoCenario(t, tokenValido())
	c.processoComCliente(t, "00012347120248260100")
	duasPaginas(c)
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatal(err)
	}
	if obtido := c.movimentacoes(t); !maps.Equal(obtido, queroDuasPaginas) {
		t.Errorf("movimentações = %v, quero %v", obtido, queroDuasPaginas)
	}
	if cursor := c.cursor(t); cursor != "delta1" {
		t.Errorf("cursor = %q, quero delta1", cursor)
	}

	c.ms.paginas["delta1"] = microsoft.Pagina{Proxima: "delta2", Fim: true, Emails: []microsoft.Email{email("m1", "Intimação "+cnjCliente, "")}}
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatal(err)
	}
	if obtido := c.movimentacoes(t); !maps.Equal(obtido, queroDuasPaginas) {
		t.Errorf("após reler o mesmo e-mail = %v, quero %v", obtido, queroDuasPaginas)
	}
}

func TestLer_LeiturasSimultaneasNaoDuplicam(t *testing.T) {
	c := novoCenario(t, tokenValido())
	duasPaginas(c)
	// Quem começar depois que outra leitura terminou parte do deltaLink.
	c.ms.paginas["delta1"] = microsoft.Pagina{Proxima: "delta1", Fim: true}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	quero := map[string]string{"m1": "00012347120248260100 sem-cliente", "m3": cnjNovo + " sem-cliente"}
	if obtido := c.movimentacoes(t); !maps.Equal(obtido, quero) {
		t.Errorf("movimentações = %v, quero %v", obtido, quero)
	}
}

func TestLer_FalhaDaMicrosoftContinuaDeOndeParou(t *testing.T) {
	c := novoCenario(t, tokenValido())
	duasPaginas(c)
	segunda := c.ms.paginas["p2"]
	delete(c.ms.paginas, "p2")
	if err := c.m.lerConta(t.Context(), c.tenant); err == nil {
		t.Fatal("lerConta com o Graph fora do ar = nil, quero erro")
	}
	if cursor := c.cursor(t); cursor != "p2" {
		t.Fatalf("cursor após falha = %q, quero p2 (a primeira página já gravada)", cursor)
	}
	c.ms.paginas["p2"] = segunda
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatal(err)
	}
	if obtido := c.movimentacoes(t); len(obtido) != 2 {
		t.Errorf("movimentações após voltar = %v, quero m1 e m3", obtido)
	}
}

func TestLer_TokenVencidoRenovaEGravaCifrado(t *testing.T) {
	c := novoCenario(t, microsoft.Token{Acesso: "velho", Renovacao: "renova", ExpiraEm: time.Now().Add(-time.Minute)})
	c.ms.paginas[""] = microsoft.Pagina{Proxima: "delta1", Fim: true}
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatal(err)
	}
	if c.ms.renovacoes != 1 || c.ms.ultimoAcesso != "acesso-novo" {
		t.Fatalf("renovações = %d, acesso usado = %q", c.ms.renovacoes, c.ms.ultimoAcesso)
	}
	var cifrado []byte
	if err := c.pool.QueryRow(t.Context(), `SELECT token_cifrado FROM contas_email WHERE tenant_id = $1`, c.tenant).Scan(&cifrado); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cifrado), "renova-girado") {
		t.Fatal("token gravado em claro")
	}
	tok, err := c.m.lerToken(c.tenant, cifrado)
	if err != nil || tok.Renovacao != "renova-girado" {
		t.Fatalf("token gravado = %+v, %v; quero o refresh token girado", tok, err)
	}
	if cursor := c.cursor(t); cursor != "delta1" {
		t.Errorf("cursor = %q, quero delta1", cursor)
	}
}

func TestLer_EscritorioANaoTocaNoB(t *testing.T) {
	a, b := novoCenario(t, tokenValido()), novoCenario(t, tokenValido())
	b.processoComCliente(t, "00012347120248260100")
	duasPaginas(a)
	if err := a.m.lerConta(t.Context(), a.tenant); err != nil {
		t.Fatal(err)
	}
	if obtido := b.movimentacoes(t); len(obtido) != 0 {
		t.Errorf("a leitura do A gravou no B: %v", obtido)
	}
	if obtido := a.movimentacoes(t)["m1"]; obtido != "00012347120248260100 sem-cliente" {
		t.Errorf("A ligou ao cliente do B: %q", obtido)
	}
	if cursor := b.cursor(t); cursor != "" {
		t.Errorf("cursor do B = %q, quero vazio", cursor)
	}
}

// Spec 026, cenário 24: cada e-mail que vira movimentação põe o Leitor na fila na mesma transação; reler não duplica.
func TestLer_EmailNovoEnfileiraOLeitor(t *testing.T) {
	c := novoCenario(t, tokenValido())
	duasPaginas(c)
	for range 2 {
		if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
			t.Fatal(err)
		}
		c.ms.paginas["delta1"] = microsoft.Pagina{Proxima: "delta1", Fim: true, Emails: []microsoft.Email{email("m1", "Intimação "+cnjCliente, "")}}
	}
	var n int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'movimentacao.ler' AND args->>'tenant_id' = $1`,
		c.tenant.String()).Scan(&n)
	if err != nil || n != 2 {
		t.Errorf("jobs movimentacao.ler = %d (%v), quero 2 (m1 e m3)", n, err)
	}
}
