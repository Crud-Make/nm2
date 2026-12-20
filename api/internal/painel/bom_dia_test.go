package painel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type fontesFalsas map[pgtype.UUID]Contagem

func (f fontesFalsas) Contar(_ context.Context, t pgtype.UUID, _ time.Time) (Contagem, error) {
	return f[t], nil
}
func (f fontesFalsas) Registros(_ context.Context, t pgtype.UUID, tipo string, _ time.Time) ([]RegistroSituacao, error) {
	var out []RegistroSituacao
	for _, s := range f[t].Situacoes {
		if s.Tipo == tipo {
			for range s.Quantidade {
				out = append(out, RegistroSituacao{Nome: t.String()})
			}
		}
	}
	return out, nil
}

type guardaFalsa map[pgtype.UUID]BomDiaGuardado

func (g guardaFalsa) Ler(_ context.Context, t pgtype.UUID, _ time.Time) (BomDiaGuardado, bool, error) {
	b, ok := g[t]
	return b, ok, nil
}
func (g guardaFalsa) Gravar(_ context.Context, t pgtype.UUID, _ time.Time, b BomDiaGuardado) error {
	g[t] = b
	return nil
}
func (g guardaFalsa) Aprovar(_ context.Context, t pgtype.UUID, _ time.Time, p []PrioridadeBomDia, _ pgtype.UUID, _ time.Time) error {
	b := g[t]
	b.Prioridades, b.Aprovadas = p, true
	g[t] = b
	return nil
}

var (
	tenantA = pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	tenantB = pgtype.UUID{Bytes: [16]byte{2}, Valid: true}
	oito    = time.Date(2026, 12, 21, 11, 0, 0, 0, time.UTC) // 08:00 em São Paulo
)

func novoCaco(modelo *iateste.Falso, suspenso bool) *Caco {
	atraso := int64(150000)
	c := &Caco{
		Fontes: fontesFalsas{
			tenantA: {Situacoes: []SituacaoBomDia{{Tipo: OportunidadesParadas, Quantidade: 8}, {Tipo: ValorEmAtraso, Quantidade: 3, ValorCentavos: &atraso}}},
			tenantB: {Situacoes: []SituacaoBomDia{{Tipo: ContratosSemResp, Quantidade: 2}}},
		},
		Guarda:   guardaFalsa{},
		Nomes:    func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) { return nil, nil },
		TemChave: func(context.Context) bool { return true },
		Teto:     func(context.Context, sessao.Identidade) bool { return false },
		Suspenso: func(context.Context, pgtype.UUID) (bool, error) { return suspenso, nil },
		Somar:    func(context.Context, sessao.Identidade, float64) {},
	}
	if modelo != nil {
		c.Modelo = modelo
	}
	return c
}

func TestBomDia_TextoComNumeroDivergenteCaiNoPadrao(t *testing.T) {
	m := iateste.Novo(iateste.Texto(`{"texto":"Há 9 leads parados e R$ 1.500,00 em atraso.","prioridades":[{"texto":"Ligar para os 8 leads","situacao":"oportunidades_sem_acompanhamento"}]}`))
	b, err := novoCaco(m, false).Ver(t.Context(), sessao.Identidade{TenantID: tenantA}, oito)
	if err != nil {
		t.Fatal(err)
	}
	if b.Texto != textoPadrao(b.Situacoes) || len(b.Prioridades) != 2 {
		t.Fatalf("esperava o texto padrão, veio %q %+v", b.Texto, b.Prioridades)
	}
	if b.Situacoes[0].Tipo != ValorEmAtraso {
		t.Errorf("atraso de dinheiro vem primeiro: %+v", b.Situacoes)
	}
}

func TestBomDia_TextoComOsMesmosNumerosFica(t *testing.T) {
	m := iateste.Novo(iateste.Texto(`{"texto":"Há 8 leads parados e R$ 1.500,00 em 3 parcelas atrasadas.","prioridades":[{"texto":"Ligar para os 8 leads parados","situacao":"oportunidades_sem_acompanhamento"}]}`))
	b, err := novoCaco(m, false).Ver(t.Context(), sessao.Identidade{TenantID: tenantA}, oito)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.Texto, "8 leads") || len(b.Prioridades) != 1 {
		t.Fatalf("texto da IA devia ficar: %q %+v", b.Texto, b.Prioridades)
	}
}

func TestBomDia_SemIADevolveSoOsNumeros(t *testing.T) {
	m := iateste.Novo() // qualquer chamada ao modelo falharia o roteiro
	b, err := novoCaco(m, true).Ver(t.Context(), sessao.Identidade{TenantID: tenantA}, oito)
	if err != nil {
		t.Fatal(err)
	}
	if b.Texto != "" || len(b.Prioridades) != 0 || len(b.Situacoes) != 2 || len(m.Pedidos()) != 0 {
		t.Fatalf("Caco suspenso: só números, sem IA; veio %+v (%d pedidos)", b, len(m.Pedidos()))
	}
}

func TestBomDia_RefazerNaoApagaAprovadas(t *testing.T) {
	c := novoCaco(nil, false)
	quem := sessao.Identidade{TenantID: tenantA}
	if _, err := c.Aprovar(t.Context(), quem, oito, []PrioridadeBomDia{{Ordem: 1, Texto: "Cobrar"}}); err != nil {
		t.Fatal(err)
	}
	b, err := c.Refazer(t.Context(), quem, oito)
	if err != nil || !b.Aprovadas || len(b.Prioridades) != 1 || b.Prioridades[0].Texto != "Cobrar" {
		t.Fatalf("refazer apagou as aprovadas: %+v %v", b, err)
	}
}

type validadorFalso struct{ id sessao.Identidade }

func (v validadorFalso) Validar(context.Context, []byte) (sessao.Identidade, error) { return v.id, nil }

func pedir(t *testing.T, c *Caco, id *sessao.Identidade, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	v := validadorFalso{}
	if id != nil {
		v.id = *id
	}
	for _, r := range c.Rotas(v) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, caminho, nil)
	if id != nil {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "token", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestBomDia_Rotas401E403(t *testing.T) {
	c := novoCaco(nil, false)
	if r := pedir(t, c, nil, "/v1/painel/bom-dia"); r.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão: %d", r.Code)
	}
	atendente := sessao.Identidade{TenantID: tenantA, Papel: sessao.Atendente}
	if r := pedir(t, c, &atendente, "/v1/painel/bom-dia"); r.Code != http.StatusForbidden {
		t.Errorf("atendente: %d", r.Code)
	}
}

func TestBomDia_TenantBNaoVeA(t *testing.T) {
	c := novoCaco(nil, false)
	b := sessao.Identidade{TenantID: tenantB, Papel: sessao.Admin}
	r := pedir(t, c, &b, "/v1/painel/bom-dia")
	if r.Code != http.StatusOK || strings.Contains(r.Body.String(), ValorEmAtraso) || !strings.Contains(r.Body.String(), ContratosSemResp) {
		t.Fatalf("tenant B: %d %s", r.Code, r.Body)
	}
	r = pedir(t, c, &b, "/v1/painel/bom-dia/situacoes/"+OportunidadesParadas)
	if r.Code != http.StatusOK || strings.Contains(r.Body.String(), tenantA.String()) {
		t.Fatalf("registros do A vazaram para o B: %s", r.Body)
	}
	if r := pedir(t, c, &b, "/v1/painel/bom-dia/situacoes/outra"); r.Code != http.StatusNotFound {
		t.Errorf("tipo desconhecido: %d", r.Code)
	}
}
