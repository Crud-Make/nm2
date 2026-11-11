package producao

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Spec 034-C sem banco: nada é gravado além do custo, que passa pelo Teto falso.

type cenarioIA struct {
	h       http.Handler
	modelo  *iateste.Falso
	gastos  map[pgtype.UUID]float64
	tenants map[string]pgtype.UUID
}

func novoCenarioIA(t *testing.T, estourado bool, roteiro ...iateste.Passo) *cenarioIA {
	t.Helper()
	c := &cenarioIA{modelo: iateste.Novo(roteiro...), gastos: map[pgtype.UUID]float64{}, tenants: map[string]pgtype.UUID{}}
	s := sessoesFalsas{}
	for i, token := range []string{"a", "b"} {
		var id pgtype.UUID
		if err := id.Scan(fmt.Sprintf("00000000-0000-0000-0000-00000000000%d", i+1)); err != nil {
			t.Fatal(err)
		}
		c.tenants[token] = id
		s[token] = sessao.Identidade{TenantID: id, UsuarioID: id, Papel: sessao.Atendente}
	}
	ij := &IAJuridica{
		Modelo: c.modelo, TemChave: func(context.Context) bool { return true },
		Teto: Teto{
			Estourado: func(context.Context, pgtype.UUID) bool { return estourado },
			Somar:     func(_ context.Context, t pgtype.UUID, v float64) { c.gastos[t] += v },
		},
		Tarja: func() Tarjador { return minutas.NovaTarja() },
	}
	mux := http.NewServeMux()
	for _, r := range ij.Rotas(s) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	c.h = mux
	return c
}

func (c *cenarioIA) perguntar(t *testing.T, token, corpo string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/ia-juridica/perguntar", strings.NewReader(corpo))
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	var m map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &m) // corpo vazio em alguns status
	return w.Code, m
}

func TestIAJuridica_AnonimizaAnexoEDevolveTextoReal(t *testing.T) {
	c := novoCenarioIA(t, false, iateste.Texto("O CPF [CPF_0001] consta no anexo."))
	corpo := `{"pergunta":"Resuma","anexo":"Contrato de Maria Souza Lima, CPF 529.982.247-25.","anexoNome":"c.txt"}`
	status, m := c.perguntar(t, "a", corpo)
	if status != http.StatusOK || m["resposta"] != "O CPF 529.982.247-25 consta no anexo." {
		t.Fatalf("status %d, resposta %v", status, m)
	}
	p := c.modelo.Pedidos()[0]
	if strings.Contains(p.Volatil, "529.982.247-25") || strings.Contains(p.Volatil, "Maria Souza Lima") || !strings.Contains(p.Volatil, "[CPF_0001]") {
		t.Fatalf("anexo saiu sem tarja: %q", p.Volatil)
	}
	if !strings.Contains(p.Estavel, "jurisprudência") || !strings.Contains(p.Estavel, "[CONFERIR: tema]") {
		t.Fatal("regra do item 21 fora do prompt")
	}
}

// A resposta anterior volta com o dado real; reenviada no histórico, sai tarjada de novo.
func TestIAJuridica_HistoricoSaiTarjado(t *testing.T) {
	c := novoCenarioIA(t, false, iateste.Texto("ok"))
	corpo := `{"pergunta":"E o prazo?","historico":[{"papel":"assistente","texto":"O CPF 529.982.247-25 consta no anexo."}]}`
	if status, m := c.perguntar(t, "a", corpo); status != http.StatusOK {
		t.Fatalf("status %d, %v", status, m)
	}
	if txt := c.modelo.Pedidos()[0].Mensagens[0].Texto; strings.Contains(txt, "529.982.247-25") {
		t.Fatalf("histórico saiu sem tarja: %q", txt)
	}
}

func TestIAJuridica_PerguntaVaziaNaoChamaIA(t *testing.T) {
	c := novoCenarioIA(t, false)
	status, m := c.perguntar(t, "a", `{"pergunta":"   "}`)
	if status != http.StatusUnprocessableEntity || m["title"] != "Escreva sua pergunta." || len(c.modelo.Pedidos()) != 0 {
		t.Fatalf("status %d, %v, pedidos %d", status, m, len(c.modelo.Pedidos()))
	}
}

func TestIAJuridica_SemSessao401(t *testing.T) {
	c := novoCenarioIA(t, false)
	if status, _ := c.perguntar(t, "", `{"pergunta":"oi"}`); status != http.StatusUnauthorized {
		t.Fatalf("status %d, quero 401", status)
	}
}

func TestIAJuridica_CustoNoTenantDaSessao(t *testing.T) {
	c := novoCenarioIA(t, false, iateste.Texto("ok"))
	if status, _ := c.perguntar(t, "b", `{"pergunta":"oi"}`); status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	if _, ok := c.gastos[c.tenants["b"]]; !ok || len(c.gastos) != 1 {
		t.Fatalf("custo fora do tenant da sessão: %v", c.gastos)
	}
}

func TestIAJuridica_HistoricoSoAsUltimas12(t *testing.T) {
	c := novoCenarioIA(t, false, iateste.Texto("ok"))
	falas := make([]string, 13)
	for i := range falas {
		falas[i] = fmt.Sprintf(`{"papel":"usuario","texto":"f%d"}`, i)
	}
	if status, _ := c.perguntar(t, "a", `{"pergunta":"oi","historico":[`+strings.Join(falas, ",")+`]}`); status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	msgs := c.modelo.Pedidos()[0].Mensagens
	if len(msgs) != 13 || msgs[0].Texto != "f1" {
		t.Fatalf("histórico: %d mensagens, primeira %q", len(msgs), msgs[0].Texto)
	}
}

func TestIAJuridica_MotivosDaFalha(t *testing.T) {
	casos := []struct {
		nome      string
		estourado bool
		erro      error
		motivo    string
	}{
		{"teto do mês", true, nil, motivoSemCredito},
		{"sem crédito no provedor", false, fmt.Errorf("%w: status 402 x", ia.ErrChaveRecusada), motivoSemCredito},
		{"chave recusada", false, fmt.Errorf("%w: status 401 x", ia.ErrChaveRecusada), motivoChaveInvalida},
		{"sobrecarga", false, fmt.Errorf("%w: status 429 x", ia.ErrIndisponivel), motivoLimite},
		{"timeout", false, context.DeadlineExceeded, motivoFalha},
		{"outro", false, errors.New("x"), motivoFalha},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			c := novoCenarioIA(t, k.estourado, iateste.Falha(k.erro))
			status, m := c.perguntar(t, "a", `{"pergunta":"oi"}`)
			if status != http.StatusServiceUnavailable || m["motivo"] != k.motivo {
				t.Fatalf("status %d, %v", status, m)
			}
			if k.estourado && len(c.modelo.Pedidos()) != 0 {
				t.Fatal("teto estourado chamou a IA")
			}
		})
	}
}

func TestIAJuridica_SemChave(t *testing.T) {
	c := novoCenarioIA(t, false)
	ij := &IAJuridica{TemChave: func(context.Context) bool { return false }}
	_, err := ij.Perguntar(t.Context(), c.tenants["a"], Pergunta{Pergunta: "oi"})
	if e, ok := errors.AsType[*ErroIA](err); !ok || e.Motivo != motivoSemChave {
		t.Fatalf("erro %v", err)
	}
}
