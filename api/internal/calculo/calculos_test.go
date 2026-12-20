package calculo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 094 sem banco: o motor falso devolve o erro pedido antes de qualquer gravação.

// motorFalso guarda o que recebeu e devolve err (ou o resultado, quando err é nil).
type motorFalso struct {
	err      error
	recebida *motor.Entrada
}

func (motorFalso) Tipo() motor.TipoDeCalculo {
	return motor.TipoDeCalculo{Tipo: "falso", Nome: "Teste", Area: "civel", VersaoRegras: "2026-12-20", Situacao: "pronto",
		Grupos: []motor.Grupo{{Chave: "parametros", Titulo: "Parâmetros", Campos: []motor.Campo{
			{Chave: "modalidade", Tipo: "opcao"},
			{Chave: "rendimentos", Tipo: "lista", Condicao: &motor.Condicao{Campo: "modalidade", Valores: []string{"percentual"}}},
			{Chave: "detalhe", Tipo: "texto", Condicao: &motor.Condicao{Campo: "rendimentos", Valores: []string{"x"}}},
			{Chave: "parcelas", Tipo: "lista", Itens: []motor.Campo{{Chave: "pago", Tipo: "booleano"},
				{Chave: "valorPago", Tipo: "moeda", Condicao: &motor.Condicao{Campo: "pago", Valores: []string{"true"}}}}},
		}}}}
}

func (m motorFalso) Calcular(_ context.Context, e motor.Entrada, _ motor.Leitor) (motor.Resultado, error) {
	if m.recebida != nil {
		*m.recebida = e
	}
	return motor.Resultado{Tipo: "falso", VersaoRegras: "2026-12-20"}, m.err
}

func muxDeTeste(s *Servico) http.Handler {
	var tenant pgtype.UUID
	_ = tenant.Scan("0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10")
	mux := http.NewServeMux()
	for _, r := range RotasCalculos(sessoesFalsas{"ana": {TenantID: tenant, Papel: sessao.Atendente}}, s) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return mux
}

func TestCalcular_ErrosSemBanco(t *testing.T) {
	indices := &motor.ErroDeIndices{Faltando: []motor.Faltando{{Serie: "inpc", Meses: []string{"2026-11"}}}}
	casos := []struct {
		nome, corpo string
		err         error
		status      int
		campo       string
	}{
		{"tipo fora do catálogo", `{"tipo":"outro","formulario":{}}`, nil, 422, "tipo"},
		{"formulário não é objeto", `{"tipo":"falso","formulario":[1]}`, nil, 422, "formulario"},
		{"origem inválida", `{"tipo":"falso","formulario":{},"origem":"robo"}`, nil, 422, "origem"},
		{"observações longas", `{"tipo":"falso","formulario":{},"observacoes":"` + strings.Repeat("a", 4001) + `"}`, nil, 422, "observacoes"},
		{"ajuste sem trecho", `{"tipo":"falso","formulario":{},"ajustesDoCaco":[{"campo":"x","para":1,"trecho":""}]}`, nil, 422, "ajustesDoCaco[0]"},
		{"campo do motor", `{"tipo":"falso","formulario":{}}`, &motor.ErroDeCampo{Campo: "dib", Motivo: "depois da data final"}, 422, "dib"},
		{"mês sem índice", `{"tipo":"falso","formulario":{}}`, indices, 422, ""},
		{"JSON inválido", `{`, nil, 400, ""},
		{"campo fora do contrato", `{"tipo":"falso","formulario":{},"extra":1}`, nil, 400, ""},
		{"UUID inválido", `{"tipo":"falso","formulario":{},"processoId":"x"}`, nil, 400, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			h := muxDeTeste(NovoServico(nil, []motor.Motor{motorFalso{err: c.err}}, nil, nil))
			st, r := pedir(t, h, "ana", http.MethodPost, "/v1/calculos", c.corpo)
			if st != c.status || (c.campo != "" && r["campo"] != c.campo) {
				t.Errorf("= %d %v, quero %d campo %q", st, r, c.status, c.campo)
			}
		})
	}
}

func TestCalcular_IndiceFaltando(t *testing.T) {
	err := &motor.ErroDeIndices{Faltando: []motor.Faltando{{Serie: "inpc", Meses: []string{"2026-10", "2026-11"}}}}
	h := muxDeTeste(NovoServico(nil, []motor.Motor{motorFalso{err: err}}, nil, nil))
	st, r := pedir(t, h, "ana", http.MethodPost, "/v1/calculos", `{"tipo":"falso","formulario":{}}`)
	falta, _ := r["faltando"].([]any)
	if st != 422 || len(falta) != 1 || r["detail"] != "falta inpc de 2026-10, 2026-11; o Banco Central ainda não publicou" {
		t.Errorf("= %d %v", st, r)
	}
	if f, _ := falta[0].(map[string]any); f["serie"] != "inpc" {
		t.Errorf("faltando = %v, quero serie e meses", falta)
	}
}

