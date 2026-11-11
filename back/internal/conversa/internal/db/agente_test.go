package db_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 018: as queries que o agente usa na conversa nunca leem nem gravam a conversa de outro tenant.

func preparar(t *testing.T) (pgx.Tx, *db.Queries) {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	return tx, db.New(tx)
}

// conversaComEntrada cria tenant, contato e conversa com a janela aberta e uma mensagem recebida.
func conversaComEntrada(t *testing.T, tx pgx.Tx) (tenant, conversa pgtype.UUID) {
	t.Helper()
	err := tx.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('agente') RETURNING id),
		ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', uuidv7()::text, 'Ana' FROM tn
			RETURNING tenant_id, id),
		cv AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, janela_aberta_ate)
			SELECT tenant_id, id, 'whatsapp', now(), now() + interval '1 day' FROM ct RETURNING tenant_id, id)
		INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em, autor)
		SELECT tenant_id, id, 'whatsapp', 'wamid.' || uuidv7(), 'entrada', 'text', '{"text": {"body": "oi"}}', 'recebida',
			now() - interval '1 minute', 'cliente' FROM cv
		RETURNING tenant_id, conversa_id`).Scan(&tenant, &conversa)
	if err != nil {
		t.Fatal(err)
	}
	return tenant, conversa
}

func uuid(t *testing.T, tx pgx.Tx) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := tx.QueryRow(t.Context(), `SELECT uuidv7()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestAgenteNaConversaIsolamentoDeTenant(t *testing.T) {
	tx, q := preparar(t)
	a, conversa := conversaComEntrada(t, tx)
	b, _ := conversaComEntrada(t, tx)

	if _, err := q.ContextoDoAgente(t.Context(), db.ContextoDoAgenteParams{TenantID: b, ID: conversa}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B não lê o contexto da conversa do A: %v", err)
	}
	if _, err := q.VerResumo(t.Context(), db.VerResumoParams{TenantID: b, ID: conversa}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B não lê o resumo do A: %v", err)
	}
	if ms, err := q.UltimasMensagens(t.Context(), db.UltimasMensagensParams{TenantID: b, ConversaID: conversa, Limite: 20}); err != nil || len(ms) != 0 {
		t.Fatalf("tenant B não lê as mensagens do A: %v %v", ms, err)
	}
	antes := pgtype.Timestamptz{Time: time.Now().Add(-time.Hour), Valid: true}
	if ok, err := q.ExisteEntradaDepois(t.Context(), db.ExisteEntradaDepoisParams{TenantID: b, ConversaID: conversa, Instante: antes}); err != nil || ok {
		t.Fatalf("tenant B não vê entrada do A: %v %v", ok, err)
	}
	if n, err := q.GravarResumo(t.Context(), db.GravarResumoParams{TenantID: b, ID: conversa, Resumo: "x", Compromissos: []byte(`[]`)}); err != nil || n != 0 {
		t.Fatalf("tenant B não grava resumo no A: %d %v", n, err)
	}
	envio := db.InserirEnviandoDaIAParams{TenantID: b, ConversaID: conversa, Tipo: "text",
		Conteudo: []byte(`{"text": {"body": "olá"}}`), ChaveIdempotencia: uuid(t, tx)}
	if _, err := q.InserirEnviandoDaIA(t.Context(), envio); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B não envia na conversa do A: %v", err)
	}
	envio.TenantID = a
	if _, err := q.InserirEnviandoDaIA(t.Context(), envio); err != nil {
		t.Fatalf("tenant A envia na própria conversa: %v", err)
	}
	if ss, err := q.UltimasSaidas(t.Context(), db.UltimasSaidasParams{TenantID: b, ConversaID: conversa}); err != nil || len(ss) != 0 {
		t.Fatalf("tenant B não lê as saídas do A: %v %v", ss, err)
	}
}

func TestContextoEResumoDoAgente(t *testing.T) {
	tx, q := preparar(t)
	a, conversa := conversaComEntrada(t, tx)

	c, err := q.ContextoDoAgente(t.Context(), db.ContextoDoAgenteParams{TenantID: a, ID: conversa})
	if err != nil || c.Atendimento != "ia" || c.ContatoNome != "Ana" || !c.UltimaEntradaID.Valid ||
		!c.UltimaEntradaIDExterno.Valid || c.Resumo != "" || string(c.Compromissos) != "[]" {
		t.Fatalf("contexto: %+v %v", c, err)
	}
	if n, err := q.GravarResumo(t.Context(), db.GravarResumoParams{TenantID: a, ID: conversa, Resumo: "Quer revisar a aposentadoria.",
		Compromissos: []byte(`["mandar a carta de concessão"]`)}); err != nil || n != 1 {
		t.Fatalf("gravar resumo: %d %v", n, err)
	}
	r, err := q.VerResumo(t.Context(), db.VerResumoParams{TenantID: a, ID: conversa})
	if err != nil || r.Resumo != "Quer revisar a aposentadoria." || !r.ResumoEm.Valid {
		t.Fatalf("ver resumo: %+v %v", r, err)
	}
	agora := pgtype.Timestamptz{Time: time.Now(), Valid: true}
	if ok, err := q.ExisteEntradaDepois(t.Context(), db.ExisteEntradaDepoisParams{TenantID: a, ConversaID: conversa, Instante: agora}); err != nil || ok {
		t.Fatalf("nenhuma entrada depois de agora: %v %v", ok, err)
	}
}

