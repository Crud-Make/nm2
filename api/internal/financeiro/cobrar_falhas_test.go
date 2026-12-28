package financeiro

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 038-D, cenários de falha do envio: parcela fora de aberto, cliente sem conversa, corpo inválido, repetição.

func TestCobrarParcelaNaoAberta409(t *testing.T) {
	m := novaMesa(t)
	p := m.parcelaComConversa(t, "a")
	m.inserir(t, `UPDATE parcelas_honorario SET situacao = 'cancelada' WHERE id = $1 RETURNING id`, p)
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/cobrar", corpoCobrar); st != http.StatusConflict || len(m.carteiro.pedidos) != 0 {
		t.Fatalf("cobrar cancelada = %d, pedidos %d; quero 409 sem envio", st, len(m.carteiro.pedidos))
	}
}

func TestCobrarSemConversa422(t *testing.T) {
	m := novaMesa(t)
	p := parcelas(m.novo(t, "a", parcelado))[0]["id"].(string)
	st, d := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/cobrar", corpoCobrar)
	if st != http.StatusUnprocessableEntity || d["title"] != "Este cliente ainda não tem conversa pelo WhatsApp." || len(m.carteiro.pedidos) != 0 {
		t.Fatalf("sem conversa = %d %v", st, d)
	}
}

func TestCobrarCorpoInvalido400(t *testing.T) {
	m := novaMesa(t)
	p := m.parcelaComConversa(t, "a")
	for nome, corpo := range map[string]string{
		"texto vazio":  `{"texto":"  ","chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10"}`,
		"texto longo":  `{"texto":"` + strings.Repeat("a", 4097) + `","chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10"}`,
		"sem chave":    `{"texto":"Olá"}`,
		"campo a mais": `{"texto":"Olá","chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10","x":1}`,
	} {
		if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/cobrar", corpo); st != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", nome, st)
		}
	}
	if len(m.carteiro.pedidos) != 0 {
		t.Fatal("corpo inválido chegou ao envio")
	}
}

// A repetição leva a mesma chave ao envio; quem descarta a segunda é o envio da conversa (idempotência pela chave).
func TestCobrarRepetidoMesmaChave(t *testing.T) {
	m := novaMesa(t)
	p := m.parcelaComConversa(t, "a")
	for range 2 {
		if st, d := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/cobrar", corpoCobrar); st != http.StatusOK {
			t.Fatalf("cobrar = %d %v", st, d)
		}
	}
	if len(m.carteiro.pedidos) != 2 || m.carteiro.pedidos[0].Chave != m.carteiro.pedidos[1].Chave {
		t.Fatalf("chaves diferentes na repetição: %v", m.carteiro.pedidos)
	}
}

// Contato com dois números do escritório: a cobrança vai pela conversa de mensagem mais recente.
func TestCobrarEscolheConversaMaisRecente(t *testing.T) {
	m := novaMesa(t)
	p := m.parcelaComConversa(t, "a")
	canal := m.inserir(t, `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		VALUES ($1, 'waba-2', 'pn-2-' || uuidv7(), sha256(uuidv7()::text::bytea), sha256(uuidv7()::text::bytea)) RETURNING id`, m.tenant["a"])
	nova := m.inserir(t, `INSERT INTO conversas (tenant_id, contato_id, canal, canal_whatsapp_id, ultima_mensagem_em)
		VALUES ($1, $2, 'whatsapp', $3, now() + interval '1 hour') RETURNING id`, m.tenant["a"], m.contato["a"], canal)
	if st, d := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/cobrar", corpoCobrar); st != http.StatusOK {
		t.Fatalf("cobrar = %d %v", st, d)
	}
	if got := m.carteiro.pedidos[0].ConversaID; got != (pgtype.UUID(nova)) {
		t.Fatalf("conversa = %v, quero a mais recente %v", got, nova)
	}
}
