package captacao

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/captacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// escritorioComLink cria um escritório, um contato e um link UTM só deste teste.
func escritorioComLink(t *testing.T, pool *pgxpool.Pool, codigo string) (tenant, contato pgtype.UUID, link db.LinksUtm) {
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
		TenantID: tenant, Codigo: codigo, UtmSource: "instagram",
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
	a, contatoA, linkA := escritorioComLink(t, pool, "codigoA1")
	b, _, linkB := escritorioComLink(t, pool, "codigoB1")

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
	if l, err := q.LinkUtmPorCodigo(ctx, "codigoB1"); err != nil || l.LinksUtm.TenantID != b || l.NomeEscritorio != "Escritório" {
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
	a, contato, link := escritorioComLink(t, pool, "codigoP1")
	p := db.GravarOrigemContatoParams{TenantID: a, ContatoID: contato, LinkID: link.ID}
	if n, err := q.GravarOrigemContato(ctx, p); err != nil || n != 1 {
		t.Fatalf("primeira origem: %d %v", n, err)
	}
	if n, err := q.GravarOrigemContato(ctx, p); err != nil || n != 0 {
		t.Fatalf("repetição alterou: %d %v", n, err)
	}
}
