package orquestrador

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 057-A, "Dados": pedido idempotente por mensagem, proposta só de quem pediu e só do tenant dela, aceitar e
// recusar só a aberta, expirar a aberta de mais de 7 dias.

type bancoInterno struct {
	pool                        *pgxpool.Pool
	q                           *db.Queries
	tenantA, tenantB, ana, beto pgtype.UUID
	conversa                    pgtype.UUID
	pedido                      db.PedidosAgenteInterno
}

func (b bancoInterno) uuid(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := b.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return id
}

func novoBancoInterno(t *testing.T) bancoInterno {
	t.Helper()
	pool := testebanco.Pool(t)
	b := bancoInterno{pool: pool, q: db.New(pool)}
	b.tenantA = b.uuid(t, `INSERT INTO tenants (nome) VALUES ('A 057') RETURNING id`)
	b.tenantB = b.uuid(t, `INSERT INTO tenants (nome) VALUES ('B 057') RETURNING id`)
	pessoa := `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@t.br', 'Ana', 'atendente', 'x') RETURNING id`
	b.ana, b.beto = b.uuid(t, pessoa, b.tenantA), b.uuid(t, pessoa, b.tenantA)
	b.conversa = b.uuid(t, `SELECT uuidv7()`)
	p, err := b.q.CriarPedidoInterno(t.Context(), db.CriarPedidoInternoParams{
		TenantID: b.tenantA, UsuarioID: b.ana, ConversaID: b.conversa, MensagemID: b.uuid(t, `SELECT uuidv7()`)})
	if err != nil {
		t.Fatal(err)
	}
	b.pedido = p
	return b
}

func (b bancoInterno) proposta(t *testing.T, status string, tarefa pgtype.UUID) db.PropostasAgenteInterno {
	t.Helper()
	p, err := b.q.CriarPropostaInterna(t.Context(), db.CriarPropostaInternaParams{
		TenantID: b.tenantA, PedidoID: b.pedido.ID, UsuarioID: b.ana, ConversaID: b.conversa, Status: status,
		Rascunho: []byte(`{"descricao":"Ligar para o cliente"}`), Faltando: []string{"prazo"}, TarefaID: tarefa, Tipo: tipoTarefa})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPedidoInterno_UmPorMensagemEFechaUmaVez(t *testing.T) {
	b := novoBancoInterno(t)
	ctx := t.Context()
	if _, err := b.q.CriarPedidoInterno(ctx, db.CriarPedidoInternoParams{TenantID: b.tenantA, UsuarioID: b.ana,
		ConversaID: b.conversa, MensagemID: b.pedido.MensagemID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("pedido repetido = %v, quer pgx.ErrNoRows", err)
	}
	for _, resultado := range []string{"propos", "falhou"} { // o segundo fechamento não troca o resultado
		if _, err := b.q.FecharPedidoInterno(ctx, db.FecharPedidoInternoParams{
			Dominio: pgtype.Text{String: "tarefas", Valid: true}, Resultado: resultado,
			Ferramentas: []string{"criar_tarefa_pela_conversa"}, CustoCentavos: 3, TenantID: b.tenantA, ID: b.pedido.ID}); err != nil {
			t.Fatal(err)
		}
	}
	var resultado string
	if err := b.pool.QueryRow(ctx, `SELECT resultado FROM pedidos_agente_interno WHERE tenant_id = $1 AND id = $2`,
		b.tenantA, b.pedido.ID).Scan(&resultado); err != nil || resultado != "propos" {
		t.Fatalf("resultado = %q, %v", resultado, err)
	}
}

func TestPropostaInterna_TenantPessoaEDecisao(t *testing.T) {
	b := novoBancoInterno(t)
	ctx := t.Context()
	if direta := b.proposta(t, "aceita", b.uuid(t, `SELECT uuidv7()`)); !direta.DecididaEm.Valid {
		t.Fatalf("criada já aceita = %+v", direta)
	}
	aberta := b.proposta(t, "aberta", pgtype.UUID{})
	para := func(tenant, usuario pgtype.UUID) db.BuscarPropostaInternaParams {
		return db.BuscarPropostaInternaParams{TenantID: tenant, ID: aberta.ID, UsuarioID: usuario}
	}
	if _, err := b.q.BuscarPropostaInterna(ctx, para(b.tenantB, b.ana)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B viu a proposta do A: %v", err)
	}
	if _, err := b.q.BuscarPropostaInterna(ctx, para(b.tenantA, b.beto)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("outra pessoa viu a proposta: %v", err)
	}
	if _, err := b.q.RecusarPropostaInterna(ctx, db.RecusarPropostaInternaParams(para(b.tenantB, b.ana))); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B recusou a proposta do A: %v", err)
	}
	tarefa := b.uuid(t, `SELECT uuidv7()`)
	aceitar := func(usuario pgtype.UUID) (db.PropostasAgenteInterno, error) {
		return b.q.AceitarPropostaInterna(ctx, db.AceitarPropostaInternaParams{TarefaID: tarefa,
			Rascunho: []byte(`{"descricao":"Ligar","prazo":"2026-11-20T00:00:00Z"}`), TenantID: b.tenantA, ID: aberta.ID,
			UsuarioID: usuario})
	}
	if _, err := aceitar(b.beto); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("outra pessoa aceitou: %v", err)
	}
	if p, err := aceitar(b.ana); err != nil || p.Status != "aceita" || p.TarefaID != tarefa || len(p.Faltando) != 0 {
		t.Fatalf("aceitar = %+v, %v", p, err)
	}
	if _, err := aceitar(b.ana); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("aceitar de novo = %v, quer pgx.ErrNoRows", err)
	}
	if _, err := b.q.RecusarPropostaInterna(ctx, db.RecusarPropostaInternaParams(para(b.tenantA, b.ana))); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("recusou a aceita: %v", err)
	}
	if v, err := b.q.TravarPropostaInterna(ctx, db.TravarPropostaInternaParams(para(b.tenantA, b.ana))); err != nil || v.TarefaID != tarefa {
		t.Fatalf("travar a aceita = %+v, %v", v, err)
	}
}

