package db_test

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 060: dois escritórios com um "João" de mesmo número; A tem ainda Maria (sem conversa) e Pedro.
const semente = `WITH ta AS (INSERT INTO tenants (nome) VALUES ('a') RETURNING id),
	tb AS (INSERT INTO tenants (nome) VALUES ('b') RETURNING id),
	joao AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5511999998888', 'João Silva' FROM ta RETURNING id, tenant_id),
	maria AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome, criado_em) SELECT id, 'instagram', '123', 'Maria', now() - interval '1 day' FROM ta RETURNING id),
	pedro AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5521988887777', 'Pedro' FROM ta RETURNING id, tenant_id),
	outro AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5511999998888', 'João Outro' FROM tb RETURNING id, tenant_id),
	cv AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, etiquetas)
		SELECT tenant_id, id, 'whatsapp', now() - interval '2 hours', '{vip,b}'::text[] FROM joao
		UNION ALL SELECT tenant_id, id, 'whatsapp', now() - interval '3 hours', '{}'::text[] FROM pedro
		UNION ALL SELECT tenant_id, id, 'whatsapp', now(), '{x}'::text[] FROM outro
		RETURNING id),
	et AS (INSERT INTO etapas_funil (tenant_id, chave, rotulo, ordem) SELECT id, 'teste_060', 'Proposta', 99 FROM ta RETURNING tenant_id, id),
	fu AS (INSERT INTO contatos_funil (tenant_id, contato_id, triagem, etapa_id, etapa_desde) SELECT et.tenant_id, joao.id, 'lead', et.id, now() FROM et, joao)
	SELECT ta.id, joao.id, maria.id, pedro.id FROM ta, joao, maria, pedro`

func TestListarContatos(t *testing.T) {
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	var a, joao, maria, pedro pgtype.UUID
	if err := tx.QueryRow(t.Context(), semente).Scan(&a, &joao, &maria, &pedro); err != nil {
		t.Fatal(err)
	}
	// Segunda conversa do João, mais recente: as etiquetas se unem sem repetir.
	var recente pgtype.UUID
	err = tx.QueryRow(t.Context(), `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, etiquetas)
		VALUES ($1, $2, 'instagram', now() - interval '1 hour', '{a,vip}') RETURNING id`, a, joao).Scan(&recente)
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(tx)

	paginas := percorrer(t, q, db.ListarContatosParams{TenantID: a})
	if !slices.Equal(paginas, []pgtype.UUID{joao, pedro, maria}) {
		t.Fatalf("ordem ou isolamento errado, pelo cursor de 1 em 1: %v", paginas)
	}

	l, err := q.ListarContatos(t.Context(), db.ListarContatosParams{TenantID: a, Busca: pgtype.Text{String: "joao", Valid: true}, Limite: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(l) != 1 || l[0].ID != joao {
		t.Fatalf(`"joao" acha só o João Silva do tenant: %+v`, l)
	}
	if !slices.Equal(l[0].Etiquetas, []string{"a", "b", "vip"}) || l[0].Etapa.String != "Proposta" || l[0].ConversaID != recente {
		t.Fatalf("etiquetas, etapa ou conversa recente errada: %+v", l[0])
	}
	conferirDigitos(t, q, a, joao, pedro)
}

// conferirDigitos: os dígitos casam o número de contato WhatsApp do tenant, nunca o id do Instagram.
func conferirDigitos(t *testing.T, q *db.Queries, a, joao, pedro pgtype.UUID) {
	t.Helper()
	l, err := q.ListarContatos(t.Context(), db.ListarContatosParams{TenantID: a, Digitos: []string{"zz", "99999888"}, Limite: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(l) != 1 || l[0].ID != joao {
		t.Fatalf("dígitos acham o número do tenant: %+v", l)
	}
	if l, _ := q.ListarContatos(t.Context(), db.ListarContatosParams{TenantID: a, Digitos: []string{"123"}, Limite: 10}); len(l) != 0 {
		t.Fatalf("id do Instagram não casa: %+v", l)
	}

	b, err := q.BuscarContatos(t.Context(), db.BuscarContatosParams{TenantID: a, Busca: "SILVA", Digitos: []string{"21988"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 2 || b[0].ID != joao || b[1].ID != pedro {
		t.Fatalf("busca por nome sem caixa ou pelo número: %+v", b)
	}
}

// percorrer lê a lista inteira de 1 em 1 pelo cursor.
func percorrer(t *testing.T, q *db.Queries, p db.ListarContatosParams) []pgtype.UUID {
	t.Helper()
	var ids []pgtype.UUID
	p.Limite = 1
	for range 10 {
		l, err := q.ListarContatos(t.Context(), p)
		if err != nil {
			t.Fatal(err)
		}
		if len(l) == 0 {
			return ids
		}
		ids = append(ids, l[0].ID)
		p.CursorEm, p.CursorID = l[0].UltimaAtividade, l[0].ID
	}
	t.Fatal("cursor não termina")
	return nil
}
