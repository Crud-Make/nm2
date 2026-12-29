package conhecimento

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// A versão nova do documento do Drive nasce com a restrita_direcao, as áreas e a situação da anterior, também com outro nome, sem o
// id da anterior e com uma fonte aberta de mesmo nome já na base.
func TestEnviarVersaoHerdaMarcas(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	nova := func(anterior pgtype.UUID, nome, conteudo string) (Fonte, pgtype.UUID) {
		t.Helper()
		f, err := b.s.EnviarVersao(ctx, b.a, anterior, nome, "x.pdf", []byte("%PDF-1.7 "+conteudo))
		if err != nil {
			t.Fatal(err)
		}
		var id pgtype.UUID
		if err := id.Scan(f.ID); err != nil {
			t.Fatal(err)
		}
		return f, id
	}
	conferir := func(onde string, f Fonte) {
		t.Helper()
		fs, err := b.s.Listar(ctx, tenant, false, false, []string{"comercial"})
		if b.situacoes(t)[f.Nome] != situacaoHistorica {
			t.Fatalf("%s: situação = %v", onde, b.situacoes(t))
		}
		if !f.RestritaDirecao || !slices.Equal(f.Areas, []string{"financeiro"}) || err != nil ||
			slices.ContainsFunc(fs, func(x Fonte) bool { return x.ID == f.ID }) {
			t.Fatalf("%s: %+v; atendente lista %+v (%v)", onde, f, fs, err)
		}
	}
	primeira, v1 := nova(pgtype.UUID{}, "Drive · a.pdf", "1")
	if primeira.RestritaDirecao || len(primeira.Areas) != 0 {
		t.Fatalf("primeira versão nasceu marcada: %+v", primeira)
	}
	if _, err := b.s.MarcarRestrita(ctx, tenant, v1, true); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.MarcarAreas(ctx, tenant, v1, []string{"financeiro"}); err != nil {
		t.Fatal(err)
	}
	b.marcar(t, v1, situacaoHistorica, "2026-03-10")
	arquivar := func(id pgtype.UUID) {
		t.Helper()
		if err := b.s.Arquivar(ctx, tenant, id); err != nil {
			t.Fatal(err)
		}
	}
	arquivar(v1)
	f, v2 := nova(v1, "Drive · renomeado.pdf", "2")
	conferir("renomeado", f)
	arquivar(v2)
	f, v3 := nova(pgtype.UUID{}, "Drive · renomeado.pdf", "3")
	conferir("sem o id da anterior", f)
	arquivar(v3)
	aberta, _ := nova(pgtype.UUID{}, "Drive · aberta.pdf", "4")
	f, _ = nova(v3, "Drive · aberta.pdf", "4")
	conferir("nome de uma fonte aberta", f)
	if f.ID == aberta.ID || f.Nome != "Drive · aberta.pdf (2)" {
		t.Fatalf("entrou na fonte aberta: %+v", f)
	}
}