// Só quem pediu, no próprio tenant, começa e libera a ação do cartão.
func TestPropostaInterna_ComecarELiberarSoDeQuemPediu(t *testing.T) {
	b := novoBancoInterno(t)
	ctx := t.Context()
	p := b.proposta(t, "aberta", pgtype.UUID{})
	comecar := func(tenant, usuario pgtype.UUID) error {
		_, err := b.q.ComecarAcaoInterna(ctx, db.ComecarAcaoInternaParams{TenantID: tenant, ID: p.ID, UsuarioID: usuario})
		return err
	}
	liberar := func(tenant, usuario pgtype.UUID) {
		if err := b.q.LiberarAcaoInterna(ctx, db.LiberarAcaoInternaParams{TenantID: tenant, ID: p.ID, UsuarioID: usuario}); err != nil {
			t.Fatal(err)
		}
	}
	if b1, b2 := comecar(b.tenantB, b.ana), comecar(b.tenantA, b.beto); !errors.Is(b1, pgx.ErrNoRows) || !errors.Is(b2, pgx.ErrNoRows) {
		t.Fatalf("começaram a ação de outro: %v, %v", b1, b2)
	}
	if err := comecar(b.tenantA, b.ana); err != nil {
		t.Fatal(err)
	}
	liberar(b.tenantB, b.ana)
	liberar(b.tenantA, b.beto)
	if err := comecar(b.tenantA, b.ana); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("outro liberou a ação: %v", err)
	}
	liberar(b.tenantA, b.ana)
	if err := comecar(b.tenantA, b.ana); err != nil {
		t.Fatalf("começar depois de liberada = %v", err)
	}
}

func TestPropostaInterna_ExpiraAAbertaDe7Dias(t *testing.T) {
	b := novoBancoInterno(t)
	ctx := t.Context()
	velha, nova := b.proposta(t, "aberta", pgtype.UUID{}), b.proposta(t, "aberta", pgtype.UUID{})
	if _, err := b.pool.Exec(ctx, `UPDATE propostas_agente_interno SET criada_em = now() - interval '8 days'
		WHERE tenant_id = $1 AND id = $2`, b.tenantA, velha.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := b.q.ExpirarPropostasInternas(ctx, 1000); err != nil {
		t.Fatal(err)
	}
	for id, quer := range map[pgtype.UUID]string{velha.ID: "expirada", nova.ID: "aberta"} {
		v, err := b.q.BuscarPropostaInterna(ctx, db.BuscarPropostaInternaParams{TenantID: b.tenantA, ID: id, UsuarioID: b.ana})
		if err != nil || v.Status != quer {
			t.Fatalf("status = %q, quer %q (%v)", v.Status, quer, err)
		}
	}
}
