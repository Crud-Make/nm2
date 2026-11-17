package chat

import (
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type bancoChatAgente struct {
	pool                  *pgxpool.Pool
	q                     *db.Queries
	tenantA, tenantB, ana pgtype.UUID
}

func (b bancoChatAgente) uuid(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := b.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return id
}

func novoBancoChatAgente(t *testing.T) bancoChatAgente {
	t.Helper()
	pool := testebanco.Pool(t)
	b := bancoChatAgente{pool: pool, q: db.New(pool)}
	b.tenantA = b.uuid(t, `INSERT INTO tenants (nome) VALUES ('A 057 chat') RETURNING id`)
	b.tenantB = b.uuid(t, `INSERT INTO tenants (nome) VALUES ('B 057 chat') RETURNING id`)
	b.ana = b.uuid(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@t.br', 'Ana', 'atendente', 'x') RETURNING id`, b.tenantA)
	return b
}

// Spec 057-A, "Dados": uma conversa do agente por pessoa, também na corrida.
func TestConversaDoAgente_UmaPorPessoa(t *testing.T) {
	b := novoBancoChatAgente(t)
	ctx := t.Context()
	q, tenantA, ana := b.q, b.tenantA, b.ana
	var wg sync.WaitGroup
	ids := make([]db.AbrirConversaDoAgenteRow, 4)
	erros := make([]error, 4)
	for i := range ids {
		wg.Go(func() {
			ids[i], erros[i] = q.AbrirConversaDoAgente(ctx, db.AbrirConversaDoAgenteParams{TenantID: tenantA, CriadoPor: ana})
		})
	}
	wg.Wait()
	criadas := 0
	for i, r := range ids {
		if erros[i] != nil || r.ID != ids[0].ID {
			t.Fatalf("abrir %d = %+v, %v (primeira %v)", i, r, erros[i], ids[0].ID)
		}
		if r.Criada {
			criadas++
		}
	}
	if criadas != 1 {
		t.Fatalf("criadas = %d, quer 1", criadas)
	}
}

// conversaComResposta abre a conversa do agente da Ana, grava a pergunta dela (já lida) e a resposta do agente.
type conversaComResposta struct {
	bancoChatAgente
	conversa, pergunta, resposta, proposta pgtype.UUID
}

func novaConversaComResposta(t *testing.T) conversaComResposta {
	t.Helper()
	c := conversaComResposta{bancoChatAgente: novoBancoChatAgente(t)}
	ctx, q := t.Context(), c.q
	aberta, err := q.AbrirConversaDoAgente(ctx, db.AbrirConversaDoAgenteParams{TenantID: c.tenantA, CriadoPor: c.ana})
	if err != nil {
		t.Fatal(err)
	}
	c.conversa = aberta.ID
	if _, err := q.IncluirParticipantes(ctx, db.IncluirParticipantesParams{
		TenantID: c.tenantA, ConversaID: c.conversa, Admins: []pgtype.UUID{}, Usuarios: []pgtype.UUID{c.ana}}); err != nil {
		t.Fatal(err)
	}
	pergunta, err := q.GravarMensagem(ctx, db.GravarMensagemParams{TenantID: c.tenantA, ConversaID: c.conversa,
		AutorID: c.ana, Texto: "Quanto recebi hoje?", Tipo: "texto", Mencionados: []pgtype.UUID{},
		IDCliente: c.uuid(t, `SELECT uuidv7()`)})
	if err != nil {
		t.Fatal(err)
	}
	c.pergunta = pergunta.ID
	if err := q.MarcarLida(ctx, db.MarcarLidaParams{TenantID: c.tenantA, ConversaID: c.conversa, UsuarioID: c.ana}); err != nil {
		t.Fatal(err)
	}
	c.proposta = c.uuid(t, `SELECT uuidv7()`)
	if c.resposta, err = q.GravarMensagemDoAgente(ctx, db.GravarMensagemDoAgenteParams{TenantID: c.tenantA,
		ConversaID: c.conversa, Texto: "Hoje entraram R$ 100,00.", PropostaID: c.proposta}); err != nil {
		t.Fatal(err)
	}
	return c
}

// Spec 057-A, "Dados": a mensagem do agente não tem autor, conta como não lida e sai com do_agente e proposta_id.
func TestConversaDoAgente_MensagemDoAgenteNaoLida(t *testing.T) {
	c := novaConversaComResposta(t)
	ctx, q := t.Context(), c.q
	if _, err := c.pool.Exec(ctx, `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto, do_agente)
		VALUES ($1, $2, $3, 'x', true)`, c.tenantA, c.conversa, c.ana); err == nil {
		t.Fatal("o CHECK aceitou mensagem do agente com autor")
	}
	lista, err := q.ConversasDoUsuario(ctx, db.ConversasDoUsuarioParams{TenantID: c.tenantA, UsuarioID: c.ana})
	if err != nil || len(lista) != 1 || lista[0].Tipo != "agente" || lista[0].NaoLidas != 1 || !lista[0].UltimaDoAgente {
		t.Fatalf("lista = %+v, %v", lista, err)
	}
	if total, err := q.TotalNaoLidas(ctx, db.TotalNaoLidasParams{TenantID: c.tenantA, UsuarioID: c.ana}); err != nil || total != 1 {
		t.Fatalf("total não lidas = %d, %v", total, err)
	}
	msgs, err := q.ListarMensagens(ctx, db.ListarMensagensParams{TenantID: c.tenantA, ConversaID: c.conversa, Limite: 10})
	if err != nil || len(msgs) != 2 || !msgs[0].DoAgente || msgs[0].AutorID.Valid || msgs[0].PropostaID != c.proposta ||
		msgs[1].DoAgente {
		t.Fatalf("mensagens = %+v, %v", msgs, err)
	}
}

// Spec 057-A, "Dados": o histórico para na mensagem dada e o tenant B não lê nem lista a conversa do A.
func TestConversaDoAgente_HistoricoETenant(t *testing.T) {
	c := novaConversaComResposta(t)
	historico := func(tenant, ate pgtype.UUID) []db.HistoricoDoAgenteRow {
		t.Helper()
		h, err := c.q.HistoricoDoAgente(t.Context(), db.HistoricoDoAgenteParams{
			TenantID: tenant, ConversaID: c.conversa, Ate: ate, Limite: 10})
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	if h := historico(c.tenantA, c.pergunta); len(h) != 1 || h[0].DoAgente || h[0].Texto != "Quanto recebi hoje?" {
		t.Fatalf("histórico até a pergunta = %+v", h)
	}
	if h := historico(c.tenantA, c.resposta); len(h) != 2 || !h[0].DoAgente {
		t.Fatalf("histórico até a resposta = %+v", h)
	}
	if h := historico(c.tenantB, c.resposta); len(h) != 0 {
		t.Fatalf("tenant B leu o histórico do A: %+v", h)
	}
	if l, err := c.q.ConversasDoUsuario(t.Context(), db.ConversasDoUsuarioParams{TenantID: c.tenantB, UsuarioID: c.ana}); err != nil || len(l) != 0 {
		t.Fatalf("tenant B listou a conversa do A: %+v, %v", l, err)
	}
}
