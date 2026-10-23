package processo

import (
	"maps"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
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

func TestLer_CursorVencidoRecomecaDeAgora(t *testing.T) {
	c := novoCenario(t, tokenValido())
	c.ms.paginas[""] = microsoft.Pagina{Proxima: "delta1", Fim: true}
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatal(err)
	}
	_, conectadoEm := c.conta(t)
	c.ms.erros["delta1"] = microsoft.ErrCursorVencido
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatalf("cursor vencido devia recomeçar sem erro: %v", err)
	}
	cursor, recomecoEm := c.conta(t)
	if cursor != "" || !recomecoEm.After(conectadoEm) {
		t.Fatalf("após cursor vencido: cursor %q, ler_desde %v; quero vazio e depois de %v", cursor, recomecoEm, conectadoEm)
	}

	durante := email("durante", "Intimação "+cnjCliente, "")
	durante.RecebidoEm = recomecoEm.Add(-time.Second)
	c.ms.paginas[""] = microsoft.Pagina{Proxima: "delta2", Fim: true, Emails: []microsoft.Email{durante, email("depois", "Processo "+cnjNovo, "")}}
	if err := c.m.lerConta(t.Context(), c.tenant); err != nil {
		t.Fatal(err)
	}
	quero := map[string]string{"depois": cnjNovo + " sem-cliente"}
	if obtido := c.movimentacoes(t); !maps.Equal(obtido, quero) {
		t.Errorf("movimentações = %v, quero %v", obtido, quero)
	}
	if cursor := c.cursor(t); cursor != "delta2" {
		t.Errorf("cursor = %q, quero delta2", cursor)
	}
}
