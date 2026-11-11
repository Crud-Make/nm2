package midia

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/midia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 005, cenários 17 e 18 na camada de banco: a recebida baixa uma vez, e outro escritório não vê a mídia.

// mensagemRecebida cria escritório, contato, conversa e uma mensagem; devolve o tenant e a mensagem.
func mensagemRecebida(t *testing.T, pool *pgxpool.Pool) (tenant, mensagem pgtype.UUID) {
	t.Helper()
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id),
		ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5511', 'Ana' FROM t RETURNING tenant_id, id),
		c AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT tenant_id, id, 'whatsapp', now() FROM ct
		      RETURNING tenant_id, id),
		m AS (INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		      SELECT tenant_id, id, 'whatsapp', 'wamid.' || uuidv7(), 'entrada', 'image', '{}', 'recebida', now() FROM c
		      RETURNING tenant_id, id)
		SELECT tenant_id, id FROM m`).Scan(&tenant, &mensagem)
	if err != nil {
		t.Fatal(err)
	}
	return tenant, mensagem
}

func baixando(tenant, mensagem pgtype.UUID) db.InserirMidiaParams {
	return db.InserirMidiaParams{TenantID: tenant, MensagemID: mensagem, Mime: "image/jpeg",
		IDMeta: pgtype.Text{String: "media-1", Valid: true}, Estado: "baixando"}
}

func TestInserirMidia_ReentregaNaoDuplica(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, mensagem := mensagemRecebida(t, pool)
	q := db.New(pool)
	if _, err := q.InserirMidia(t.Context(), baixando(tenant, mensagem)); err != nil {
		t.Fatal(err)
	}
	if _, err := q.InserirMidia(t.Context(), baixando(tenant, mensagem)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("segunda mídia da mesma mensagem = %v, quero ErrNoRows", err)
	}
}

func TestMidia_OutroTenantNaoLeNemMuda(t *testing.T) {
	pool := testebanco.Pool(t)
	a, mensagem := mensagemRecebida(t, pool)
	b, _ := mensagemRecebida(t, pool)
	q := db.New(pool)
	id, err := q.InserirMidia(t.Context(), baixando(a, mensagem))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := q.MidiaDaMensagem(t.Context(), db.MidiaDaMensagemParams{TenantID: b, MensagemID: mensagem}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B leu a mídia de A: %v", err)
	}
	if l, err := q.MidiasDasMensagens(t.Context(), db.MidiasDasMensagensParams{TenantID: b, MensagemIds: []pgtype.UUID{mensagem}}); err != nil || len(l) != 0 {
		t.Errorf("B listou a mídia de A: %d, %v", len(l), err)
	}
	if l, err := q.ListarPendentes(t.Context(), db.ListarPendentesParams{TenantID: b, Limite: 10}); err != nil || len(l) != 0 {
		t.Errorf("B viu a pendente de A: %d, %v", len(l), err)
	}
	if _, err := q.ContarTentativa(t.Context(), db.ContarTentativaParams{TenantID: b, ID: id}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B contou tentativa na mídia de A: %v", err)
	}
	disponivel := db.MarcarDisponivelParams{Mime: "image/jpeg", Tamanho: 10, Sha256: "abc", TenantID: b, ID: id}
	if n, err := q.MarcarDisponivel(t.Context(), disponivel); err != nil || n != 0 {
		t.Errorf("B marcou disponível a mídia de A: %d, %v", n, err)
	}
	if n, err := q.MarcarIndisponivel(t.Context(), db.MarcarIndisponivelParams{TenantID: b, ID: id}); err != nil || n != 0 {
		t.Errorf("B marcou indisponível a mídia de A: %d, %v", n, err)
	}

	confereQueAVeAPropria(t, q, a, id, mensagem)
}

// confereQueAVeAPropria prova que o filtro de tenant não esconde a mídia do próprio dono.
func confereQueAVeAPropria(t *testing.T, q *db.Queries, a, id, mensagem pgtype.UUID) {
	t.Helper()
	disponivel := db.MarcarDisponivelParams{Mime: "image/jpeg", Tamanho: 10, Sha256: "abc", TenantID: a, ID: id}
	if n, err := q.MarcarDisponivel(t.Context(), disponivel); err != nil || n != 1 {
		t.Fatalf("A marca disponível: %d, %v", n, err)
	}
	l, err := q.MidiasDasMensagens(t.Context(), db.MidiasDasMensagensParams{TenantID: a, MensagemIds: []pgtype.UUID{mensagem}})
	if err != nil || len(l) != 1 || l[0].Estado != "disponivel" || l[0].Tamanho.Int64 != 10 {
		t.Fatalf("A lista a própria mídia: %+v, %v", l, err)
	}
	if n, err := q.MarcarIndisponivel(t.Context(), db.MarcarIndisponivelParams{TenantID: a, ID: id}); err != nil || n != 0 {
		t.Errorf("disponível voltou a indisponível: %d, %v", n, err)
	}
}
