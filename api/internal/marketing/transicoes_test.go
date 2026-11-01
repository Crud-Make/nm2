package marketing

import "testing"

// Cenários 12 e 14: um caso por par (de, para), permitido e negado; publicado nunca pelo PATCH.
func TestTabelaDeTransicoes(t *testing.T) {
	permitidas := map[[2]string]bool{
		{Ideia, EmProducao}: true, {Ideia, Arquivado}: true,
		{EmProducao, Ideia}: true, {EmProducao, AguardandoRevisao}: true, {EmProducao, Arquivado}: true,
		{AguardandoRevisao, EmProducao}: true, {AguardandoRevisao, Arquivado}: true,
		{Publicado, Arquivado}: true,
		{Arquivado, Ideia}:     true,
	}
	todas := []string{Ideia, EmProducao, AguardandoRevisao, Publicado, Arquivado}
	for _, de := range todas {
		for _, para := range todas {
			esperado := de == para || permitidas[[2]string{de, para}]
			if got := podeMover(de, para); got != esperado {
				t.Errorf("%s → %s = %v, esperado %v", de, para, got, esperado)
			}
			if para == Publicado && de != Publicado && podeMover(de, para) {
				t.Errorf("%s → publicado pelo PATCH (cenário 14)", de)
			}
		}
	}
}

// Cenários 11 e 22: título obrigatório, listas fechadas e link http(s).
func TestCamposConferir(t *testing.T) {
	ok := Campos{Titulo: "Direitos do aposentado", Canal: "instagram", Formato: "post"}
	casos := map[string]Campos{
		"Dê um nome ao conteúdo.":                   {Canal: "instagram", Formato: "post"},
		"Canal inválido":                            {Titulo: "x", Canal: "orkut", Formato: "post"},
		"Formato inválido":                          {Titulo: "x", Canal: "site", Formato: "podcast"},
		"Link deve começar com http:// ou https://": {Titulo: "x", Canal: "site", Formato: "post", Link: "ftp://a"},
	}
	if got := ok.conferir(); got != "" {
		t.Fatalf("válido recusado: %s", got)
	}
	for esperado, c := range casos {
		if got := c.conferir(); got != esperado {
			t.Errorf("%+v = %q, esperado %q", c, got, esperado)
		}
	}
}