// Cenário 5: a chave com condição falsa não chega ao motor (nem é gravada); hoje vem no fuso do escritório.
func TestCalcular_CondicaoFalsaSaiDoFormulario(t *testing.T) {
	var e motor.Entrada
	s := NovoServico(nil, []motor.Motor{motorFalso{err: errors.New("para antes de gravar"), recebida: &e}}, nil, nil)
	s.agora = func() time.Time { return time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC) }
	_, err := s.Calcular(t.Context(), sessao.Identidade{}, motor.Pedido{Tipo: "falso", Formulario: json.RawMessage(
		`{"modalidade":"fixo","rendimentos":[{"mes":"2026-01"}],"detalhe":"x","parcelas":[{"pago":false,"valorPago":"10.00"},{"pago":true,"valorPago":"5.00"}]}`)})
	if err == nil {
		t.Fatal("quero o erro do motor falso")
	}
	if got := string(e.Formulario); got != `{"modalidade":"fixo","parcelas":[{"pago":false},{"pago":true,"valorPago":"5.00"}]}` {
		t.Errorf("formulário que o motor viu = %s", got)
	}
	if e.Hoje.Location() != fusoDoEscritorio || e.Hoje.Day() != 20 {
		t.Errorf("hoje = %v, quero 20/12 em America/Sao_Paulo", e.Hoje)
	}
}

func TestRotasCalculos_SemBanco(t *testing.T) {
	h := muxDeTeste(NovoServico(nil, nil, nil, nil))
	for _, c := range []struct {
		metodo, caminho, token, corpo string
		status                        int
	}{
		{http.MethodGet, "/v1/calculos/tipos", "", "", 401},
		{http.MethodPost, "/v1/calculos", "", `{}`, 401},
		{http.MethodGet, "/v1/calculos/nao-e-uuid", "ana", "", 404},
		{http.MethodGet, "/v1/calculos/nao-e-uuid/arquivo?formato=pdf", "ana", "", 404},
		{http.MethodPost, "/v1/calculos/nao-e-uuid/anexar", "ana", `{"formato":"pdf"}`, 404},
		{http.MethodGet, "/v1/calculos?limite=0", "ana", "", 400},
		{http.MethodGet, "/v1/calculos?processoId=x", "ana", "", 400},
		{http.MethodPost, "/v1/calculos", "ana", `{"tipo":"` + strings.Repeat("x", corpoMaxCalcular) + `"}`, 413},
		{http.MethodPost, "/v1/calculos/0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10/anexar", "ana", strings.Repeat("x", 300), 413},
	} {
		if st, r := pedir(t, h, c.token, c.metodo, c.caminho, c.corpo); st != c.status {
			t.Errorf("%s %s = %d %v, quero %d", c.metodo, c.caminho, st, r, c.status)
		}
	}
}

func TestAnexar_IdempotencyKeyInvalida(t *testing.T) {
	h := muxDeTeste(NovoServico(nil, nil, nil, nil))
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/calculos/0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10/anexar",
		strings.NewReader(`{"formato":"pdf"}`))
	r.Header.Set("Cookie", sessao.NomeCookie+"=ana")
	r.Header.Set("Idempotency-Key", "repetir")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("chave que não é UUID = %d, quero 400", w.Code)
	}
}

func TestResponderErroDoCalculo(t *testing.T) {
	for err, quero := range map[error]int{
		motor.ErrNaoEncontrado: http.StatusNotFound,
		motor.ErrSemVinculo:    http.StatusUnprocessableEntity,
		fmt.Errorf("gerar pdf: %w", motor.ErrPDFIndisponivel): http.StatusServiceUnavailable,
		errFormatoInvalido: http.StatusBadRequest,
		errors.New("SQLSTATE 23505 em calculos.go:10"): http.StatusInternalServerError,
	} {
		w := httptest.NewRecorder()
		responderErroDoCalculo(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil), err)
		if w.Code != quero || strings.Contains(w.Body.String(), "SQLSTATE") {
			t.Errorf("%v = %d %s, quero %d sem detalhe interno", err, w.Code, w.Body.String(), quero)
		}
	}
}

func TestNomeDoArquivo(t *testing.T) {
	s := NovoServico(nil, []motor.Motor{motorFalso{}}, nil, nil)
	c := motor.Calculo{Tipo: "falso", CriadoEm: time.Date(2026, 12, 21, 2, 0, 0, 0, time.UTC)}
	if n := s.nomeDoArquivo(c, "00012345620268260100", "xlsx"); n != "Cálculo Teste — 0001234-56.2026.8.26.0100 — 2026-12-20.xlsx" {
		t.Errorf("nome = %q", n)
	}
	if n := s.nomeDoArquivo(c, "", "pdf"); n != "Cálculo Teste — sem processo — 2026-12-20.pdf" {
		t.Errorf("nome = %q", n)
	}
}

// A meta SELIC diária vira o valor vigente no dia 1º de cada mês (fim de semana: o último dia publicado antes).
func TestVigenteNoDia1(t *testing.T) {
	ponto := func(dia, valor string) pontoDoDia {
		d, _ := time.Parse(time.DateOnly, dia)
		var v pgtype.Numeric
		_ = v.Scan(valor)
		return pontoDoDia{dia: d, valor: v}
	}
	meses := vigenteNoDia1([]pontoDoDia{ponto("2024-02-15", "9"), ponto("2024-01-05", "11"), ponto("2024-01-31", "10"),
		ponto("2024-02-01", "10.5"), ponto("2024-03-04", "9.5")})
	quero := map[string]string{"2024-02": "10.5", "2024-03": "9.0"}
	if len(meses) != len(quero) {
		t.Fatalf("meses = %v, quero %v (janeiro fica fora: o 1º ponto é do dia 5)", meses, quero)
	}
	for _, m := range meses {
		v, _ := exato(m.valor)
		if f := v.FloatString(1); f != quero[m.dia.Format("2006-01")] {
			t.Errorf("%s = %s, quero %s", m.dia.Format("2006-01"), f, quero[m.dia.Format("2006-01")])
		}
	}
}
