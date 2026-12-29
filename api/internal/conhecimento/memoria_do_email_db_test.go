package conhecimento

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
)

func TestMemoriaDoEmail_LigaSoAPastaAtivaDoTenant(t *testing.T) {
	b := novaBase(t)
	const pasta = `INSERT INTO clientes (tenant_id, nome, email, arquivado_em) VALUES ($1, 'Ana', $2, CASE WHEN $3 THEN now() END)`
	b.gravar(t, pasta, b.a.TenantID, "Ana@X.com", false)
	b.gravar(t, pasta, b.a.TenantID, "velha@x.com", true)
	b.gravar(t, pasta, b.b.TenantID, "doB@x.com", false)
	guardar := b.s.MemoriaDoEmail(nil, nil)
	for id, quer := range map[string]bool{"ana@x.com": true, "velha@x.com": false, "dob@x.com": false} {
		guardar(t.Context(), b.a.TenantID, microsoft.Email{ID: "gmail:" + id, Remetente: id, Assunto: "Oi", Texto: "corpo"})
		var ligada bool
		var autor pgtype.UUID
		if err := b.pool.QueryRow(t.Context(), `SELECT cliente_id IS NOT NULL, criada_por FROM fontes_conhecimento WHERE tenant_id = $1 AND nome LIKE '%' || $2`,
			b.a.TenantID, id).Scan(&ligada, &autor); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if ligada != quer || autor != b.a.UsuarioID {
			t.Errorf("%s: ligada = %v, quer %v; autor %s", id, ligada, quer, autor)
		}
	}
}

func TestOrigensNoDrive_SoVivaDoTenant(t *testing.T) {
	b := novaBase(t)
	viva, morta, outro := prefixoDrive+"viva.pdf", prefixoDrive+"morta.pdf", prefixoDrive+"outro.pdf"
	const arquivo = `INSERT INTO drive_arquivos (tenant_id, arquivo_id, modificado_em, fonte_id, caminho) VALUES ($1, $2, now(), $3, $4)`
	b.gravar(t, arquivo, b.a.TenantID, "arq1", b.indexada(t, b.a, viva, tipoFAQ, faqHonorarios), "Clientes/Ana")
	idMorta := b.indexada(t, b.a, morta, tipoFAQ, faqHonorarios+" ")
	b.gravar(t, arquivo, b.a.TenantID, "arq2", idMorta, nil)
	b.gravar(t, `UPDATE fontes_conhecimento SET estado = 'arquivada' WHERE tenant_id = $1 AND id = $2`, b.a.TenantID, idMorta)
	b.gravar(t, arquivo, b.b.TenantID, "arq3", b.indexada(t, b.b, outro, tipoFAQ, faqHonorarios), nil)
	o, err := OrigensNoDrive(t.Context(), b.pool, b.a.TenantID, []string{viva, morta, outro, "FAQ"})
	if err != nil {
		t.Fatal(err)
	}
	if quer := (OrigemNoDrive{Caminho: "Clientes/Ana", Link: "https://drive.google.com/file/d/arq1/view"}); len(o) != 1 || o[viva] != quer {
		t.Errorf("origens = %+v", o)
	}
}

// Só a lista: o RelerSemTexto inteiro mexeria nas fontes dos testes de outros pacotes, no mesmo banco.
func TestListarSemLeitura(t *testing.T) {
	b := novaBase(t)
	pronta := b.indexada(t, b.a, "pronta", tipoFAQ, faqHonorarios)
	falhou := b.indexada(t, b.b, "falhou", tipoFAQ, faqHonorarios)
	b.gravar(t, `UPDATE fontes_conhecimento SET estado = 'falhou' WHERE tenant_id = $1 AND id = $2`, b.b.TenantID, falhou)
	l, err := db.New(b.pool).ListarSemLeitura(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(l, db.ListarSemLeituraRow{TenantID: b.b.TenantID, ID: falhou}) || slices.Contains(l, db.ListarSemLeituraRow{TenantID: b.a.TenantID, ID: pronta}) {
		t.Errorf("lista errada: %+v", l)
	}
}
