package midia

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

var pngMinimo = []byte("\x89PNG\r\n\x1a\n0123456789abcdef")

func novoModulo(t *testing.T, pool *pgxpool.Pool) *Modulo {
	t.Helper()
	m, err := New(pool, Config{Dir: t.TempDir(), ChaveURL: []byte(strings.Repeat("k", 32)), URLPublica: "https://api.exemplo.invalid/"})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// guardarPNG grava uma imagem enviada para a mensagem, pela mesma porta que o envio usa.
func guardarPNG(t *testing.T, m *Modulo, tenant, mensagem pgtype.UUID, nome string) {
	t.Helper()
	arquivo, err := m.GravarParcial(tenant, bytes.NewReader(pngMinimo), MaximoUpload)
	if err != nil {
		t.Fatal(err)
	}
	defer arquivo.Fechar()
	p := Pronta{Arquivo: arquivo, Mime: "image/png", Tipo: TipoImagem, NomeArquivo: nome}
	err = pgx.BeginFunc(t.Context(), m.pool, func(tx pgx.Tx) error {
		_, err := m.Guardar(t.Context(), tx, tenant, mensagem, p, "legenda", false)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// pedir chama o Baixar como o atendente do tenant dado.
func pedir(t *testing.T, m *Modulo, tenant, mensagem pgtype.UUID, consulta string, cabecalhos ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/mensagens/"+mensagem.String()+"/midia"+consulta, nil)
	r.SetPathValue("id", mensagem.String())
	for i := 0; i+1 < len(cabecalhos); i += 2 {
		r.Header.Set(cabecalhos[i], cabecalhos[i+1])
	}
	r = r.WithContext(sessao.ComIdentidade(r.Context(), sessao.Identidade{TenantID: tenant, Papel: sessao.Atendente}))
	w := httptest.NewRecorder()
	m.Baixar(w, r)
	return w
}

// Spec 005, cenário 16: a tela recebe o arquivo com o tipo gravado e pode pedir pedaços (player).
func TestBaixar_ServeComTipoGravadoERange(t *testing.T) {
	pool := testebanco.Pool(t)
	m := novoModulo(t, pool)
	tenant, mensagem := mensagemRecebida(t, pool)
	guardarPNG(t, m, tenant, mensagem, "")

	w := pedir(t, m, tenant, mensagem, "")
	if w.Code != http.StatusOK || w.Body.String() != string(pngMinimo) {
		t.Fatalf("status %d, corpo %q", w.Code, w.Body.String())
	}
	h := w.Header()
	if h.Get("Content-Type") != "image/png" || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Content-Disposition") != "inline" {
		t.Errorf("cabeçalhos: %v", h)
	}
	if w := pedir(t, m, tenant, mensagem, "", "Range", "bytes=0-3"); w.Code != http.StatusPartialContent || w.Body.String() != "\x89PNG" {
		t.Errorf("Range: status %d, corpo %q", w.Code, w.Body.String())
	}
}

// O chat e o avatar guardam a cópia por um dia; quem serve conteúdo que muda no mesmo endereço define o próprio cache antes.
func TestServir_CacheDoNavegador(t *testing.T) {
	pool := testebanco.Pool(t)
	m := novoModulo(t, pool)
	tenant, mensagem := mensagemRecebida(t, pool)
	guardarPNG(t, m, tenant, mensagem, "")
	if c := pedir(t, m, tenant, mensagem, "").Header().Get("Cache-Control"); c != "private, max-age=86400" {
		t.Errorf("mídia do chat: Cache-Control = %q", c)
	}
	var avulsa pgtype.UUID
	if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) (err error) {
		avulsa, err = m.GuardarAvulsa(t.Context(), tx, tenant, pngMinimo, "image/png", "avatar.png")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for definido, quer := range map[string]string{"": "private, max-age=86400", "private, no-cache": "private, no-cache"} {
		w := httptest.NewRecorder()
		if definido != "" {
			w.Header().Set("Cache-Control", definido)
		}
		m.ServirAvulsa(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil), tenant, avulsa, false)
		if c := w.Header().Get("Cache-Control"); w.Code != http.StatusOK || c != quer {
			t.Errorf("avulsa com %q definido antes: %d, Cache-Control = %q, quer %q", definido, w.Code, c, quer)
		}
	}
}

func TestBaixar_ComBaixarVemComoAnexo(t *testing.T) {
	pool := testebanco.Pool(t)
	m := novoModulo(t, pool)
	tenant, mensagem := mensagemRecebida(t, pool)
	guardarPNG(t, m, tenant, mensagem, "foto do processo.png")

	w := pedir(t, m, tenant, mensagem, "?baixar=true")
	if got := w.Header().Get("Content-Disposition"); got != `attachment; filename="foto do processo.png"` {
		t.Fatalf("Content-Disposition = %q", got)
	}
}

// Spec 005, cenário 18: mídia de outro escritório é 404, como se não existisse.
func TestBaixar_OutroTenantRecebe404(t *testing.T) {
	pool := testebanco.Pool(t)
	m := novoModulo(t, pool)
	tenantA, mensagem := mensagemRecebida(t, pool)
	tenantB, _ := mensagemRecebida(t, pool)
	guardarPNG(t, m, tenantA, mensagem, "")

	if w := pedir(t, m, tenantB, mensagem, ""); w.Code != http.StatusNotFound || strings.Contains(w.Body.String(), "PNG") {
		t.Fatalf("B pediu a mídia de A: status %d", w.Code)
	}
	if w := pedir(t, m, tenantA, pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, ""); w.Code != http.StatusNotFound {
		t.Fatalf("mensagem sem mídia: status %d", w.Code)
	}
}

func TestBaixar_AindaBaixandoDa409(t *testing.T) {
	pool := testebanco.Pool(t)
	m := novoModulo(t, pool)
	tenant, mensagem := mensagemRecebida(t, pool)
	receberWhatsApp(t, pool, tenant, mensagem)

	if w := pedir(t, m, tenant, mensagem, ""); w.Code != http.StatusConflict {
		t.Fatalf("status %d, quero 409", w.Code)
	}
}

// receberWhatsApp grava a mídia recebida como o webhook faz.
func receberWhatsApp(t *testing.T, pool *pgxpool.Pool, tenant, mensagem pgtype.UUID) {
	t.Helper()
	ctx, fila := t.Context(), filaSoInsere(t, pool)
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return Receber(ctx, tx, fila, Recebida{TenantID: tenant, MensagemID: mensagem, Canal: CanalWhatsApp, Origem: "media-1", Mime: "image/jpeg"})
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A rota protegida pela sessão, como o main monta: sem cookie é 401 antes de tocar no banco.
func TestBaixar_SemSessao401(t *testing.T) {
	h := sessao.Proteger(nil, sessao.Atendente, limite.Novo(240, time.Minute), (&Modulo{}).Baixar)
	w := httptest.NewRecorder()
	h(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/mensagens/x/midia", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, quero 401", w.Code)
	}
}
