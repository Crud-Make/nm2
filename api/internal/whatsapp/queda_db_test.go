package whatsapp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/whatsapp/internal/db"
)

// recusarToken troca a Meta por uma que responde 190 a tudo, inclusive às leituras (GET).
func recusarToken(t *testing.T, e *Envio) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		if _, err := io.WriteString(w, `{"error":{"code":190,"message":"Access token has expired"}}`); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	e.http, e.base = srv.Client(), srv.URL
}

// segundoNumero dá ao escritório mais um número com token e devolve os dois canais, o que já havia e o novo.
func segundoNumero(t *testing.T, pool *pgxpool.Pool, e *Envio, esc escritorio) (primeiro, segundo pgtype.UUID) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), `SELECT id FROM canais_whatsapp WHERE tenant_id = $1`, esc.tenant).Scan(&primeiro); err != nil {
		t.Fatal(err)
	}
	numero := aleatorio(t)
	err := pool.QueryRow(t.Context(), `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash, numero_exibido)
		VALUES ($1, 'waba', $2, $3, $3, '+55 71 3000-0002') RETURNING id`, esc.tenant, numero, meta.HashToken(aleatorio(t))).Scan(&segundo)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.GravarToken(t.Context(), esc.tenant, numero, esc.token); err != nil {
		t.Fatal(err)
	}
	return primeiro, segundo
}

// Spec 007, item 5: com dois números no escritório, o token recusado marca e avisa só o número que o usou.
func TestQueda_SoDoNumeroQueFalhou(t *testing.T) {
	casos := []struct {
		nome    string
		segundo bool // o número que falha é o segundo; senão, o padrão
		chamar  func(e *Envio, tenant, segundo pgtype.UUID) error
	}{
		{"envio", true, func(e *Envio, tenant, segundo pgtype.UUID) error {
			_, err := e.Enviar(t.Context(), tenant, conversa.Envio{Para: "5511999990001", Texto: "oi", CanalWhatsappID: segundo})
			return err
		}},
		{"digitando", true, func(e *Envio, tenant, segundo pgtype.UUID) error {
			return e.Digitando(t.Context(), tenant, segundo, "wamid.1")
		}},
		{"templates", false, func(e *Envio, tenant, _ pgtype.UUID) error {
			return NovoTemplates(e.pool, e).Sincronizar(t.Context(), tenant)
		}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e, _, pool := novoEnvio(t)
			esc := novoEscritorio(t, pool, e, true)
			primeiro, segundo := segundoNumero(t, pool, e, esc)
			caiu, inteiro := primeiro, segundo
			if c.segundo {
				caiu, inteiro = segundo, primeiro
			}
			recusarToken(t, e)
			if err := c.chamar(e, esc.tenant, segundo); !meta.AcessoVencido(err) {
				t.Fatalf("erro = %v, quero o 190", err)
			}
			if n := avisosAbertos(t, pool, esc.tenant, "conexao_caiu", caiu); n != 1 {
				t.Errorf("avisos do número que falhou = %d, quero 1", n)
			}
			if n := avisosAbertos(t, pool, esc.tenant, "conexao_caiu", inteiro); n != 0 {
				t.Errorf("avisos do outro número = %d, quero 0", n)
			}
			var marcados []pgtype.UUID
			err := pool.QueryRow(t.Context(), `SELECT array_agg(id) FROM canais_whatsapp WHERE tenant_id = $1 AND caiu_em IS NOT NULL`, esc.tenant).Scan(&marcados)
			if err != nil || len(marcados) != 1 || marcados[0] != caiu {
				t.Errorf("números caídos = %v (%v), quero só %v", marcados, err, caiu)
			}
			// O cartão de Conexões mostra o número que caiu, mesmo não sendo o mais antigo: é dele o token a trocar.
			s, err := e.Situacao(t.Context(), esc.tenant)
			if err != nil || s.CaiuEm.IsZero() || c.segundo && s.Conta != "+55 71 3000-0002" {
				t.Errorf("cartão = %+v (%v), quero o número que caiu", s, err)
			}
		})
	}
}

// O job de 30 min não chama a Meta com o token vencido do número que ele usa, mesmo com outro número inteiro.
func TestCanaisComToken_NumeroDosTemplatesCaido(t *testing.T) {
	e, _, pool := novoEnvio(t)
	esc := novoEscritorio(t, pool, e, true)
	segundoNumero(t, pool, e, esc)
	recusarToken(t, e)
	if err := NovoTemplates(pool, e).Sincronizar(t.Context(), esc.tenant); !meta.AcessoVencido(err) {
		t.Fatalf("erro = %v, quero o 190", err)
	}
	canais, err := db.New(pool).CanaisComToken(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range canais {
		if c.TenantID == esc.tenant {
			t.Error("o escritório com o número dos templates caído entrou na rodada")
		}
	}
}
