package minutas

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Spec 056-C3: pesquisa web só em minuta e análise fora do Molde; artigos fora do Molde e só do acervo.
func TestLegislacaoValida(t *testing.T) {
	art := []ArtigoEscolhido{{Norma: "CC", Numero: "Art. 186"}}
	casos := []struct {
		nome string
		p    Pedido
		modo string
		quer error
	}{
		{"minuta com pesquisa", Pedido{PesquisaWeb: true, Artigos: art}, ModoMinuta, nil},
		{"análise com pesquisa", Pedido{PesquisaWeb: true}, ModoAnalise, nil},
		{"chat com pesquisa", Pedido{PesquisaWeb: true}, ModoChat, ErrPesquisaWebNaoSeAplica},
		{"chat com artigos", Pedido{Artigos: art}, ModoChat, nil},
		{"molde com pesquisa", Pedido{PesquisaWeb: true, Aderencia: AderenciaMolde}, ModoMinuta, ErrPesquisaWebNaoSeAplica},
		{"molde com artigos", Pedido{Artigos: art, Aderencia: AderenciaMolde}, ModoMinuta, ErrArtigosNoMolde},
		{"artigo vazio", Pedido{Artigos: []ArtigoEscolhido{{Norma: "CC"}}}, ModoMinuta, ErrPedidoInvalido},
		{"31 artigos", Pedido{Artigos: make([]ArtigoEscolhido, 31)}, ModoMinuta, ErrPedidoInvalido},
	}
	for _, c := range casos {
		if err := legislacaoValida(c.p, c.modo); !errors.Is(err, c.quer) {
			t.Errorf("%s: erro = %v, quero %v", c.nome, err, c.quer)
		}
	}
}

func TestConferirArtigos_AcusaOQueFaltou(t *testing.T) {
	m := &Modulo{lerArtigos: func(context.Context, []ArtigoEscolhido) ([]ArtigoLido, error) {
		return []ArtigoLido{{Norma: "CC", Numero: "Art. 186", Texto: "Aquele que..."}}, nil
	}}
	lidos, err := m.conferirArtigos(t.Context(), []ArtigoEscolhido{{Norma: "CC", Numero: "Art. 186"}})
	if err != nil || len(lidos) != 1 {
		t.Fatalf("lidos = %v, err = %v", lidos, err)
	}
	_, err = m.conferirArtigos(t.Context(), []ArtigoEscolhido{{Norma: "CC", Numero: "Art. 186"}, {Norma: "CC", Numero: "Art. 999"}})
	var fora ArtigoForaDoAcervo
	if !errors.As(err, &fora) || fora.Error() != "artigo fora do acervo: CC Art. 999" {
		t.Errorf("erro = %v, quero artigo fora do acervo: CC Art. 999", err)
	}
}

func TestPesquisaSomar_SemURLRepetidaECortada(t *testing.T) {
	var w pesquisa
	w.somar([]ia.Citacao{{URL: "https://a", Titulo: "A", Trecho: strings.Repeat("é", 200)}, {URL: "https://a", Titulo: "A2"}, {URL: ""}, {URL: "https://b", Titulo: "B"}})
	if len(w.fontes) != 2 || w.fontes[1].URL != "https://b" || len([]rune(w.fontes[0].Trecho)) != maxTrechoFonte {
		t.Errorf("fontes = %+v", w.fontes)
	}
}
