package financeiro

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Spec 038-B pelas rotas: os números, cancelada fora, variação, agenda, série, recebíveis, PDF, 401 e tenant.

// honorarioCom grava um honorário no escritório com as parcelas (valor, vencimento, situação, pago_em em SP ou "").
func (m mesa) honorarioCom(t *testing.T, escritorio, situacao string, parcelas ...[4]any) {
	t.Helper()
	h := m.inserir(t, `INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma, situacao)
		VALUES ($1, $2, 'Ação previdenciária', 1, 'parcelado', $3) RETURNING id`, m.tenant[escritorio], m.contato[escritorio], situacao)
	for i, p := range parcelas {
		m.inserir(t, `INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento, situacao, pago_em)
			VALUES ($1, $2, $3, $4, $5::date, $6, nullif($7, '')::timestamp AT TIME ZONE 'America/Sao_Paulo') RETURNING id`,
			m.tenant[escritorio], h, i+1, p[0], p[1], p[2], p[3])
	}
}

func painelDeOutubro(t *testing.T) mesa {
	t.Helper()
	m := novaMesa(t)
	daqui3 := hojeSP(time.Now()).AddDate(0, 0, 3).Format(time.DateOnly)
	m.honorarioCom(t, "a", "ativo",
		[4]any{100000, "2026-09-10", "paga", "2026-09-12 12:00"},
		[4]any{150000, "2026-10-05", "paga", "2026-10-31 23:30"}, // 23:30 em SP ainda é outubro
		[4]any{50000, "2026-10-20", "aberta", ""},
		[4]any{70000, "2026-10-21", "cancelada", ""},
		[4]any{20000, daqui3, "aberta", ""})
	m.honorarioCom(t, "a", "cancelado", [4]any{999, "2026-10-06", "paga", "2026-10-06 10:00"})
	m.honorarioCom(t, "b", "ativo", [4]any{777, "2026-10-05", "paga", "2026-10-05 10:00"})
	return m
}

func TestPainel_NumerosAgendaESerie(t *testing.T) {
	m := painelDeOutubro(t)
	st, d := m.pedir(t, "a", http.MethodGet, "/v1/financeiro/painel?periodo=mensal&inicio=2026-10-15", "")
	if st != http.StatusOK {
		t.Fatalf("painel = %d %v", st, d)
	}
	quero := map[string]any{"inicio": "2026-10-01", "fim": "2026-10-31", "recebidoCentavos": float64(150000),
		"previstoCentavos": float64(200000), "variacaoPercentual": float64(50), "proximosSeteDiasCentavos": float64(20000),
		"atrasadoCentavos": float64(50000), "atrasadoClientes": float64(1)}
	for k, v := range quero {
		if d[k] != v {
			t.Errorf("%s = %v, quero %v", k, d[k], v)
		}
	}
	agenda := d["agenda"].([]any)
	if len(agenda) != 2 {
		t.Fatalf("agenda = %v", agenda)
	}
	dia5, dia20 := agenda[0].(map[string]any), agenda[1].(map[string]any)
	if dia5["quitado"] != true || dia20["atrasado"] != true || dia20["abertoCentavos"] != float64(50000) {
		t.Errorf("agenda = %v", agenda)
	}
	serie := d["serie"].([]any)
	ultimo := serie[len(serie)-1].(map[string]any)
	if len(serie) != periodosDaSerie || ultimo["entrouCentavos"] != d["recebidoCentavos"] || ultimo["previstoCentavos"] != d["previstoCentavos"] {
		t.Errorf("série diverge do cartão: %v", serie)
	}
}

func TestPainel_SemanalEInvalido(t *testing.T) {
	m := painelDeOutubro(t)
	st, d := m.pedir(t, "a", http.MethodGet, "/v1/financeiro/painel?periodo=semanal&inicio=2026-10-07", "")
	if st != http.StatusOK || d["inicio"] != "2026-10-05" || d["recebidoCentavos"] != float64(0) || d["variacaoPercentual"] != nil {
		t.Errorf("semanal = %d %v", st, d)
	}
	for _, q := range []string{"periodo=anual", "inicio=ontem"} {
		if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/financeiro/painel?"+q, ""); st != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", q, st)
		}
	}
}

func TestRecebiveis_ListaEFiltros(t *testing.T) {
	m := painelDeOutubro(t)
	st, d := m.pedir(t, "a", http.MethodGet, "/v1/parcelas?venceDe=2026-10-01&venceAte=2026-10-31", "")
	if st != http.StatusOK || d["total"] != float64(2) {
		t.Fatalf("recebíveis = %d %v", st, d)
	}
	p := d["itens"].([]any)[1].(map[string]any)
	if p["vencimento"] != "2026-10-20" || p["vencida"] != true || p["contato"].(map[string]any)["nome"] != "Maria Souza" {
		t.Errorf("parcela = %v", p)
	}
	if _, d := m.pedir(t, "a", http.MethodGet, "/v1/parcelas?venceDe=2026-10-01&venceAte=2026-10-31&situacao=cancelada", ""); d["total"] != float64(1) {
		t.Errorf("canceladas = %v", d)
	}
	for _, q := range []string{"", "venceDe=2026-10-31&venceAte=2026-10-01", "venceDe=2026-01-01&venceAte=2026-12-31", "venceDe=2026-10-01&venceAte=2026-10-02&situacao=x"} {
		if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/parcelas?"+q, ""); st != http.StatusBadRequest {
			t.Errorf("%q = %d, quero 400", q, st)
		}
	}
}

func TestRecebiveis_PDF(t *testing.T) {
	m := painelDeOutubro(t)
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/parcelas/pdf?venceDe=2026-10-01&venceAte=2026-10-31", nil)
	r.Header.Set("Cookie", sessao.NomeCookie+"=a")
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	corpo, _ := io.ReadAll(w.Body)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/pdf" || !strings.HasPrefix(string(corpo), "%PDF-") {
		t.Fatalf("pdf = %d %s", w.Code, w.Header())
	}
	if !strings.Contains(string(corpo), "R$ 2.000,00") || strings.Contains(string(corpo), "R$ 7,77") {
		t.Error("pdf sem o total de A ou com parcela de B")
	}
}

func TestPainel_401ETenant(t *testing.T) {
	m := painelDeOutubro(t)
	for _, c := range []string{"/v1/financeiro/painel", "/v1/parcelas?venceDe=2026-10-01&venceAte=2026-10-31", "/v1/parcelas/pdf?venceDe=2026-10-01&venceAte=2026-10-31"} {
		if st, _ := m.pedir(t, "", http.MethodGet, c, ""); st != http.StatusUnauthorized {
			t.Errorf("%s sem sessão = %d, quero 401", c, st)
		}
	}
	_, d := m.pedir(t, "b", http.MethodGet, "/v1/financeiro/painel?inicio=2026-10-01", "")
	if d["recebidoCentavos"] != float64(777) || d["atrasadoCentavos"] != float64(0) {
		t.Errorf("painel de B = %v", d)
	}
	if _, d := m.pedir(t, "b", http.MethodGet, "/v1/parcelas?venceDe=2026-10-01&venceAte=2026-10-31", ""); d["total"] != float64(1) {
		t.Errorf("recebíveis de B = %v", d)
	}
}
