package historico

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestLacunasDistintas(t *testing.T) {
	var linhas []linhaConsulta
	for i := 1; i <= 15; i++ {
		it := registroSintetico(i)
		linhas = append(linhas, linhaConsulta{item: it, conteudo: it.HashLinha})
	}
	c := Consulta{Entidade: EntidadeTarefa, Base: BaseHistorico, AgruparPor: "responsavel"}
	n, err := contarEmMemoria(c, linhas, "")
	if err != nil {
		t.Fatal(err)
	}
	rotulos := map[string]int{}
	for _, g := range n.Grupos {
		rotulos[g.Rotulo] = g.Total
	}
	if rotulos[rotuloNulo] != 3 || rotulos[rotuloListaVazia] != 3 || !n.MultiValor {
		t.Fatalf("nulo e lista vazia misturados: %+v", n.Grupos)
	}
	c.AgruparPor = "espaco"
	n, _ = contarEmMemoria(c, linhas, "")
	var temNulo, temNaoRetornado bool
	for _, g := range n.Grupos {
		temNulo = temNulo || (g.Chave == nil && g.Rotulo == rotuloNulo)
		temNaoRetornado = temNaoRetornado || (g.Chave != nil && *g.Chave == naoRetornadoTeste)
	}
	if !temNulo || !temNaoRetornado {
		t.Fatalf("nulo e 'não retornado' devem ser grupos distintos: %+v", n.Grupos)
	}
}

func TestPeriodoInclusivoEmBrasilia(t *testing.T) {
	p, err := lerPeriodo(&Intervalo{De: "2026-04-07", Ate: "2026-04-07"})
	if err != nil {
		t.Fatal(err)
	}
	dentro := time.Date(2026, 4, 7, 23, 59, 0, 0, fusoBrasilia())
	fora := time.Date(2026, 4, 8, 0, 0, 0, 0, fusoBrasilia())
	antes := time.Date(2026, 4, 6, 23, 59, 0, 0, fusoBrasilia())
	if !p.contem(&dentro) || p.contem(&fora) || p.contem(&antes) || p.contem(nil) {
		t.Fatal("período errado")
	}
	if _, err := lerPeriodo(&Intervalo{De: "07/04/2026"}); !errors.Is(err, ErrConsultaInvalida) {
		t.Fatalf("data fora do formato: %v", err)
	}
}

func TestAssinaturaPorConteudo(t *testing.T) {
	um := []linhaConsulta{{item: ItemRegistro{IDExterno: "a"}, conteudo: "h1"}, {item: ItemRegistro{IDExterno: "b"}, conteudo: "h2"}}
	outro := []linhaConsulta{{item: ItemRegistro{IDExterno: "a"}, conteudo: "h1"}, {item: ItemRegistro{IDExterno: "c"}, conteudo: "h3"}}
	n := consultaNormalizada{Entidade: EntidadeTarefa, Base: BaseHistorico}
	a1 := assinar("f", "s", n, "e", hashConteudo(um), 2)
	if a1 != assinar("f", "s", n, "e", hashConteudo(um), 2) {
		t.Fatal("repetir deve dar a mesma assinatura")
	}
	if a1 == assinar("f", "s", n, "e", hashConteudo(outro), 2) {
		t.Fatal("mesmo total com IDs diferentes deve mudar a assinatura")
	}
}

func TestCursorAdulteradoOuDeOutroTenant(t *testing.T) {
	c := cifraDeTeste(t)
	var t1, t2 pgtype.UUID
	_ = t1.Scan("0190a000-0000-7000-8000-000000000001")
	_ = t2.Scan("0190a000-0000-7000-8000-000000000002")
	d := cursorDados{Fotografia: "f", Base: BaseHistorico, Consulta: "q", Ordenar: "linha", Escopo: "e", Ultima: posicao{Chave: "x", Linha: 3}}
	cur, err := cifrarCursor(c, t1, d)
	if err != nil {
		t.Fatal(err)
	}
	if p, err := lerCursor(c, t1, cur, d); err != nil || p.Linha != 3 {
		t.Fatalf("cursor íntegro: %v", err)
	}
	adulterado := cur[:len(cur)-2] + "AA"
	for nome, caso := range map[string]struct {
		tenant pgtype.UUID
		texto  string
		agora  cursorDados
		quer   error
	}{
		"adulterado":   {t1, adulterado, d, ErrCursorInvalido},
		"outro tenant": {t2, cur, d, ErrCursorInvalido},
		"outra consulta": {t1, cur, cursorDados{Fotografia: "f", Base: BaseHistorico, Consulta: "q2", Ordenar: "linha", Escopo: "e"},
			ErrCursorInvalido},
		"outro escopo": {t1, cur, cursorDados{Fotografia: "f", Base: BaseHistorico, Consulta: "q", Ordenar: "linha", Escopo: "e2"},
			ErrPermissoesMudaram},
	} {
		if _, err := lerCursor(c, caso.tenant, caso.texto, caso.agora); !errors.Is(err, caso.quer) {
			t.Fatalf("%s: %v", nome, err)
		}
	}
}
