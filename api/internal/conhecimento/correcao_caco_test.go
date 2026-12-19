package conhecimento

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestAnotarCorrecao_CriaFAQReavaliarTrocaEBuscaAcha(t *testing.T) {
	b := novaBase(t)
	ctx := t.Context()
	for _, p := range [][2]string{{"Qual o prazo do recurso?", "Errado"}, {"Qual o prazo  do\nrecurso?", "15 dias úteis."},
		{"Quem assina a petição?", "O sócio responsável."}} {
		if err := b.s.AnotarCorrecao(ctx, b.a, p[0], p[1]); err != nil {
			t.Fatal(err)
		}
	}
	fontes, err := b.s.Listar(ctx, b.a.TenantID, false, true, nil)
	if err != nil || len(fontes) != 1 || fontes[0].Nome != FonteCorrecoes || fontes[0].Tipo != tipoFAQ {
		t.Fatalf("fontes = %+v (%v)", fontes, err)
	}
	var id pgtype.UUID
	_ = id.Scan(fontes[0].ID)
	f, err := lerFonte(ctx, b.pool, b.a.TenantID, id)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(f.Texto, "Qual o prazo do recurso?") != 1 || strings.Contains(f.Texto, "Errado") ||
		len(dividirFAQ(f.Texto)) != 2 {
		t.Fatalf("texto = %q", f.Texto)
	}
	b.buscaAchaCorrecao(t, id)
}

func (b base) buscaAchaCorrecao(t *testing.T, id pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	if err := b.s.Indexar(ctx, b.a.TenantID, id); err != nil {
		t.Fatal(err)
	}
	r, err := b.s.Buscar(ctx, b.a.TenantID, "", "prazo do recurso", 5, false)
	if err != nil || len(r.Itens) == 0 || r.Itens[0].Fonte != FonteCorrecoes {
		t.Fatalf("busca = %+v (%v)", r.Itens, err)
	}
	if fb, _ := b.s.Listar(ctx, b.b.TenantID, false, true, nil); len(fb) != 0 {
		t.Fatalf("vazou para outro tenant: %+v", fb)
	}
}