func TestInserirEnviandoDaIASoNaIAComJanela(t *testing.T) {
	tx, q := preparar(t)
	a, conversa := conversaComEntrada(t, tx)
	envio := db.InserirEnviandoDaIAParams{TenantID: a, ConversaID: conversa, Tipo: "text",
		Conteudo: []byte(`{"text": {"body": "olá"}}`), ChaveIdempotencia: uuid(t, tx)}
	if _, err := q.InserirEnviandoDaIA(t.Context(), envio); err != nil {
		t.Fatal(err)
	}
	if _, err := q.InserirEnviandoDaIA(t.Context(), envio); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a mesma chave não grava duas vezes: %v", err)
	}
	if ids, err := q.PassarAoHumano(t.Context(), db.PassarAoHumanoParams{TenantID: a, ID: conversa, Motivo: pgtype.Text{String: "pediu pessoa", Valid: true}}); err != nil || len(ids) != 1 {
		t.Fatalf("passar ao humano: %v %v", ids, err)
	}
	envio.ChaveIdempotencia = uuid(t, tx)
	if _, err := q.InserirEnviandoDaIA(t.Context(), envio); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("fora da IA o agente não envia: %v", err)
	}
	saidas, err := q.UltimasSaidas(t.Context(), db.UltimasSaidasParams{TenantID: a, ConversaID: conversa})
	if err != nil || len(saidas) != 1 {
		t.Fatalf("uma saída: %v %v", saidas, err)
	}
}

// canalCaiu lê o canal_caiu do contexto da conversa.
func canalCaiu(t *testing.T, q *db.Queries, tenant, conversa pgtype.UUID) bool {
	t.Helper()
	c, err := q.ContextoDoAgente(t.Context(), db.ContextoDoAgenteParams{TenantID: tenant, ID: conversa})
	if err != nil {
		t.Fatal(err)
	}
	return c.CanalCaiu
}

func exec(t *testing.T, tx pgx.Tx, sql string, args ...any) {
	t.Helper()
	if _, err := tx.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// Cenário 3: o agente não responde por canal caído, nem por canal que não acha (inclusive o de outro tenant).
func TestContextoCanalCaiu(t *testing.T) {
	tx, q := preparar(t)
	a, conversa := conversaComEntrada(t, tx)
	b, _ := conversaComEntrada(t, tx)

	if !canalCaiu(t, q, a, conversa) {
		t.Fatal("conversa do WhatsApp sem número achado conta como caída")
	}
	var numeroB, numeroA pgtype.UUID
	const numero = `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		SELECT $1, 'waba', p, sha256(p::bytea), sha256(p::bytea) FROM (SELECT uuidv7()::text AS p) n RETURNING id`
	if err := tx.QueryRow(t.Context(), numero, b).Scan(&numeroB); err != nil {
		t.Fatal(err)
	}
	exec(t, tx, `UPDATE conversas SET canal_whatsapp_id = $2 WHERE id = $1`, conversa, numeroB)
	if !canalCaiu(t, q, a, conversa) {
		t.Fatal("número de outro tenant não vale como canal da conversa")
	}
	if err := tx.QueryRow(t.Context(), numero, a).Scan(&numeroA); err != nil {
		t.Fatal(err)
	}
	exec(t, tx, `UPDATE conversas SET canal_whatsapp_id = $2 WHERE id = $1`, conversa, numeroA)
	if canalCaiu(t, q, a, conversa) {
		t.Fatal("número do tenant no ar")
	}
	exec(t, tx, `UPDATE canais_whatsapp SET caiu_em = now() WHERE id = $1`, numeroA)
	if !canalCaiu(t, q, a, conversa) {
		t.Fatal("número com caiu_em conta como caído")
	}

	exec(t, tx, `UPDATE conversas SET canal = 'instagram', canal_whatsapp_id = NULL WHERE id = $1`, conversa)
	const conta = `INSERT INTO canais_instagram (tenant_id, ig_conta_id) VALUES ($1, uuidv7()::text)`
	exec(t, tx, conta, b)
	if !canalCaiu(t, q, a, conversa) {
		t.Fatal("a conta do Instagram de outro tenant não vale")
	}
	exec(t, tx, conta, a)
	if canalCaiu(t, q, a, conversa) {
		t.Fatal("conta do Instagram do tenant no ar")
	}
	exec(t, tx, `UPDATE canais_instagram SET caiu_em = now() WHERE tenant_id = $1`, a)
	if !canalCaiu(t, q, a, conversa) {
		t.Fatal("conta do Instagram com caiu_em conta como caída")
	}
}

func TestAtendimentoDaConversa(t *testing.T) {
	tx, q := preparar(t)
	a, conversa := conversaComEntrada(t, tx)
	b, _ := conversaComEntrada(t, tx)
	if _, err := q.AtendimentoDaConversa(t.Context(), db.AtendimentoDaConversaParams{TenantID: b, ID: conversa}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B não lê o atendimento do A: %v", err)
	}
	if at, err := q.AtendimentoDaConversa(t.Context(), db.AtendimentoDaConversaParams{TenantID: a, ID: conversa}); err != nil || at != "ia" {
		t.Fatalf("atendimento do A: %q %v", at, err)
	}
}
