package gmail

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"testing"
)

func TestMensagemBaixaAnexosEListaAntigos(t *testing.T) {
	b64 := base64.URLEncoding.EncodeToString
	cx := caixaFalsa(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/messages/m1":
			_, _ = fmt.Fprintf(w, `{"id":"m1","payload":{"mimeType":"multipart/mixed","parts":[
				{"mimeType":"text/plain","body":{"data":%q}},
				{"mimeType":"application/pdf","filename":"peticao.pdf","body":{"attachmentId":"a1","size":3}},
				{"mimeType":"text/plain","filename":"nota.txt","body":{"data":%q,"size":2}}]}}`, b64([]byte("oi")), b64([]byte("ok")))
		case "/messages/m1/attachments/a1":
			_, _ = fmt.Fprintf(w, `{"data":%q}`, b64([]byte("PDF")))
		case "/messages":
			if r.URL.Query().Get("q") != "(category:primary OR from:jus.br) newer_than:90d" || r.URL.Query().Get("labelIds") != "INBOX" {
				t.Errorf("query = %v", r.URL.Query())
			}
			_, _ = w.Write([]byte(`{"messages":[{"id":"m1"}],"nextPageToken":"p2"}`))
		default:
			http.NotFound(w, r)
		}
	})
	e, err := cx.Mensagem(t.Context(), "m1")
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Anexos) != 2 || e.Anexos[0].Nome != "peticao.pdf" || string(e.Anexos[0].Dados) != "PDF" || string(e.Anexos[1].Dados) != "ok" {
		t.Fatalf("anexos = %+v", e.Anexos)
	}
	ids, prox, err := cx.Antigos(t.Context(), "")
	if err != nil || len(ids) != 1 || prox != "p2" {
		t.Fatalf("antigos = %v %q %v", ids, prox, err)
	}
}
