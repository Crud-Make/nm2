package drive

import (
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// A listagem da pasta tira o arquivo cuja fonte quem pede não vê; o que não está na base segue na lista.
func TestMarcarNaBaseTiraFonteSemAcesso(t *testing.T) {
	pool := testebanco.Pool(t)
	m := New(pool, nil, nil, nil, nil)
	ctx := t.Context()
	tenant, admin := novoEscritorioDrive(t, pool)
	for _, id := range []string{"livre", "sigiloso"} {
		arquivoNaBase(t, pool, tenant, admin, id, "pronta", "", "", time.Now())
	}
	if _, err := pool.Exec(ctx, `UPDATE fontes_conhecimento f SET restrita_direcao = true FROM drive_arquivos a
		WHERE f.tenant_id = $1 AND a.fonte_id = f.id AND a.arquivo_id = 'sigiloso'`, tenant); err != nil {
		t.Fatal(err)
	}
	itens := []ItemPasta{{ID: "livre"}, {ID: "sigiloso"}, {ID: "novo"}, {ID: "sub", Pasta: true}}
	if r, err := m.marcarNaBase(ctx, tenant, itens); err != nil || len(r) != 3 || r[0].FonteID == "" || r[1].ID != "novo" {
		t.Fatalf("sem a direção: %+v %v", r, err)
	}
	if r, err := m.marcarNaBase(conhecimento.ComDirecao(ctx), tenant, itens); err != nil || len(r) != 4 {
		t.Fatalf("direção: %+v %v", r, err)
	}
}
