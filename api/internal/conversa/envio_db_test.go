package conversa

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Cenários da spec 005 na camada de banco: 1, 10, 12, 13, 15 e o isolamento entre escritórios.

// assumidaAgora devolve uma conversa com a janela aberta, assumida por um atendente.
func (e escritorio) assumidaAgora(t *testing.T, contato string) (conversa, atendente pgtype.UUID) {
	t.Helper()
	e.receber(t, "whatsapp", contato, "w-"+contato, time.Now())
	conversa = e.todas(t, Filtro{})[0].ID
	e.passarAoHumano(t, conversa)
	atendente = e.atendente(t, "Ana")
	if _, err := db.New(e.pool).AssumirConversa(t.Context(), db.AssumirConversaParams{
		TenantID: e.tenant, ID: conversa, UsuarioID: atendente}); err != nil {
		t.Fatal(err)
	}
	return conversa, atendente
}

func novaChave(t *testing.T, e escritorio) pgtype.UUID {
	t.Helper()
	var chave pgtype.UUID
	if err := e.pool.QueryRow(t.Context(), `SELECT uuidv7()`).Scan(&chave); err != nil {
		t.Fatal(err)
	}
	return chave
}

func (e escritorio) enviando(t *testing.T, conversa, atendente, chave pgtype.UUID) (db.InserirEnviandoRow, error) {
	t.Helper()
	return db.New(e.pool).InserirEnviando(t.Context(), db.InserirEnviandoParams{
		Tipo: "texto", Conteudo: []byte(`{"texto":"oi"}`), EnviadaPor: atendente, ChaveIdempotencia: chave,
		TenantID: e.tenant, ConversaID: conversa,
	})
}

func TestInserirEnviando_MesmaChaveGravaUmaVez(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "551191")
	chave := novaChave(t, e)

	primeira, err := e.enviando(t, conversa, ana, chave)
	if err != nil || primeira.Canal != "whatsapp" {
		t.Fatalf("primeiro envio = %+v, %v; quero gravado no canal da conversa", primeira, err)
	}
	if _, err := e.enviando(t, conversa, ana, chave); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("repetir a chave = %v, quero ErrNoRows", err)
	}
	m, err := db.New(e.pool).MensagemPorChave(t.Context(), db.MensagemPorChaveParams{TenantID: e.tenant, ChaveIdempotencia: chave})
	if err != nil || m.ID != primeira.ID || m.Status != "enviando" || m.IDExterno.Valid {
		t.Fatalf("por chave = %+v, %v; quero a primeira, enviando e sem id da Meta", m, err)
	}
}

func TestInserirEnviando_SoQuemAssumiuComJanelaAberta(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "551192")
	bia := e.atendente(t, "Bia")
	if _, err := e.enviando(t, conversa, bia, novaChave(t, e)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("quem não assumiu enviou: %v", err)
	}
	if err := db.New(e.pool).FecharJanela(t.Context(), db.FecharJanelaParams{TenantID: e.tenant, ID: conversa}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.enviando(t, conversa, ana, novaChave(t, e)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("enviou com a janela fechada: %v", err)
	}
}

func TestEnvio_FalhouRetomaEEnviada(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "551193")
	m, err := e.enviando(t, conversa, ana, novaChave(t, e))
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(e.pool)
	ref := struct{ TenantID, ID pgtype.UUID }{e.tenant, m.ID}
	falhou := db.MarcarFalhouParams{ErroCodigo: pgtype.Int4{Int32: 131000, Valid: true}, ErroMotivo: "Meta fora do ar",
		TenantID: ref.TenantID, ID: ref.ID}
	mudou(t, "falhou", 1)(q.MarcarFalhou(t.Context(), falhou))
	mudou(t, "falhou de novo", 0)(q.MarcarFalhou(t.Context(), falhou))
	mudou(t, "retomar", 1)(q.RetomarFalhou(t.Context(), db.RetomarFalhouParams{Conteudo: []byte(`{}`), TenantID: ref.TenantID, ID: ref.ID}))
	mudou(t, "retomar duas vezes", 0)(q.RetomarFalhou(t.Context(), db.RetomarFalhouParams{Conteudo: []byte(`{}`), TenantID: ref.TenantID, ID: ref.ID}))
	enviada := db.MarcarEnviadaParams{IDExterno: "wamid.1", TenantID: ref.TenantID, ID: ref.ID}
	mudou(t, "enviada", 1)(q.MarcarEnviada(t.Context(), enviada))

	avancar := func(status string) (int64, error) {
		return q.AvancarStatus(t.Context(), db.AvancarStatusParams{Status: status, TenantID: e.tenant,
			Canal: "whatsapp", IDExterno: "wamid.1"})
	}
	mudou(t, "lida", 1)(avancar("lida"))
	mudou(t, "tocada depois de lida", 1)(avancar("tocada"))
	mudou(t, "lida depois de tocada", 0)(avancar("lida"))
}

