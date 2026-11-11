package migrations

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// esquemaIsolado cria um schema só do teste (apagado no fim) e devolve a URL que o usa: as migrations param na
// versão que o teste quiser sem esbarrar nos outros pacotes, que migram o banco de teste inteiro.
func esquemaIsolado(t *testing.T) string {
	t.Helper()
	base := bancoDeTeste(t)
	nome := fmt.Sprintf("teste_numero_%d", time.Now().UnixNano())
	conn, err := pgx.Connect(t.Context(), base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(t.Context(), "CREATE SCHEMA "+nome); err != nil {
		t.Fatalf("criar schema: %v", err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		if _, err := conn.Exec(ctx, "DROP SCHEMA "+nome+" CASCADE"); err != nil {
			t.Errorf("apagar schema: %v", err)
		}
		_ = conn.Close(ctx) // fechar no fim do teste é só limpeza
	})

	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", nome)
	u.RawQuery = q.Encode()
	return u.String()
}

func conectar(t *testing.T, url string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) }) // fechar no fim do teste é só limpeza
	return conn
}

func provedorDeTeste(t *testing.T, url string) *goose.Provider {
	t.Helper()
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	db := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = db.Close() }) // fechar no fim do teste é só limpeza
	provedor, err := goose.NewProvider(goose.DialectPostgres, db, arquivos)
	if err != nil {
		t.Fatal(err)
	}
	return provedor
}

// inserir roda um INSERT ... RETURNING id e devolve o id.
func inserir(t *testing.T, conn *pgx.Conn, sql string, args ...any) string {
	t.Helper()
	var id string
	if err := conn.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return id
}

const (
	sqlTenant = "INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id"
	sqlNumero = `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash, criado_em,
                  token_cifrado) VALUES ($1, 'waba', $2, $3, '\x00', $4, $5) RETURNING id`
	sqlContato = "INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, $2, $3) RETURNING id"
	sqlEntrada = `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
                  VALUES ($1, $2, 'whatsapp', $3, 'entrada', 'texto', '{}', 'recebida', $4) RETURNING id`
	sqlWebhook = "INSERT INTO webhooks_whatsapp (tenant_id, canal_id, corpo) VALUES ($1, $2, $3) RETURNING id"
	// O mesmo INSERT do GarantirConversa (back/internal/conversa/queries.sql).
	sqlGarantir = `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, canal_whatsapp_id)
                   VALUES ($1, $2, $3, now(), $4)
                   ON CONFLICT (tenant_id, contato_id, canal, canal_whatsapp_id) DO UPDATE SET canal = EXCLUDED.canal
                   RETURNING id`
)

func numero(t *testing.T, conn *pgx.Conn, tenant, phone, criado string, comToken bool) string {
	t.Helper()
	var token []byte
	if comToken {
		token = []byte("cifrado")
	}
	return inserir(t, conn, sqlNumero, tenant, phone, []byte(phone), criado, token)
}

