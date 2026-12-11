package minutas

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestFiltroPNCP(t *testing.T) {
	hoje := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	casos := map[string]struct {
		q  url.Values
		ok bool
	}{
		"cnpj com pontuação":   {url.Values{"cnpj": {"00.394.460/0001-41"}}, true},
		"sem cnpj":             {url.Values{}, false},
		"período acima do ano": {url.Values{"cnpj": {"00394460000141"}, "dataInicial": {"2024-01-01"}}, false},
		"datas invertidas":     {url.Values{"cnpj": {"00394460000141"}, "dataInicial": {"2026-12-01"}, "dataFinal": {"2026-11-01"}}, false},
	}
	for nome, c := range casos {
		_, err := validarFiltroPNCP(c.q, hoje)
		if (err == nil) != c.ok {
			t.Errorf("%s: err = %v", nome, err)
		}
	}
}

func TestBuscarContratosPNCP(t *testing.T) {
	var pedido url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedido = r.URL.Query()
		_, _ = w.Write([]byte(`{"data":[{"numeroControlePNCP":"1-2-3/2026","anoContrato":2026,"sequencialContrato":3,
			"objetoContrato":"Fornecimento de MERENDA escolar","orgaoEntidade":{"cnpj":"00394460000141","razaoSocial":"Prefeitura"},
			"nomeRazaoSocialFornecedor":"ACME","valorGlobal":1000.5},{"objetoContrato":"Obra de ponte"}]}`))
	}))
	defer srv.Close()
	pncpBase = srv.URL
	f := FiltroPNCP{CNPJ: "00394460000141", Objeto: "merenda", Inicio: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Fim: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)}
	got, err := BuscarContratosPNCP(context.Background(), f)
	if err != nil || len(got) != 1 || got[0].URL != "https://pncp.gov.br/app/contratos/00394460000141/2026/3" {
		t.Fatalf("got %+v, err %v", got, err)
	}
	if pedido.Get("dataInicial") != "20260101" || pedido.Get("cnpjOrgao") != "00394460000141" {
		t.Errorf("query = %v", pedido)
	}
	srv.Close()
	var fora ErrIAFora
	if _, err := BuscarContratosPNCP(context.Background(), f); !errors.As(err, &fora) {
		t.Errorf("fora do ar: err = %v", err)
	}
}