func TestEnvio_OutroTenantNaoLeNemMuda(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	conversa, ana := a.assumidaAgora(t, "551194")
	chave := novaChave(t, a)
	m, err := a.enviando(t, conversa, ana, chave)
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	if _, err := b.enviando(t, conversa, ana, novaChave(t, b)); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B gravou na conversa de A: %v", err)
	}
	if _, err := q.MensagemPorChave(t.Context(), db.MensagemPorChaveParams{TenantID: b.tenant, ChaveIdempotencia: chave}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B leu a mensagem de A pela chave: %v", err)
	}
	mudou(t, "B marca falhou", 0)(q.MarcarFalhou(t.Context(), db.MarcarFalhouParams{ErroMotivo: "x", TenantID: b.tenant, ID: m.ID}))
	mudou(t, "B marca enviada", 0)(q.MarcarEnviada(t.Context(), db.MarcarEnviadaParams{IDExterno: "w", TenantID: b.tenant, ID: m.ID}))
	mudou(t, "B retoma", 0)(q.RetomarFalhou(t.Context(), db.RetomarFalhouParams{Conteudo: []byte(`{}`), TenantID: b.tenant, ID: m.ID}))
	if err := q.FecharJanela(t.Context(), db.FecharJanelaParams{TenantID: b.tenant, ID: conversa}); err != nil {
		t.Fatal(err)
	}
	c, err := q.VerConversa(t.Context(), db.VerConversaParams{TenantID: a.tenant, ID: conversa})
	if err != nil || !c.JanelaAbertaAte.Time.After(time.Now()) {
		t.Errorf("B fechou a janela de A: %v, %v", c.JanelaAbertaAte, err)
	}
	if _, err := q.VerConversa(t.Context(), db.VerConversaParams{TenantID: b.tenant, ID: conversa}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B leu a conversa de A: %v", err)
	}
}

// mudou confere quantas linhas um update condicional mudou.
func mudou(t *testing.T, o string, quero int64) func(int64, error) {
	t.Helper()
	return func(n int64, err error) {
		t.Helper()
		if err != nil || n != quero {
			t.Errorf("%s: %d linhas, %v; quero %d", o, n, err, quero)
		}
	}
}

func TestApagarEco_SoOEcoDoProprioTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	conversa, ana := a.assumidaAgora(t, "551195")
	if _, err := a.enviando(t, conversa, ana, novaChave(t, a)); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	_, err := q.InserirMensagem(t.Context(), db.InserirMensagemParams{TenantID: a.tenant, ConversaID: conversa,
		Canal: "whatsapp", IDExterno: "mid.eco", Direcao: "saida", Tipo: "text", Conteudo: []byte(`{}`),
		Status: "enviada", EnviadaEm: pgtype.Timestamptz{Time: time.Now(), Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	eco := db.ApagarEcoParams{TenantID: b.tenant, Canal: "whatsapp", IDExterno: "mid.eco"}
	mudou(t, "B apaga o eco de A", 0)(q.ApagarEco(t.Context(), eco))
	eco.TenantID = a.tenant
	mudou(t, "A apaga o próprio eco", 1)(q.ApagarEco(t.Context(), eco))
	var restam int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM mensagens WHERE tenant_id = $1 AND direcao = 'saida'`,
		a.tenant).Scan(&restam); err != nil || restam != 1 {
		t.Errorf("restam %d enviadas, %v; quero só a do sistema", restam, err)
	}
}
