package orquestrador

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 057-A, "Dados": pedido idempotente por mensagem, proposta só de quem pediu e só do tenant dela, aceitar e
// recusar só a aberta, expirar a aberta de mais de 7 dias.
func TestPropostaInterna_TenantPessoaEDecisao(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	scan := func(sql string, args ...any) pgtype.UUID {
		t.Helper()
		var id pgtype.UUID
		if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return id
	}
	pessoa := func(tenant pgtype.UUID) pgtype.UUID {
		return scan(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@t.br', 'Ana', 'atendente', 'x') RETURNING id`, tenant)
	}
	novoID := func() pgtype.UUID { return scan(`SELECT uuidv7()`) }

	tenantA := scan(`INSERT INTO tenants (nome) VALUES ('A 057') RETURNING id`)
	tenantB := scan(`INSERT INTO tenants (nome) VALUES ('B 057') RETURNING id`)
	ana, beto := pessoa(tenantA), pessoa(tenantA)
	conversa, mensagem := novoID(), novoID()

	pedido, err := q.CriarPedidoInterno(ctx, db.CriarPedidoInternoParams{
		TenantID: tenantA, UsuarioID: ana, ConversaID: conversa, MensagemID: mensagem})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.CriarPedidoInterno(ctx, db.CriarPedidoInternoParams{
		TenantID: tenantA, UsuarioID: ana, ConversaID: conversa, MensagemID: mensagem}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("pedido repetido = %v, quer pgx.ErrNoRows", err)
	}
	fechar := func(resultado string) {
		t.Helper()
		if err := q.FecharPedidoInterno(ctx, db.FecharPedidoInternoParams{
			Dominio: pgtype.Text{String: "tarefas", Valid: true}, Resultado: resultado,
			Ferramentas: []string{"criar_tarefa_pela_conversa"}, CustoCentavos: 3, TenantID: tenantA, ID: pedido.ID}); err != nil {
			t.Fatal(err)
		}
	}
	fechar("propos")
	fechar("falhou") // repetir não troca o resultado
	var resultado string
	if err := pool.QueryRow(ctx, `SELECT resultado FROM pedidos_agente_interno WHERE tenant_id = $1 AND id = $2`,
		tenantA, pedido.ID).Scan(&resultado); err != nil || resultado != "propos" {
		t.Fatalf("resultado = %q, %v", resultado, err)
	}

	criar := func(status string, tarefa pgtype.UUID) db.PropostasAgenteInterno {
		t.Helper()
		p, err := q.CriarPropostaInterna(ctx, db.CriarPropostaInternaParams{
			TenantID: tenantA, PedidoID: pedido.ID, UsuarioID: ana, ConversaID: conversa, Status: status,
			Rascunho: []byte(`{"descricao":"Ligar para o cliente"}`), Faltando: []string{"prazo"}, TarefaID: tarefa})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	aberta := criar("aberta", pgtype.UUID{})
	if aberta.Status != "aberta" || aberta.DecididaEm.Valid {
		t.Fatalf("aberta = %+v", aberta)
	}
	if direta := criar("aceita", novoID()); !direta.DecididaEm.Valid || !direta.TarefaID.Valid {
		t.Fatalf("criada já aceita = %+v", direta)
	}

	para := func(tenant, usuario pgtype.UUID) db.BuscarPropostaInternaParams {
		return db.BuscarPropostaInternaParams{TenantID: tenant, ID: aberta.ID, UsuarioID: usuario}
	}
	if _, err := q.BuscarPropostaInterna(ctx, para(tenantB, ana)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B viu a proposta do A: %v", err)
	}
	if _, err := q.BuscarPropostaInterna(ctx, para(tenantA, beto)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("outra pessoa viu a proposta: %v", err)
	}
	if _, err := q.RecusarPropostaInterna(ctx, db.RecusarPropostaInternaParams(para(tenantB, ana))); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B recusou a proposta do A: %v", err)
	}
	tarefa := novoID()
	aceitar := func(usuario pgtype.UUID) (db.PropostasAgenteInterno, error) {
		return q.AceitarPropostaInterna(ctx, db.AceitarPropostaInternaParams{
			TarefaID: tarefa, Rascunho: []byte(`{"descricao":"Ligar","prazo":"2026-11-20T00:00:00Z"}`),
			TenantID: tenantA, ID: aberta.ID, UsuarioID: usuario})
	}
	if _, err := aceitar(beto); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("outra pessoa aceitou: %v", err)
	}
	p, err := aceitar(ana)
	if err != nil || p.Status != "aceita" || p.TarefaID != tarefa || len(p.Faltando) != 0 || !p.DecididaEm.Valid {
		t.Fatalf("aceitar = %+v, %v", p, err)
	}
	if _, err := aceitar(ana); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("aceitar de novo = %v, quer pgx.ErrNoRows", err)
	}
	if _, err := q.RecusarPropostaInterna(ctx, db.RecusarPropostaInternaParams(para(tenantA, ana))); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("recusou a aceita: %v", err)
	}
	if v, err := q.TravarPropostaInterna(ctx, db.TravarPropostaInternaParams(para(tenantA, ana))); err != nil || v.TarefaID != tarefa {
		t.Fatalf("travar a aceita = %+v, %v", v, err)
	}

	velha := criar("aberta", pgtype.UUID{})
	nova := criar("aberta", pgtype.UUID{})
	if _, err := pool.Exec(ctx, `UPDATE propostas_agente_interno SET criada_em = now() - interval '8 days'
		WHERE tenant_id = $1 AND id = $2`, tenantA, velha.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := q.ExpirarPropostasInternas(ctx, 1000); err != nil {
		t.Fatal(err)
	}
	for id, quer := range map[pgtype.UUID]string{velha.ID: "expirada", nova.ID: "aberta"} {
		v, err := q.BuscarPropostaInterna(ctx, db.BuscarPropostaInternaParams{TenantID: tenantA, ID: id, UsuarioID: ana})
		if err != nil || v.Status != quer {
			t.Fatalf("status = %q, quer %q (%v)", v.Status, quer, err)
		}
	}
}
