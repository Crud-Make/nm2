package captacao

import (
	"crypto/rand"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// escritorioComLink cria um escritório, um contato e um link UTM (código sorteado) só deste teste.
func escritorioComLink(t *testing.T, pool *pgxpool.Pool) (tenant, contato pgtype.UUID, link db.LinksUtm) {
	t.Helper()
	ctx := t.Context()
	if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', '5511900000001', 'Ana') RETURNING id`, tenant).Scan(&contato); err != nil {
		t.Fatal(err)
	}
	link, err := db.New(pool).CriarLinkUtm(ctx, db.CriarLinkUtmParams{
		TenantID: tenant, Codigo: rand.Text(), UtmSource: "instagram",
		UtmCampaign: pgtype.Text{String: "maio", Valid: true}, WhatsappE164: "+5511999998888", CriadoPor: "ia"})
	if err != nil {
		t.Fatal(err)
	}
	return tenant, contato, link
}

func TestLinksUtm_TenantNaoLeNemGravaNoOutro(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, contatoA, linkA := escritorioComLink(t, pool)
	b, _, linkB := escritorioComLink(t, pool)

	if err := q.RegistrarCliqueUtm(ctx, db.RegistrarCliqueUtmParams{TenantID: b, LinkID: linkB.ID, IpHash: []byte{1}}); err != nil {
		t.Fatal(err)
	}
	if err := q.RegistrarCliqueUtm(ctx, db.RegistrarCliqueUtmParams{TenantID: a, LinkID: linkB.ID, IpHash: []byte{1}}); err == nil {
		t.Fatal("A registrou clique no link do B")
	}
	lista, err := q.ListarLinksUtm(ctx, a)
	if err != nil || len(lista) != 1 || lista[0].ID != linkA.ID || lista[0].Cliques != 0 {
		t.Fatalf("lista do A: %v %v", lista, err)
	}
	if n, err := q.ContarCliquesUtm(ctx, db.ContarCliquesUtmParams{TenantID: a, LinkID: linkB.ID}); err != nil || n != 0 {
		t.Fatalf("A contou cliques do B: %d %v", n, err)
	}
	if n, err := q.GravarOrigemContato(ctx, db.GravarOrigemContatoParams{TenantID: a, ContatoID: contatoA, LinkID: linkB.ID}); err != nil || n != 0 {
		t.Fatalf("A gravou origem com link do B: %d %v", n, err)
	}
	if l, err := q.LinkUtmPorCodigo(ctx, linkB.Codigo); err != nil || l.LinksUtm.TenantID != b || l.NomeEscritorio != "Escritório" {
		t.Fatalf("código não achou o tenant dono: %v %v", l, err)
	}
	if _, err := q.LinkUtmPorCodigo(ctx, "inexiste"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("código inexistente: %v", err)
	}
}

func TestOrigemContato_PrimeiraVence(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, contato, link := escritorioComLink(t, pool)
	p := db.GravarOrigemContatoParams{TenantID: a, ContatoID: contato, LinkID: link.ID}
	if n, err := q.GravarOrigemContato(ctx, p); err != nil || n != 1 {
		t.Fatalf("primeira origem: %d %v", n, err)
	}
	if n, err := q.GravarOrigemContato(ctx, p); err != nil || n != 0 {
		t.Fatalf("repetição alterou: %d %v", n, err)
	}
}

// Spec 047, "Valor e medição": o clique e o contato capturado viram evento no tenant do link, sem dado pessoal.
func TestTrack_EmiteEventosSemDadoPessoal(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	m := New(pool, nil, "", nil)
	a, _, linkA := escritorioComLink(t, pool)
	b, _, _ := escritorioComLink(t, pool)

	if _, err := m.AbrirTrack(ctx, linkA.Codigo, "10.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.AbrirTrack(ctx, linkA.Codigo, "10.0.0.1"); err != nil { // mesmo IP na janela: não conta
		t.Fatal(err)
	}
	for range 2 { // repetir o envio não duplica o evento
		if _, err := m.EnviarTrack(ctx, linkA.Codigo, "Bia", "11 98888-7777"); err != nil {
			t.Fatal(err)
		}
	}
	contar := func(tenant pgtype.UUID, nome eventos.Nome) (n int) {
		t.Helper()
		err := pool.QueryRow(ctx, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2
			AND dados->>'linkId' = $3 AND dados::text NOT LIKE '%Bia%' AND dados::text NOT LIKE '%98888%'`,
			tenant, string(nome), linkA.ID.String()).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := contar(a, EventoClique); n != 1 {
		t.Fatalf("cliques do A: %d", n)
	}
	if n := contar(a, EventoContatoCapturado); n != 1 {
		t.Fatalf("contatos capturados do A: %d", n)
	}
	if n := contar(b, EventoClique) + contar(b, EventoContatoCapturado); n != 0 {
		t.Fatalf("evento do link do A caiu no B: %d", n)
	}
}
