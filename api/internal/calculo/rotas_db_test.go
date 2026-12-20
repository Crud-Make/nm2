package calculo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 035, parte 1, pelas rotas e pelo job, com o SGS falso (nada sai para a internet).

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

// poolVazio começa e termina com a tabela de índices vazia (o banco de teste é só dos testes).
func poolVazio(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := testebanco.Pool(t)
	limpar := func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM indices_economicos`); err != nil {
			t.Error(err)
		}
	}
	limpar()
	t.Cleanup(limpar)
	return pool
}

func pedir(t *testing.T, h http.Handler, token, metodo, caminho, corpo string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func servidorDeTeste(pool *pgxpool.Pool) http.Handler {
	var tenant pgtype.UUID
	_ = tenant.Scan("0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10")
	return servidor.New(pool, "teste", Rotas(sessoesFalsas{"ana": {TenantID: tenant, Papel: sessao.Atendente}}, pool)...)
}

// sgsFalso responde as séries importadas de jan/2023 a jun/2024 (a meta SELIC com o ponto do dia 1º); a janela sem dado
// volta 404, como o SGS.
func sgsFalso(t *testing.T, falha string) *httptest.Server {
	t.Helper()
	valores := map[string]string{"188": "0.00", "4390": "0.00", "196": "0.50", "1619": "1412.00", "433": "0.40", "7478": "0.30",
		"10764": "0.30", "7811": "0.0100", "29543": "0.5000", "29541": "1.01164156", "432": "10.50"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		codigo := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/dados/serie/bcdata.sgs."), "/dados")
		fim, _ := time.Parse("02/01/2006", r.URL.Query().Get("dataFinal"))
		if codigo == falha {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if fim.Year() < 2023 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var pontos []pontoSGS
		for m := cm("2023-01"); m <= cm("2024-06"); m++ {
			pontos = append(pontos, pontoSGS{Data: m.primeiroDia().Format("02/01/2006"), Valor: valores[codigo]})
		}
		_ = json.NewEncoder(w).Encode(pontos)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func contarIndices(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM indices_economicos`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

const corpoAtrasados = `{"dib":"2024-01-10","rmiCentavos":100000,"dataFinal":"%s","dataAjuizamento":"2024-07-01",` +
	`"incluirDecimoTerceiro":false,"noSalarioMinimo":false,"jaRecebidoCentavos":0}`

func TestRotas_401(t *testing.T) {
	h := servidorDeTeste(testebanco.Pool(t))
	for _, p := range [][2]string{{http.MethodPost, "/v1/calculos/prazo"}, {http.MethodPost, "/v1/calculos/atrasados-previdenciarios"},
		{http.MethodGet, "/v1/calculos/indices"}} {
		corpo := `{}`
		if p[0] == http.MethodGet {
			corpo = ""
		}
		if st, _ := pedir(t, h, "", p[0], p[1], corpo); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", p[0], p[1], st)
		}
	}
}

// Primeira execução: tabela vazia é 503; o job importa, repetir não duplica, e o cálculo usa o que está guardado.
func TestImportarECalcular(t *testing.T) {
	pool := poolVazio(t)
	h := servidorDeTeste(pool)
	if st, _ := pedir(t, h, "ana", http.MethodPost, "/v1/calculos/atrasados-previdenciarios", fmt.Sprintf(corpoAtrasados, "2024-03-31")); st != http.StatusServiceUnavailable {
		t.Fatalf("tabela vazia = %d, quero 503", st)
	}
	b := Bacen{URL: sgsFalso(t, "").URL, Client: http.DefaultClient}
	hoje := time.Date(2024, 6, 30, 0, 0, 0, 0, time.UTC)
	for range 2 {
		if err := ImportarIndices(t.Context(), pool, b, hoje); err != nil {
			t.Fatal(err)
		}
	}
	if n := contarIndices(t, pool); n != len(seriesImportadas)*18 {
		t.Errorf("depois de importar duas vezes: %d linhas, quero %d", n, len(seriesImportadas)*18)
	}
	st, r := pedir(t, h, "ana", http.MethodPost, "/v1/calculos/atrasados-previdenciarios", fmt.Sprintf(corpoAtrasados, "2024-03-31"))
	if st != http.StatusOK || r["totalBrutoCentavos"] != 300000.0 || r["tetoRpvCentavos"] != 8472000.0 || r["enquadramento"] != "rpv" {
		t.Errorf("cálculo = %d %v", st, r)
	}
	st, r = pedir(t, h, "ana", http.MethodPost, "/v1/calculos/atrasados-previdenciarios", fmt.Sprintf(corpoAtrasados, "2024-08-31"))
	if falta, _ := r["faltando"].([]any); st != http.StatusUnprocessableEntity || len(falta) == 0 {
		t.Errorf("mês sem índice = %d %v, quero 422 com os faltantes", st, r)
	}
	st, r = pedir(t, h, "ana", http.MethodGet, "/v1/calculos/indices", "")
	if series, _ := r["series"].([]any); st != http.StatusOK || len(series) != len(seriesImportadas) || series[0].(map[string]any)["ultimoMes"] != "2024-06" {
		t.Errorf("situação = %d %v", st, r)
	}
}

// Falha parcial: a série que falhou volta no erro (o River tenta de novo) e não impede as outras.
func TestImportar_FalhaParcial(t *testing.T) {
	pool := poolVazio(t)
	b := Bacen{URL: sgsFalso(t, "4390").URL, Client: http.DefaultClient}
	err := ImportarIndices(t.Context(), pool, b, time.Date(2024, 6, 30, 0, 0, 0, 0, time.UTC))
	if err == nil || !strings.Contains(err.Error(), "selic") {
		t.Fatalf("erro = %v, quero a falha da selic", err)
	}
	if n := contarIndices(t, pool); n != (len(seriesImportadas)-1)*18 {
		t.Errorf("%d linhas, quero as séries que deram certo", n)
	}
}

func TestRotas_ValidacaoDoPrazo(t *testing.T) {
	h := servidorDeTeste(testebanco.Pool(t))
	ok := `{"data":"2026-03-05","forma":"djen_disponibilizacao","dias":15,"emDiasUteis":true,"beneficio":"nenhum","processoEletronico":true}`
	if st, r := pedir(t, h, "ana", http.MethodPost, "/v1/calculos/prazo", ok); st != http.StatusOK || r["vencimento"] != "2026-03-27" {
		t.Errorf("prazo = %d %v", st, r)
	}
	for corpo, quero := range map[string]int{
		strings.Replace(ok, `"dias":15`, `"dias":0`, 1):        http.StatusUnprocessableEntity,
		strings.Replace(ok, `"2026-03-05"`, `"05/03/2026"`, 1): http.StatusUnprocessableEntity,
		strings.Replace(ok, `"dias":15`, `"extra":1`, 1):       http.StatusBadRequest,
		`{`: http.StatusBadRequest,
		`{"data":"` + strings.Repeat("x", corpoMaxPrazo) + `"}`: http.StatusRequestEntityTooLarge,
	} {
		if st, _ := pedir(t, h, "ana", http.MethodPost, "/v1/calculos/prazo", corpo); st != quero {
			t.Errorf("%.60s = %d, quero %d", corpo, st, quero)
		}
	}
}
