package gmail

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestBuscar_DizSeTemMais(t *testing.T) {
	for lista, quer := range map[string]bool{`{"messages":[{"id":"m1"}],"nextPageToken":"p2"}`: true, `{"messages":[{"id":"m1"}]}`: false} {
		cx := caixaFalsa(t, func(w http.ResponseWriter, r *http.Request) {
			corpo := `{"snippet":"oi"}`
			if strings.HasSuffix(r.URL.Path, "/messages") {
				corpo = lista
			}
			_, _ = io.WriteString(w, corpo)
		})
		if rs, temMais, err := cx.Buscar(t.Context(), "is:unread", 1); err != nil || len(rs) != 1 || temMais != quer {
			t.Errorf("%s: %+v, temMais %v, %v", lista, rs, temMais, err)
		}
	}
}
