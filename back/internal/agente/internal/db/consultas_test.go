package db_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 021: uma consulta aberta por conversa, transições só do estado de origem, o tenant A nunca lê nem mexe na do B,
// duas respostas ao mesmo tempo têm um vencedor e a cobrança sai uma vez por dia, no máximo 3.

func abrirConsulta(t *testing.T, q *db.Queries, tenant, conversa pgtype.UUID) (db.Consulta, error) {
	t.Helper()
	return q.AbrirConsulta(t.Context(), db.AbrirConsultaParams{
		TenantID: tenant, ConversaID: conversa, Tipo: "agendamento", Titulo: "Remarcar", Situacao: "Cliente quer sexta",
		Falta: "Pode sexta?", Origem: "agente", Falas: []byte(`[]`),
	})
}

// consultaAberta cria a conversa no tenant e abre a consulta nela.
func consultaAberta(t *testing.T, tx pgx.Tx, q *db.Queries, tenant pgtype.UUID) db.Consulta {
	t.Helper()
	conversa, _ := gatilho(t, tx, tenant)
	c, err := abrirConsulta(t, q, tenant, conversa)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func evento(t *testing.T, q *db.Queries, p db.InserirEventoConsultaParams) pgtype.UUID {
	t.Helper()
	id, err := q.InserirEventoConsulta(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// semLinha exige pgx.ErrNoRows: perdeu a corrida, estado de origem errado ou consulta de outro tenant.
func semLinha(t *testing.T, onde string, err error) {
	t.Helper()
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("%s: quero sem linha, veio %v", onde, err)
	}
}

func texto(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func TestUmaConsultaAbertaPorConversa(t *testing.T) {
	tx, q, a, _ := preparar(t)
	primeira := consultaAberta(t, tx, q, a)
	conversa := primeira.ConversaID
	if primeira.Status != "aguardando_equipe" || primeira.Cobrancas != 0 || primeira.FechadaEm.Valid {
		t.Fatalf("nasce esperando a equipe: %+v", primeira)
	}
	_, err := abrirConsulta(t, q, a, conversa)
	semLinha(t, "segunda aberta na mesma conversa", err)
	_, err = q.ResponderConsulta(t.Context(), db.ResponderConsultaParams{TenantID: a, ID: primeira.ID, StatusNovo: "aguardando_cliente"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = abrirConsulta(t, q, a, conversa)
	semLinha(t, "aguardando o cliente ainda é aberta", err)
	aberta, err := q.VerConsultaAberta(t.Context(), db.VerConsultaAbertaParams{TenantID: a, ConversaID: conversa})
	if err != nil || aberta.ID != primeira.ID {
		t.Fatalf("a aberta é a primeira: %+v %v", aberta, err)
	}
	if _, err := q.FecharConsulta(t.Context(), db.FecharConsultaParams{TenantID: a, ID: primeira.ID, StatusNovo: "cancelada"}); err != nil {
		t.Fatal(err)
	}
	segunda, err := abrirConsulta(t, q, a, conversa)
	if err != nil {
		t.Fatalf("fechada a primeira, abre outra: %v", err)
	}
	lista, err := q.ListarConsultasDaConversa(t.Context(), db.ListarConsultasDaConversaParams{TenantID: a, ConversaID: conversa})
	if err != nil || len(lista) != 2 || lista[0].ID != segunda.ID || lista[1].ID != primeira.ID {
		t.Fatalf("a aberta primeiro, depois a fechada: %+v %v", lista, err)
	}
}

// Cenários 5, 8 e 11: cada transição só sai do estado de origem; fechar grava fechada_em.
func TestTransicoesDaConsulta(t *testing.T) {
	tx, q, a, _ := preparar(t)
	c := consultaAberta(t, tx, q, a)
	ctx, id := t.Context(), c.ID
	responder := func(status string) (db.Consulta, error) {
		return q.ResponderConsulta(ctx, db.ResponderConsultaParams{TenantID: a, ID: id, StatusNovo: status})
	}
	atualizar := func() (db.Consulta, error) {
		return q.AtualizarConsulta(ctx, db.AtualizarConsultaParams{TenantID: a, ID: id})
	}
	_, err := atualizar()
	semLinha(t, "atualizar sem esperar o cliente", err)
	if r, err := responder("aguardando_cliente"); err != nil || r.Status != "aguardando_cliente" || r.FechadaEm.Valid {
		t.Fatalf("preciso do cliente: %+v %v", r, err)
	}
	_, err = responder("resolvida")
	semLinha(t, "responder o que espera o cliente", err)
	if _, err := tx.Exec(ctx, `UPDATE consultas SET aguardando_desde = now() - interval '2 days' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if r, err := atualizar(); err != nil || r.Status != "aguardando_equipe" || !r.AguardandoDesde.Time.Equal(c.AguardandoDesde.Time) {
		t.Fatalf("atualizar volta à equipe e recomeça a espera: %+v %v", r, err)
	}
	if r, err := responder("assumida"); err != nil || r.Status != "assumida" || !r.FechadaEm.Valid {
		t.Fatalf("assumir fecha: %+v %v", r, err)
	}
	_, err = q.FecharConsulta(ctx, db.FecharConsultaParams{TenantID: a, ID: id, StatusNovo: "resolvida"})
	semLinha(t, "fechar a já fechada", err)
	_, err = q.VerConsultaAberta(ctx, db.VerConsultaAbertaParams{TenantID: a, ConversaID: c.ConversaID})
	semLinha(t, "assumida não é aberta", err)
}

func TestConsultaIsoladaPorTenant(t *testing.T) {
	tx, q, a, b := preparar(t)
	c := consultaAberta(t, tx, q, a)
	ev := evento(t, q, db.InserirEventoConsultaParams{TenantID: a, ConsultaID: c.ID, Tipo: "aberta", Quem: "agente"})
	ctx, ids := t.Context(), []pgtype.UUID{c.ID}
	_, err := q.VerConsulta(ctx, db.VerConsultaParams{TenantID: b, ID: c.ID})
	semLinha(t, "B lê a consulta do A", err)
	_, err = q.VerConsultaAberta(ctx, db.VerConsultaAbertaParams{TenantID: b, ConversaID: c.ConversaID})
	semLinha(t, "B vê a aberta do A", err)
	_, err = q.VerEventoConsulta(ctx, db.VerEventoConsultaParams{TenantID: b, ID: ev})
	semLinha(t, "B lê o evento do A", err)
	_, err = q.ResponderConsulta(ctx, db.ResponderConsultaParams{TenantID: b, ID: c.ID, StatusNovo: "resolvida"})
	semLinha(t, "B responde a do A", err)
	_, err = q.FecharConsulta(ctx, db.FecharConsultaParams{TenantID: b, ID: c.ID, StatusNovo: "cancelada"})
	semLinha(t, "B fecha a do A", err)
	_, err = q.AtualizarConsulta(ctx, db.AtualizarConsultaParams{TenantID: b, ID: c.ID})
	semLinha(t, "B atualiza a do A", err)
	if l, err := q.ListarConsultasDaConversa(ctx, db.ListarConsultasDaConversaParams{TenantID: b, ConversaID: c.ConversaID}); err != nil || len(l) != 0 {
		t.Fatalf("B lista as do A: %v %v", l, err)
	}
	if l, err := q.ListarEventosDasConsultas(ctx, db.ListarEventosDasConsultasParams{TenantID: b, ConsultaIds: ids}); err != nil || len(l) != 0 {
		t.Fatalf("B lista os eventos do A: %v %v", l, err)
	}
	if l, err := q.ListarEventosDasConsultas(ctx, db.ListarEventosDasConsultasParams{TenantID: a, ConsultaIds: ids}); err != nil || len(l) != 1 {
		t.Fatalf("A lista o próprio evento: %v %v", l, err)
	}
}

// As FKs compostas barram o B de gravar evento ou abrir turno com a consulta do A.
func TestConsultaDoOutroTenantNaoServe(t *testing.T) {
	tx, q, a, b := preparar(t)
	c := consultaAberta(t, tx, q, a)
	ev := evento(t, q, db.InserirEventoConsultaParams{TenantID: a, ConsultaID: c.ID, Tipo: "aberta", Quem: "agente"})
	ctx := t.Context()
	if _, err := tx.Exec(ctx, "SAVEPOINT s"); err != nil {
		t.Fatal(err)
	}
	if _, err := q.InserirEventoConsulta(ctx, db.InserirEventoConsultaParams{TenantID: b, ConsultaID: c.ID, Tipo: "aberta", Quem: "sistema"}); err == nil {
		t.Fatal("B grava evento na consulta do A")
	}
	if _, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT s"); err != nil {
		t.Fatal(err)
	}
	if _, err := q.AbrirTurnoDaConsulta(ctx, db.AbrirTurnoDaConsultaParams{TenantID: b, ConversaID: c.ConversaID, EventoConsultaID: ev}); err == nil {
		t.Fatal("B abre turno com o evento do A")
	}
}

// Cenário 7: um turno por resposta; a retentativa retoma o aberto e o fechado não abre outro.
func TestEventosETurnoDaResposta(t *testing.T) {
	tx, q, a, _ := preparar(t)
	c := consultaAberta(t, tx, q, a)
	usuario := admin(t, tx, a)
	evento(t, q, db.InserirEventoConsultaParams{TenantID: a, ConsultaID: c.ID, Tipo: "aberta", Quem: "agente"})
	resposta := evento(t, q, db.InserirEventoConsultaParams{TenantID: a, ConsultaID: c.ID, Tipo: "respondida", Quem: "equipe",
		UsuarioID: usuario, Acao: texto("resolvi"), Texto: texto("Pode sexta às 10h")})
	lidos, err := q.ListarEventosDasConsultas(t.Context(), db.ListarEventosDasConsultasParams{TenantID: a, ConsultaIds: []pgtype.UUID{c.ID}})
	if err != nil || len(lidos) != 2 || lidos[0].Tipo != "aberta" || lidos[1].UsuarioID != usuario {
		t.Fatalf("eventos em ordem, com quem respondeu: %+v %v", lidos, err)
	}
	ev, err := q.VerEventoConsulta(t.Context(), db.VerEventoConsultaParams{TenantID: a, ID: resposta})
	if err != nil || ev.Acao.String != "resolvi" || ev.ConversaID != c.ConversaID || ev.Falta != c.Falta {
		t.Fatalf("o job lê a resposta com a consulta: %+v %v", ev, err)
	}
	p := db.AbrirTurnoDaConsultaParams{TenantID: a, ConversaID: c.ConversaID, EventoConsultaID: resposta}
	turno, err := q.AbrirTurnoDaConsulta(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if retomado, err := q.AbrirTurnoDaConsulta(t.Context(), p); err != nil || retomado != turno {
		t.Fatalf("turno aberto da mesma resposta é retomado: %v %v", retomado, err)
	}
	if fechar(t, q, a, turno) != 1 {
		t.Fatal("o turno da resposta fecha")
	}
	_, err = q.AbrirTurnoDaConsulta(t.Context(), p)
	semLinha(t, "resposta com turno fechado não abre outro", err)
}

// cobrar roda o job e devolve as cobranças das consultas do tenant (o job é de todos os tenants).
func cobrar(t *testing.T, q *db.Queries, tenant pgtype.UUID) []db.CobrarConsultasParadasRow {
	t.Helper()
	rs, err := q.CobrarConsultasParadas(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var minhas []db.CobrarConsultasParadasRow
	for _, r := range rs {
		if r.TenantID == tenant {
			minhas = append(minhas, r)
		}
	}
	return minhas
}

// Cenário 10: a n-ésima cobrança vem n×24 h depois da espera, no máximo 3, e não mexe na data da consulta.
func TestCobrarConsultasParadas(t *testing.T) {
	tx, q, a, _ := preparar(t)
	c := consultaAberta(t, tx, q, a)
	consultaAberta(t, tx, q, a) // recém-aberta: nunca cobrada aqui
	esperando := func(ha string) {
		t.Helper()
		if _, err := tx.Exec(t.Context(), `UPDATE consultas SET aguardando_desde = now() - $2::interval WHERE id = $1`, c.ID, ha); err != nil {
			t.Fatal(err)
		}
	}
	esperando("23 hours")
	if n := cobrar(t, q, a); len(n) != 0 {
		t.Fatalf("antes de 24 h não cobra: %+v", n)
	}
	for i, ha := range []string{"25 hours", "49 hours", "73 hours"} {
		esperando(ha)
		if n := cobrar(t, q, a); len(n) != 1 || n[0].ID != c.ID || n[0].Cobrancas != int16(i+1) {
			t.Fatalf("cobrança %d em %s: %+v", i+1, ha, n)
		}
		if n := cobrar(t, q, a); len(n) != 0 {
			t.Fatalf("cobrança %d sai uma vez só: %+v", i+1, n)
		}
	}
	esperando("30 days")
	if n := cobrar(t, q, a); len(n) != 0 {
		t.Fatalf("no máximo 3: %+v", n)
	}
	depois, err := q.VerConsulta(t.Context(), db.VerConsultaParams{TenantID: a, ID: c.ID})
	if err != nil || !depois.AbertaEm.Time.Equal(c.AbertaEm.Time) {
		t.Fatalf("cobrar não mexe na data: %+v %v", depois, err)
	}
	eventos, err := q.ListarEventosDasConsultas(t.Context(), db.ListarEventosDasConsultasParams{TenantID: a, ConsultaIds: []pgtype.UUID{c.ID}})
	if err != nil || len(eventos) != 3 || eventos[0].Tipo != "cobrada" || eventos[0].Quem != "sistema" {
		t.Fatalf("cada cobrança vira evento do sistema: %+v %v", eventos, err)
	}
}

// Decisão 003 e cenário 6: duas respostas ao mesmo tempo, cada uma na sua conexão; exatamente uma vence.
func TestResponderAoMesmoTempo(t *testing.T) {
	pool := testebanco.Pool(t)
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a := novoTenant(t, tx)
	c := consultaAberta(t, tx, db.New(tx), a)
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	erros := make([]error, 2)
	var wg sync.WaitGroup
	for i, status := range []string{"resolvida", "aguardando_cliente"} {
		wg.Go(func() {
			_, erros[i] = q.ResponderConsulta(t.Context(), db.ResponderConsultaParams{TenantID: a, ID: c.ID, StatusNovo: status})
		})
	}
	wg.Wait()
	perdeu := func(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
	if (erros[0] == nil) == (erros[1] == nil) || (erros[0] != nil && !perdeu(erros[0])) || (erros[1] != nil && !perdeu(erros[1])) {
		t.Fatalf("uma vence e a outra recebe 409: %v", erros)
	}
}
