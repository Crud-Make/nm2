package chat

import (
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 057-A, "Dados": uma conversa do agente por pessoa (também na corrida), a mensagem do agente sem autor conta
// como não lida, o histórico para na mensagem dada e o tenant B nunca lê a conversa do A.
func TestConversaDoAgente_UmaPorPessoaENaoLidas(t *testing.T) {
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
	tenantA := scan(`INSERT INTO tenants (nome) VALUES ('A 057 chat') RETURNING id`)
	tenantB := scan(`INSERT INTO tenants (nome) VALUES ('B 057 chat') RETURNING id`)
	ana := scan(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@t.br', 'Ana', 'atendente', 'x') RETURNING id`, tenantA)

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
	conversa := ids[0].ID
	if _, err := q.IncluirParticipantes(ctx, db.IncluirParticipantesParams{
		TenantID: tenantA, ConversaID: conversa, Admins: []pgtype.UUID{}, Usuarios: []pgtype.UUID{ana}}); err != nil {
		t.Fatal(err)
	}

	pergunta, err := q.GravarMensagem(ctx, db.GravarMensagemParams{TenantID: tenantA, ConversaID: conversa, AutorID: ana,
		Texto: "Quanto recebi hoje?", Tipo: "texto", Mencionados: []pgtype.UUID{}, IDCliente: scan(`SELECT uuidv7()`)})
	if err != nil {
		t.Fatal(err)
	}
	if err := q.MarcarLida(ctx, db.MarcarLidaParams{TenantID: tenantA, ConversaID: conversa, UsuarioID: ana}); err != nil {
		t.Fatal(err)
	}
	proposta := scan(`SELECT uuidv7()`)
	resposta, err := q.GravarMensagemDoAgente(ctx, db.GravarMensagemDoAgenteParams{
		TenantID: tenantA, ConversaID: conversa, Texto: "Hoje entraram R$ 100,00.", PropostaID: proposta})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto, do_agente)
		VALUES ($1, $2, $3, 'x', true)`, tenantA, conversa, ana); err == nil {
		t.Fatal("o CHECK aceitou mensagem do agente com autor")
	}

	lista, err := q.ConversasDoUsuario(ctx, db.ConversasDoUsuarioParams{TenantID: tenantA, UsuarioID: ana})
	if err != nil || len(lista) != 1 || lista[0].Tipo != "agente" || lista[0].NaoLidas != 1 || !lista[0].UltimaDoAgente {
		t.Fatalf("lista = %+v, %v", lista, err)
	}
	if total, err := q.TotalNaoLidas(ctx, db.TotalNaoLidasParams{TenantID: tenantA, UsuarioID: ana}); err != nil || total != 1 {
		t.Fatalf("total não lidas = %d, %v", total, err)
	}
	msgs, err := q.ListarMensagens(ctx, db.ListarMensagensParams{TenantID: tenantA, ConversaID: conversa, Limite: 10})
	if err != nil || len(msgs) != 2 || !msgs[0].DoAgente || msgs[0].AutorID.Valid || msgs[0].PropostaID != proposta ||
		msgs[1].DoAgente {
		t.Fatalf("mensagens = %+v, %v", msgs, err)
	}

	historico := func(tenant, ate pgtype.UUID) []db.HistoricoDoAgenteRow {
		t.Helper()
		h, err := q.HistoricoDoAgente(ctx, db.HistoricoDoAgenteParams{
			TenantID: tenant, ConversaID: conversa, Ate: ate, Limite: 10})
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	if h := historico(tenantA, pergunta.ID); len(h) != 1 || h[0].DoAgente || h[0].Texto != "Quanto recebi hoje?" {
		t.Fatalf("histórico até a pergunta = %+v", h)
	}
	if h := historico(tenantA, resposta); len(h) != 2 || !h[0].DoAgente {
		t.Fatalf("histórico até a resposta = %+v", h)
	}
	if h := historico(tenantB, resposta); len(h) != 0 {
		t.Fatalf("tenant B leu o histórico do A: %+v", h)
	}
	if l, err := q.ConversasDoUsuario(ctx, db.ConversasDoUsuarioParams{TenantID: tenantB, UsuarioID: ana}); err != nil || len(l) != 0 {
		t.Fatalf("tenant B listou a conversa do A: %+v, %v", l, err)
	}
}
