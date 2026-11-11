package financeiro

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Spec 038-D pelas rotas: prévia, envio, opt-out, template ausente, 401 e tenant.

// carteiroFalso faz o papel da Meta: guarda o que foi pedido e devolve erro, se houver.
type carteiroFalso struct {
	pedidos []PedidoCobranca
	erro    error
}

func (c *carteiroFalso) Cobrar(_ context.Context, p PedidoCobranca) error {
	if c.erro != nil {
		return c.erro
	}
	c.pedidos = append(c.pedidos, p)
	return nil
}

const corpoCobrar = `{"texto":"Olá, Maria!","chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10"}`

// parcelaComConversa cria o honorário parcelado e a conversa do WhatsApp do contato; devolve a 1ª parcela.
func (m mesa) parcelaComConversa(t *testing.T, escritorio string) string {
	t.Helper()
	d := m.novo(t, escritorio, parcelado)
	m.inserir(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) VALUES ($1, $2, 'whatsapp', now()) RETURNING id`,
		m.tenant[escritorio], m.contato[escritorio])
	return parcelas(d)[0]["id"].(string)
}

func TestMontarCobranca(t *testing.T) {
	hoje := time.Date(2026, 9, 14, 0, 0, 0, 0, time.UTC)
	chave, tipo := "12.345.678/0001-90", "CNPJ"
	d := DadosCobranca{ClienteNome: "  maria souza", Numero: 2, Total: 5, ValorCentavos: 123456,
		Vencimento: hoje.AddDate(0, 0, 1), Config: ConfigFinanceiro{PixChave: &chave, PixTipo: &tipo}}
	texto := MontarCobranca(d, hoje)
	for _, quer := range []string{"Olá, Maria!", "parcela 2 de 5", "*R$ 1.234,56*", "vence amanhã (15/09)", "do escritório.", "Chave (CNPJ): *12.345.678/0001-90*"} {
		if !strings.Contains(texto, quer) {
			t.Errorf("texto sem %q:\n%s", quer, texto)
		}
	}
	if strings.Contains(texto, "Banco:") || strings.Contains(texto, "Favorecido:") || strings.Contains(texto, "{") {
		t.Errorf("linha sem dado devia sair inteira:\n%s", texto)
	}
	d.Total, d.Vencimento = 1, hoje.AddDate(0, 0, -4)
	if texto := MontarCobranca(d, hoje); !strings.Contains(texto, "parcela única") || !strings.Contains(texto, "venceu em 10/09 e segue em aberto") {
		t.Errorf("única vencida:\n%s", texto)
	}
}

func TestCobranca_401(t *testing.T) {
	m := novaMesa(t)
	for _, r := range [][2]string{{http.MethodGet, "/v1/parcelas/x/cobranca"}, {http.MethodPost, "/v1/parcelas/x/cobrar"}} {
		if st, _ := m.pedir(t, "", r[0], r[1], corpoCobrar); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

func TestCobrar_EnviaEGravaCobradoEm(t *testing.T) {
	m := novaMesa(t)
	p := m.parcelaComConversa(t, "a")
	st, d := m.pedir(t, "a", http.MethodGet, "/v1/parcelas/"+p+"/cobranca", "")
	if st != http.StatusOK || !strings.Contains(d["texto"].(string), "Olá, Maria!") || d["pixCadastrado"] != false {
		t.Fatalf("prévia = %d %v", st, d)
	}
	st, d = m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/cobrar", corpoCobrar)
	if st != http.StatusOK || d["cobradoEm"] == nil || len(m.carteiro.pedidos) != 1 || m.carteiro.pedidos[0].Texto != "Olá, Maria!" {
		t.Fatalf("cobrar = %d %v, pedidos %v", st, d, m.carteiro.pedidos)
	}
}

func TestCobrarContatoBloqueado(t *testing.T) {
	m := novaMesa(t)
	p := m.parcelaComConversa(t, "a")
	m.inserir(t, `UPDATE contatos SET bloqueado_em = now(), bloqueio_motivo = 'pediu' WHERE id = $1 RETURNING id`, m.contato["a"])
	st, d := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/cobrar", corpoCobrar)
	if st != http.StatusUnprocessableEntity || d["title"] != "Este contato pediu para não receber mensagens." || len(m.carteiro.pedidos) != 0 {
		t.Fatalf("cobrar bloqueado = %d %v", st, d)
	}
	var cobrado *time.Time
	if err := m.pool.QueryRow(t.Context(), `SELECT cobrado_em FROM parcelas_honorario WHERE id = $1`, p).Scan(&cobrado); err != nil || cobrado != nil {
		t.Fatalf("cobrado_em mudou: %v %v", cobrado, err)
	}
}

func TestCobrarSemTemplate422(t *testing.T) {
	m := novaMesa(t)
	p := m.parcelaComConversa(t, "a")
	m.carteiro.erro = ErrSemTemplate
	st, d := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/cobrar", corpoCobrar)
	if st != http.StatusUnprocessableEntity || d["title"] != "O modelo de lembrete de pagamento ainda não foi aprovado pela Meta." {
		t.Fatalf("sem template = %d %v", st, d)
	}
	m.carteiro.erro = ErrMetaRecusou
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/cobrar", corpoCobrar); st != http.StatusBadGateway {
		t.Fatalf("Meta recusou = %d, quero 502", st)
	}
}

func TestCobranca_OutroEscritorio404(t *testing.T) {
	m := novaMesa(t)
	p := m.parcelaComConversa(t, "b")
	for _, r := range [][2]string{{http.MethodGet, "/v1/parcelas/" + p + "/cobranca"}, {http.MethodPost, "/v1/parcelas/" + p + "/cobrar"}} {
		if st, _ := m.pedir(t, "a", r[0], r[1], corpoCobrar); st != http.StatusNotFound {
			t.Errorf("%s do B = %d, quero 404", r[0], st)
		}
	}
	if len(m.carteiro.pedidos) != 0 {
		t.Fatal("cobrou parcela de outro escritório")
	}
}
