package minutas

import (
	"context"
	"errors"
	"testing"
)

func TestJulgadosDaResposta_SoSiteDeTribunal(t *testing.T) {
	texto := `Achei: [{"tribunal":"STJ","numero":"REsp 1","data":"2024-01-02","ementa":"E1","link":"https://scon.stj.jus.br/x"},
	{"tribunal":"X","numero":"2","ementa":"E2","link":"https://jusbrasil.com.br/x"},
	{"tribunal":"TJSP","numero":"3","ementa":"E3","link":"http://esaj.tjsp.jus.br/x"},
	{"tribunal":"TRT2","numero":"4","ementa":"","link":"https://trt2.jus.br/x"}]`
	js := julgadosDaResposta(texto)
	if len(js) != 1 || js[0].Numero != "REsp 1" {
		t.Fatalf("julgados = %+v; quer só o do STJ", js)
	}
	if len(julgadosDaResposta("sem json")) != 0 {
		t.Fatal("resposta sem array devolveu julgado")
	}
}

func TestDeTribunal(t *testing.T) {
	for link, quer := range map[string]bool{
		"https://portal.stf.jus.br/a": true, "https://tjmg.jus.br": true, "https://trt24.jus.br/x": true,
		"https://falso-stf.jus.br.evil.com": false, "https://cnj.jus.br": false, "ftp://stf.jus.br": false,
	} {
		if deTribunal(link) != quer {
			t.Errorf("deTribunal(%q) = %v", link, !quer)
		}
	}
}

func TestBuscarJurisprudencia_SigilosaNaoSai(t *testing.T) {
	m := &Modulo{} // sem modelo: chamar a IA aqui quebraria o teste
	_, err := m.BuscarJurisprudencia(context.Background(), Quem{}, BuscaJuris{Tema: "dano moral", Sigilosa: true}, Gasto{})
	if !errors.Is(err, ErrJurisSigilosa) {
		t.Fatalf("err = %v; quer ErrJurisSigilosa", err)
	}
}

func TestJulgadosValidos_Teto(t *testing.T) {
	j := Julgado{Tribunal: "STF", Numero: "RE 1", Ementa: "e", Link: "https://stf.jus.br/1"}
	if !julgadosValidos([]Julgado{j}) {
		t.Fatal("julgado bom recusado")
	}
	muitos := make([]Julgado, maxJulgados+1)
	for i := range muitos {
		muitos[i] = j
	}
	if julgadosValidos(muitos) {
		t.Fatal("aceitou mais que o teto")
	}
}
