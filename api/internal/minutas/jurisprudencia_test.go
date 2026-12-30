package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

func TestJulgadosDaResposta_SoSiteDeTribunal(t *testing.T) {
	texto := `Achei: [{"tribunal":"STJ","numero":"REsp 1","data":"2024-01-02","ementa":"E1","link":"https://scon.stj.jus.br/x"},
	{"tribunal":"X","numero":"2","ementa":"E2","link":"https://jusbrasil.com.br/x"},
	{"tribunal":"TJSP","numero":"3","ementa":"E3","link":"http://esaj.tjsp.jus.br/x"},
	{"tribunal":"TRT2","numero":"4","ementa":"","link":"https://trt2.jus.br/x"}]`
	js := julgadosDaResposta(texto, novoAnonimizador())
	if len(js) != 1 || js[0].Numero != "REsp 1" {
		t.Fatalf("julgados = %+v; quer só o do STJ", js)
	}
	if len(julgadosDaResposta("sem json", novoAnonimizador())) != 0 {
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

// Item 15 da spec 019: o tema sai do escritório sem o dado do cliente, o que escapa da tarja não sai, e o custo é somado.
func TestBuscarJurisprudencia_TemaSaiTarjado(t *testing.T) {
	passo := iateste.Texto("[]")
	passo.Resposta.Uso.CustoCentavos = 3
	modelo := iateste.Novo(passo)
	m := &Modulo{modelo: modelo}
	var custo float64
	g := Gasto{Somar: func(_ context.Context, _ pgtype.UUID, c float64) { custo += c }}
	tema := "dano moral de Maria Souza Lima, CPF 529.982.247-25, telefone (38) 99999-0000, contra o banco"
	if _, err := m.BuscarJurisprudencia(t.Context(), Quem{}, BuscaJuris{Tema: tema}, g); err != nil {
		t.Fatal(err)
	}
	saiu, _ := json.Marshal(modelo.Pedidos())
	for _, dado := range []string{"Maria", "Souza", "529.982.247-25", "99999-0000"} {
		if strings.Contains(string(saiu), dado) {
			t.Errorf("%q saiu na busca: %s", dado, saiu)
		}
	}
	if !strings.Contains(string(saiu), "dano moral") || custo != 3 {
		t.Errorf("o assunto não saiu ou o custo não foi somado (%v): %s", custo, saiu)
	}
	var sobrou ErrDadoPessoalSobrou
	if _, err := m.BuscarJurisprudencia(t.Context(), Quem{}, BuscaJuris{Tema: "dano moral x52998224725y"}, g); !errors.As(err, &sobrou) || len(modelo.Pedidos()) != 1 {
		t.Errorf("CPF colado: %v com %d pedidos, quer recusa sem chamar a IA", err, len(modelo.Pedidos()))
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
