package whatsapp

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 018, cenário 10: o "digitando" oficial (typing-indicators) vai pelo número do escritório ao wamid recebido.

func TestDigitando_MarcaLidaEMostraDigitandoPeloWamid(t *testing.T) {
	var caminho, auth string
	var corpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caminho, auth = r.URL.Path, r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
			t.Errorf("corpo não é JSON: %v", err)
		}
		_, _ = io.WriteString(w, `{"success":true}`)
	}))
	t.Cleanup(srv.Close)
	pool := testebanco.Pool(t)
	e := NovoEnvio(pool, novaCifra(t), srv.Client(), srv.URL)
	esc := novoEscritorio(t, pool, e, true)
	if err := e.Digitando(t.Context(), esc.tenant, pgtype.UUID{}, "wamid.recebida"); err != nil {
		t.Fatalf("Digitando: %v", err)
	}
	if caminho != "/"+esc.numero+"/messages" || auth != "Bearer "+esc.token {
		t.Errorf("chamada a %s com %q", caminho, auth)
	}
	for c, quer := range map[string]any{
		"messaging_product": "whatsapp", "status": "read", "message_id": "wamid.recebida", "typing_indicator.type": "text",
	} {
		if got := campo(t, corpo, c); got != quer {
			t.Errorf("%s = %v, queria %v", c, got, quer)
		}
	}
}

func TestDigitando_RecusaDaMetaViraErro(t *testing.T) {
	e, m, pool := novoEnvio(t)
	esc := novoEscritorio(t, pool, e, true)
	m.falhar(`{"error":{"code":100,"message":"Invalid parameter"}}`)
	if err := e.Digitando(t.Context(), esc.tenant, pgtype.UUID{}, "wamid.x"); err == nil {
		t.Fatal("recusa da Meta passou sem erro")
	}
}

func TestDigitando_OutroEscritorioNaoUsaOTokenDoPrimeiro(t *testing.T) {
	e, m, pool := novoEnvio(t)
	novoEscritorio(t, pool, e, true)
	outro := novoEscritorio(t, pool, e, false)
	if err := e.Digitando(t.Context(), outro.tenant, pgtype.UUID{}, "wamid.x"); err == nil {
		t.Fatal("escritório sem token mostrou digitando")
	}
	if n := len(m.recebidos()); n != 0 {
		t.Errorf("%d chamadas à Meta sem token, queria 0", n)
	}
}
