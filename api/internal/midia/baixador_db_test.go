package midia

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/midia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// filaSoInsere é o cliente do River que só enfileira, sem workers: o teste roda o Work na mão.
func filaSoInsere(t *testing.T, pool *pgxpool.Pool) *river.Client[pgx.Tx] {
	t.Helper()
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return fila
}

// metaFalsa responde o GET /{media-id} com a URL de download e serve o arquivo só com o Bearer certo.
func metaFalsa(t *testing.T, arquivo []byte) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token-wa" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/media-1":
			_, _ = w.Write([]byte(`{"messaging_product":"whatsapp","url":"` + srv.URL + `/download","mime_type":"image/jpeg","id":"media-1"}`))
		case "/download":
			_, _ = w.Write(arquivo)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func baixadorDe(m *Modulo, srv *httptest.Server) *Baixador {
	b := NewBaixador(m, func(context.Context, pgtype.UUID) (string, error) { return "token-wa", nil }, nil)
	b.busca.cliente, b.busca.graph = srv.Client(), srv.URL
	return b
}

func job(tenant, mensagem pgtype.UUID, recebidaEm time.Time, tentativa int) *river.Job[BaixarArgs] {
	return &river.Job[BaixarArgs]{
		JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: 25},
		Args:   BaixarArgs{TenantID: tenant.String(), MensagemID: mensagem.String(), Canal: CanalWhatsApp, RecebidaEm: recebidaEm},
	}
}

func estado(t *testing.T, pool *pgxpool.Pool, tenant, mensagem pgtype.UUID) db.MidiaDaMensagemRow {
	t.Helper()
	md, err := db.New(pool).MidiaDaMensagem(t.Context(), db.MidiaDaMensagemParams{TenantID: tenant, MensagemID: mensagem})
	if err != nil {
		t.Fatal(err)
	}
	return md
}

// Spec 005, cenário 17: a mídia recebida no WhatsApp é baixada da Meta e fica disponível no chat.
func TestBaixador_WhatsAppBaixaEFicaDisponivel(t *testing.T) {
	pool := testebanco.Pool(t)
	m := novoModulo(t, pool)
	tenant, mensagem := mensagemRecebida(t, pool)
	receberWhatsApp(t, pool, tenant, mensagem)

	if err := baixadorDe(m, metaFalsa(t, pngMinimo)).Work(t.Context(), job(tenant, mensagem, time.Now(), 1)); err != nil {
		t.Fatal(err)
	}
	md := estado(t, pool, tenant, mensagem)
	if md.Estado != estadoDisponivel || md.Mime != "image/png" || md.Tamanho.Int64 != int64(len(pngMinimo)) {
		t.Fatalf("mídia = %+v", md)
	}
	if w := pedir(t, m, tenant, mensagem, ""); w.Code != http.StatusOK || w.Body.String() != string(pngMinimo) {
		t.Fatalf("depois de baixar: status %d", w.Code)
	}
}

// Falhou dentro dos 7 dias: o River tenta de novo; depois deles, a mídia vira indisponível.
func TestBaixador_FalhaTentaDeNovoEnquantoValeDepoisIndisponivel(t *testing.T) {
	pool := testebanco.Pool(t)
	m := novoModulo(t, pool)
	tenant, mensagem := mensagemRecebida(t, pool)
	receberWhatsApp(t, pool, tenant, mensagem)
	b := baixadorDe(m, metaFalsa(t, pngMinimo))
	b.busca.token = func(context.Context, pgtype.UUID) (string, error) { return "token-errado", nil }

	if err := b.Work(t.Context(), job(tenant, mensagem, time.Now(), 1)); err == nil {
		t.Fatal("falha da Meta devolveu nil: o River não tentaria de novo")
	}
	if md := estado(t, pool, tenant, mensagem); md.Estado != estadoBaixando {
		t.Fatalf("estado = %s, quero baixando", md.Estado)
	}
	if err := b.Work(t.Context(), job(tenant, mensagem, time.Now().Add(-8*24*time.Hour), 2)); err != nil {
		t.Fatal(err)
	}
	if md := estado(t, pool, tenant, mensagem); md.Estado != estadoIndisponivel {
		t.Fatalf("estado = %s, quero indisponivel", md.Estado)
	}
	if w := pedir(t, m, tenant, mensagem, ""); w.Code != http.StatusConflict {
		t.Fatalf("indisponível: status %d, quero 409", w.Code)
	}
}

// Reentrega do webhook não cria segunda mídia nem segundo download.
func TestReceber_ReentregaNaoDuplica(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, mensagem := mensagemRecebida(t, pool)
	receberWhatsApp(t, pool, tenant, mensagem)
	receberWhatsApp(t, pool, tenant, mensagem)

	var jobs int
	err := pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'midia.baixar' AND args->>'mensagem_id' = $1`,
		mensagem.String()).Scan(&jobs)
	if err != nil || jobs != 1 {
		t.Fatalf("jobs = %d, %v; quero 1", jobs, err)
	}
}
