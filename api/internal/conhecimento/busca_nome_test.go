package conhecimento

import "testing"

// O nome do cliente e o da lista do ClickUp acham sem acento e sem caixa, pelo texto ou pelo nome da fonte.
func TestBuscar_NomeSemAcentoENomeDaLista(t *testing.T) {
	b := novaBase(t)
	// "honor" dá ao trecho um vetor ortogonal ao da pergunta: só a busca por palavra pode achar
	b.indexada(t, b.a, "Espaço Trabalhista / Rescisões Indenizatórias.md", tipoDocumento,
		"Honorários acertados com JOÃO ANTÔNIO DA CONCEIÇÃO na audiência.")
	for _, p := range []string{"joao antonio da conceicao", "João Antônio", "joao", "rescisoes indenizatorias"} {
		r, err := b.s.Buscar(t.Context(), b.a.TenantID, "", p, 5, true)
		if err != nil || len(r.Itens) != 1 {
			t.Errorf("%q: itens = %+v (%v)", p, r.Itens, err)
		}
	}
	if r, _ := b.s.Buscar(t.Context(), b.b.TenantID, "", "joao", 5, true); len(r.Itens) != 0 {
		t.Errorf("outro escritório achou: %+v", r.Itens)
	}
}
