package processo

import (
	"maps"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
)

func TestLer_PrimeiraLeituraIgnoraEmailAnteriorAConexao(t *testing.T) {
	c := novoCenario(t, tokenValido())
	antigo := email("antigo", "Intimação "+cnjCliente, "")
	antigo.RecebidoEm = time.Now().Add(-24 * time.Hour)
	c.ms.paginas[""] = microsoft.Pagina{Proxima: "delta1", Fim: true, Emails: []microsoft.Email{antigo, email("novo", "Processo "+cnjNovo, "")}}
	_, conectadoEm := c.conta(t)
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatal(err)
	}
	quero := map[string]string{"novo": cnjNovo + " sem-cliente"}
	if obtido := c.movimentacoes(t); !maps.Equal(obtido, quero) {
		t.Errorf("movimentações = %v, quero só o e-mail posterior à conexão %v", obtido, quero)
	}
	if !c.ms.ultimoDesde.Equal(conectadoEm) {
		t.Errorf("delta inicial pedido desde %v, quero o instante da conexão %v", c.ms.ultimoDesde, conectadoEm)
	}
	if cursor := c.cursor(t); cursor != "delta1" {
		t.Errorf("cursor = %q, quero delta1", cursor)
	}
}

func TestLer_CursorVencidoRecomecaDaUltimaLeitura(t *testing.T) {
	c := novoCenario(t, tokenValido())
	c.ms.paginas[""] = microsoft.Pagina{Proxima: "delta1", Fim: true}
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatal(err)
	}
	var lidoEm time.Time
	if err := c.pool.QueryRow(t.Context(), `SELECT lido_em FROM contas_email WHERE tenant_id = $1`, c.tenant).Scan(&lidoEm); err != nil {
		t.Fatal(err)
	}
	c.ms.erros["delta1"] = microsoft.ErrCursorVencido
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatalf("cursor vencido devia recomeçar sem erro: %v", err)
	}
	cursor, lerDesde := c.conta(t)
	recomeco := lidoEm.Add(-5 * time.Minute) // folga para relógio e e-mail chegado durante a última leitura
	if cursor != "" || !lerDesde.Equal(recomeco) {
		t.Fatalf("após cursor vencido: cursor %q, ler_desde %v; quero vazio e %v", cursor, lerDesde, recomeco)
	}

	antes := email("antes", "Intimação "+cnjCliente, "")
	antes.RecebidoEm = recomeco.Add(-time.Second)
	c.ms.paginas[""] = microsoft.Pagina{Proxima: "delta2", Fim: true, Emails: []microsoft.Email{antes, email("durante", "Processo "+cnjNovo, "")}}
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatal(err)
	}
	quero := map[string]string{"durante": cnjNovo + " sem-cliente"}
	if obtido := c.movimentacoes(t); !maps.Equal(obtido, quero) {
		t.Errorf("movimentações = %v, quero só o e-mail chegado depois do recomeço %v", obtido, quero)
	}
	if cursor := c.cursor(t); cursor != "delta2" {
		t.Errorf("cursor = %q, quero delta2", cursor)
	}
}

func TestLer_RenovacaoNaoDesfazReconexao(t *testing.T) {
	c := novoCenario(t, microsoft.Token{Acesso: "velho", Renovacao: "renova", ExpiraEm: time.Now().Add(-time.Minute)})
	outra := microsoft.Token{Acesso: "da-outra", Renovacao: "da-outra", ExpiraEm: time.Now().Add(time.Hour)}
	c.ms.aoRenovar = func() {
		if err := c.m.Conectar(t.Context(), c.tenant, "outra@outlook.com", outra); err != nil {
			t.Error(err)
		}
	}
	if err := c.m.lerConta(t.Context(), c.tenant); err == nil {
		t.Fatal("lerConta com a caixa reconectada no meio = nil, quero erro")
	}
	var endereco string
	var cifrado []byte
	if err := c.pool.QueryRow(t.Context(), `SELECT endereco, token_cifrado FROM contas_email WHERE tenant_id = $1`, c.tenant).Scan(&endereco, &cifrado); err != nil {
		t.Fatal(err)
	}
	tok, err := c.m.lerToken(c.tenant, cifrado)
	if err != nil || endereco != "outra@outlook.com" || tok.Renovacao != "da-outra" {
		t.Errorf("conta = %q, token %+v, %v; quero a reconexão intacta", endereco, tok, err)
	}
}
