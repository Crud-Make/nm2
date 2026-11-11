package whatsapp

import (
	"bytes"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// Spec 005: o token de envio de um escritório nunca sai para outro.
func TestCanalDeEnvio_OutroTenantNaoLeNemGrava(t *testing.T) {
	pool := testebanco.Pool(t)
	var a, b pgtype.UUID
	var numero string
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('A'), ('B') RETURNING id)
		SELECT (array_agg(id ORDER BY id))[1], (array_agg(id ORDER BY id))[2], uuidv7()::text FROM t`).Scan(&a, &b, &numero)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(t.Context(), `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		VALUES ($1, 'waba', $2::text, sha256($2::text::bytea), sha256($2::text::bytea))`, a, numero)
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	if n, err := q.GravarToken(t.Context(), db.GravarTokenParams{TokenCifrado: []byte("b"), TenantID: b, PhoneNumberID: numero}); err != nil || len(n) != 0 {
		t.Errorf("B gravou o token no número de A: %d, %v", len(n), err)
	}
	if n, err := q.GravarToken(t.Context(), db.GravarTokenParams{TokenCifrado: []byte("a"), TenantID: a, PhoneNumberID: numero}); err != nil || len(n) != 1 {
		t.Fatalf("A grava o próprio token: %d, %v", len(n), err)
	}
	if c, err := q.CanalDeEnvio(t.Context(), db.CanalDeEnvioParams{TenantID: a}); err != nil || c.PhoneNumberID != numero || !bytes.Equal(c.TokenCifrado, []byte("a")) {
		t.Errorf("A lê o próprio canal: %+v, %v", c, err)
	}
	if _, err := q.CanalDeEnvio(t.Context(), db.CanalDeEnvioParams{TenantID: b}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B leu o canal de A: %v", err)
	}
}

// Spec 012, item 13: o número da conversa só vale dentro do tenant; o id do número de A pedido por B não acha nada.
func TestCanalDeEnvio_NumeroDaConversaSoDoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	var a, b, segundo pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('A'), ('B') RETURNING id),
		ta AS (SELECT min(id::text)::uuid AS a, max(id::text)::uuid AS b FROM t),
		c AS (INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash, token_cifrado, criado_em)
			SELECT ta.a, 'waba', n.p, sha256(n.p::bytea), sha256(n.p::bytea), 'x', n.em
			FROM ta, (VALUES (uuidv7()::text, now() - interval '1 day'), (uuidv7()::text, now())) AS n (p, em)
			RETURNING id, criado_em)
		SELECT ta.a, ta.b, (SELECT id FROM c ORDER BY criado_em DESC LIMIT 1) FROM ta`).Scan(&a, &b, &segundo)
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	padrao, err := q.CanalDeEnvio(t.Context(), db.CanalDeEnvioParams{TenantID: a})
	if err != nil {
		t.Fatal(err)
	}
	daConversa, err := q.CanalDeEnvio(t.Context(), db.CanalDeEnvioParams{TenantID: a, CanalID: segundo})
	if err != nil || daConversa.PhoneNumberID == padrao.PhoneNumberID {
		t.Errorf("com o número da conversa veio o padrão: %+v, %v", daConversa, err)
	}
	if _, err := q.CanalDeEnvio(t.Context(), db.CanalDeEnvioParams{TenantID: b, CanalID: segundo}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B leu o número de A pelo id: %v", err)
	}
}

// Spec 012, item 13: texto e template saem pelo número da conversa; sem número, pelo padrão (o mais antigo).
func TestEnviar_SaiPeloNumeroDaConversa(t *testing.T) {
	e, m, pool := novoEnvio(t)
	esc := novoEscritorio(t, pool, e, true)
	segundo := aleatorio(t)
	var segundoID pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		VALUES ($1, 'waba', $2, $3, $3) RETURNING id`, esc.tenant, segundo, meta.HashToken(aleatorio(t))).Scan(&segundoID)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.GravarToken(t.Context(), esc.tenant, segundo, esc.token); err != nil {
		t.Fatal(err)
	}
	envios := []conversa.Envio{
		{Para: "5511999990001", Texto: "pelo segundo", CanalWhatsappID: segundoID},
		{Para: "5511999990001", Template: &conversa.EnvioTemplate{Nome: "retomar", Idioma: "pt_BR"}, CanalWhatsappID: segundoID},
		{Para: "5511999990001", Texto: "sem número"},
	}
	for _, envio := range envios {
		if _, err := e.Enviar(t.Context(), esc.tenant, envio); err != nil {
			t.Fatalf("enviar %+v: %v", envio, err)
		}
	}
	quero := []string{"/" + segundo + "/messages", "/" + segundo + "/messages", "/" + esc.numero + "/messages"}
	recebidos := m.recebidos()
	if len(recebidos) != len(quero) {
		t.Fatalf("a Meta recebeu %d envios, quero %d", len(recebidos), len(quero))
	}
	for i, p := range recebidos {
		if p.caminho != quero[i] {
			t.Errorf("envio %d foi para %s, quero %s", i, p.caminho, quero[i])
		}
	}
}

// O id de um número de outro escritório não serve de atalho: sem canal no tenant, sem credencial.
func TestEnviar_NumeroDeOutroEscritorioNaoEnvia(t *testing.T) {
	e, m, pool := novoEnvio(t)
	a, b := novoEscritorio(t, pool, e, true), novoEscritorio(t, pool, e, true)
	var deB pgtype.UUID
	if err := pool.QueryRow(t.Context(), "SELECT id FROM canais_whatsapp WHERE tenant_id = $1", b.tenant).Scan(&deB); err != nil {
		t.Fatal(err)
	}
	_, err := e.Enviar(t.Context(), a.tenant, conversa.Envio{Para: "5511999990001", Texto: "x", CanalWhatsappID: deB})
	if !errors.Is(err, meta.ErrSemCredencial) || len(m.recebidos()) != 0 {
		t.Errorf("A pelo número de B: %v e %d chamadas, quero ErrSemCredencial e nenhuma", err, len(m.recebidos()))
	}
}