func conversaDe(t *testing.T, conn *pgx.Conn, tenant, canal, idExterno string) string {
	t.Helper()
	contato := inserir(t, conn, sqlContato, tenant, canal, idExterno)
	return inserir(t, conn, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
                             VALUES ($1, $2, $3, now()) RETURNING id`, tenant, contato, canal)
}

// corpoCom é o webhook de mensagem recebida como a Meta manda, só com o que o backfill procura (o wamid).
func corpoCom(wamid string) []byte {
	return fmt.Appendf(nil, `{"entry":[{"changes":[{"value":{"messages":[{"id":%q,"type":"text"}]}}]}]}`, wamid)
}

type backfillEsperado map[string]*string // conversa -> número (nil: sem número)

func conferirNumeros(t *testing.T, conn *pgx.Conn, esperado backfillEsperado) {
	t.Helper()
	for conversa, quer := range esperado {
		var tem *string
		err := conn.QueryRow(t.Context(), "SELECT canal_whatsapp_id::text FROM conversas WHERE id = $1", conversa).Scan(&tem)
		if err != nil {
			t.Fatal(err)
		}
		if (tem == nil) != (quer == nil) || (tem != nil && *tem != *quer) {
			t.Errorf("conversa %s: número %v, queria %v", conversa, valor(tem), valor(quer))
		}
	}
}

func valor(s *string) string {
	if s == nil {
		return "nulo"
	}
	return *s
}

// semearBackfill monta, na versão 45, um escritório com 1 número (WhatsApp e Instagram) e outro com 2.
func semearBackfill(t *testing.T, conn *pgx.Conn) backfillEsperado {
	t.Helper()
	tA := inserir(t, conn, sqlTenant)
	nA := numero(t, conn, tA, "pa", "2026-01-01", true)
	convA := conversaDe(t, conn, tA, "whatsapp", "5511")
	inserir(t, conn, sqlEntrada, tA, convA, "wamid.a", "2026-03-01")
	convInsta := conversaDe(t, conn, tA, "instagram", "ig1")

	// Escritório B: o número antigo sem token, o novo com token (o padrão é o novo).
	tB := inserir(t, conn, sqlTenant)
	nB1 := numero(t, conn, tB, "pb1", "2026-01-01", false)
	nB2 := numero(t, conn, tB, "pb2", "2026-02-01", true)
	convB1 := conversaDe(t, conn, tB, "whatsapp", "5521")
	inserir(t, conn, sqlEntrada, tB, convB1, "wamid.b1-antiga", "2026-03-01")
	inserir(t, conn, sqlEntrada, tB, convB1, "wamid.b1-ultima", "2026-03-02")
	inserir(t, conn, sqlWebhook, tB, nB2, corpoCom("wamid.b1-antiga"))
	inserir(t, conn, sqlWebhook, tB, nB1, corpoCom("wamid.b1-ultima"))
	convB2 := conversaDe(t, conn, tB, "whatsapp", "5531")
	inserir(t, conn, sqlEntrada, tB, convB2, "wamid.b2", "2026-03-01")
	// O mesmo wamid num webhook de outro escritório não conta: B2 fica com o padrão de B.
	inserir(t, conn, sqlWebhook, tA, nA, corpoCom("wamid.b2"))

	return backfillEsperado{convA: &nA, convInsta: nil, convB1: &nB1, convB2: &nB2}
}

func TestNumeroEEtiquetas_Backfill(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 45); err != nil {
		t.Fatalf("migrar até a 0045: %v", err)
	}
	esperado := semearBackfill(t, conn)

	if _, err := provedor.Up(ctx); err != nil {
		t.Fatalf("aplicar 0046 e 0047: %v", err)
	}
	conferirNumeros(t, conn, esperado)

	// Down e Up de novo: com uma conversa por contato e canal, o UNIQUE antigo volta e o backfill dá o mesmo.
	if _, err := provedor.DownTo(ctx, 45); err != nil {
		t.Fatalf("desfazer 0047 e 0046: %v", err)
	}
	if _, err := provedor.Up(ctx); err != nil {
		t.Fatalf("reaplicar 0046 e 0047: %v", err)
	}
	conferirNumeros(t, conn, esperado)
}

func TestNumeroEEtiquetas_UmaConversaPorNumero(t *testing.T) {
	url := esquemaIsolado(t)
	ctx := t.Context()
	for i := range 2 {
		if err := Aplicar(ctx, url); err != nil {
			t.Fatalf("execução %d: %v", i+1, err)
		}
	}
	conn := conectar(t, url)

	tenant := inserir(t, conn, sqlTenant)
	n1 := numero(t, conn, tenant, "p1", "2026-01-01", true)
	n2 := numero(t, conn, tenant, "p2", "2026-02-01", true)
	cliente := inserir(t, conn, sqlContato, tenant, "whatsapp", "5511")
	insta := inserir(t, conn, sqlContato, tenant, "instagram", "ig1")

	pelo1 := inserir(t, conn, sqlGarantir, tenant, cliente, "whatsapp", n1)
	pelo2 := inserir(t, conn, sqlGarantir, tenant, cliente, "whatsapp", n2)
	if pelo1 == pelo2 {
		t.Error("o mesmo cliente em dois números devia ter duas conversas")
	}
	if deNovo := inserir(t, conn, sqlGarantir, tenant, cliente, "whatsapp", n1); deNovo != pelo1 {
		t.Errorf("repetir o número 1 criou outra conversa: %s, queria %s", deNovo, pelo1)
	}

	instaA := inserir(t, conn, sqlGarantir, tenant, insta, "instagram", nil)
	if instaB := inserir(t, conn, sqlGarantir, tenant, insta, "instagram", nil); instaB != instaA {
		t.Errorf("Instagram (número nulo) duplicou a conversa: %s e %s", instaA, instaB)
	}

	var total int
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM conversas WHERE tenant_id = $1", tenant).Scan(&total); err != nil {
		t.Fatal(err)
	}
	if total != 3 {
		t.Errorf("%d conversas, queria 3 (2 do WhatsApp e 1 do Instagram)", total)
	}
}
