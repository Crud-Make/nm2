package processo

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// Spec 067: o e-mail do Gmail entra no mesmo processamento do Outlook; o repetido pelos dois grava uma vez só.
func TestGmail_MesmoEmailPeloOutlookEPeloGmailGravaUmaVez(t *testing.T) {
	c := novoCenario(t, tokenValido())
	recebido := time.Now().Add(folgaDoRelogio)
	c.ms.paginas[""] = microsoft.Pagina{Proxima: "d1", Fim: true, Emails: []microsoft.Email{
		{ID: "o1", Remetente: "intimacao@tjsp.jus.br", Assunto: "Intimação " + cnjNovo, RecebidoEm: recebido},
	}}
	var vencido atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/history" && vencido.Load():
			http.NotFound(w, r)
		case r.URL.Path == "/history":
			_, _ = w.Write([]byte(`{"history":[{"messagesAdded":[{"message":{"id":"m1"}}]}],"historyId":"7"}`))
		case r.URL.Path == "/profile":
			_, _ = w.Write([]byte(`{"emailAddress":"escritorio@gmail.com","historyId":"99"}`))
		case r.URL.Path == "/messages/m1":
			corpo := base64.URLEncoding.EncodeToString([]byte("Processo " + cnjNovo))
			_, _ = w.Write([]byte(`{"id":"m1","internalDate":"` + strconv.FormatInt(recebido.Add(30*time.Second).UnixMilli(), 10) + `","payload":{"mimeType":"text/plain",
				"headers":[{"name":"From","value":"TJSP <intimacao@tjsp.jus.br>"},{"name":"Subject","value":"Intimação ` + cnjNovo + `"}],
				"body":{"data":"` + corpo + `"}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	g := gmail.Novo(gmail.Config{ClientID: "id", ClientSecret: "s", RedirectURL: "http://x"})
	g.ApontarPara(srv.URL)
	c.m.LigarGmail(g, []byte("chave"))
	tok, _ := json.Marshal(oauth2.Token{AccessToken: "a", RefreshToken: "r", Expiry: time.Now().Add(time.Hour)}) //nolint:gosec // token falso do teste
	cifrado, err := c.m.cifra.Cifrar(tok, c.tenant.Bytes[:])
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(c.pool)
	if err := q.SalvarContaGmail(t.Context(), db.SalvarContaGmailParams{TenantID: c.tenant, Endereco: "escritorio@gmail.com", TokenCifrado: cifrado, HistoryID: "5"}); err != nil {
		t.Fatal(err)
	}

	if err := c.m.LerEmails(t.Context()); err != nil {
		t.Fatal(err)
	}
	if movs := c.movimentacoes(t); len(movs) != 1 {
		t.Errorf("movimentações = %v, quero 1 (o e-mail repetido pelo Gmail não grava de novo)", movs)
	}
	if conta, _ := q.LerContaGmail(t.Context(), c.tenant); conta.HistoryID != "7" {
		t.Errorf("historyId = %q, quero 7", conta.HistoryID)
	}

	vencido.Store(true)
	if err := c.m.LerEmails(t.Context()); err != nil {
		t.Fatal(err)
	}
	if conta, _ := q.LerContaGmail(t.Context(), c.tenant); conta.HistoryID != "99" {
		t.Errorf("historyId vencido: %q, quero o atual 99 sem reler o passado", conta.HistoryID)
	}
}
