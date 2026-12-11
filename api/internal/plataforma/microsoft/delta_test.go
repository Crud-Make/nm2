package microsoft

import (
	"slices"
	"strings"
	"testing"
)

func TestPaginaDeLeEncaminhamentoDoGmail(t *testing.T) {
	corpo := `{"@odata.deltaLink":"x","value":[{"id":"1","from":{"emailAddress":{"address":"intimacao@tjsp.jus.br"}},
"internetMessageHeaders":[{"name":"X-Forwarded-For","value":"Advogado@gmail.com caixa@escritorio.com"},{"name":"Subject","value":"a@b"}]}]}`
	p, err := paginaDe(strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Emails[0].Encaminhou; !slices.Equal(got, []string{"Advogado@gmail.com", "caixa@escritorio.com"}) {
		t.Fatalf("encaminhou = %v", got)
	}
}
