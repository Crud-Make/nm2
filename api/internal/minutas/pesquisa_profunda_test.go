package minutas

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// modeloPesquisa devolve sempre a mesma resposta e conta as chamadas com a web ligada.
type modeloPesquisa struct {
	r        ia.Resposta
	comWeb   int
	chamadas int
	ultimo   ia.Pedido
}

func (f *modeloPesquisa) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	f.chamadas++
	f.ultimo = p
	if p.PesquisaWeb {
		f.comWeb++
	}
	return f.r, nil
}

func TestPlanejarPesquisa_UmaPerguntaPorLinhaAteOTeto(t *testing.T) {
	f := &modeloPesquisa{r: ia.Resposta{Texto: "1. Qual o prazo?\n- Cabe dano moral?\n\n3) a\n4) b\n5) c\n6) d\n7) e"}}
	m := &Modulo{modelo: f}
	var uso ia.Uso
	plano, err := m.planejarPesquisa(context.Background(), "pergunta", &uso)
	if err != nil {
		t.Fatal(err)
	}
	if len(plano) != maxPassosPesquisa || plano[0] != "Qual o prazo?" || plano[1] != "Cabe dano moral?" {
		t.Fatalf("plano = %q", plano)
	}
}

func TestBuscarPasso_SigilosaNaoVaiAWeb(t *testing.T) {
	f := &modeloPesquisa{r: ia.Resposta{Citacoes: []ia.Citacao{{URL: "https://stj.jus.br/x", Titulo: "STJ"}}}}
	m := &Modulo{modelo: f, buscas: BuscasPesquisa{
		Lei: func(context.Context, string) ([]ArtigoLido, error) {
			return []ArtigoLido{{Norma: "CDC", Numero: "art. 14", Texto: "O fornecedor responde"}}, nil
		},
		Base: func(context.Context, pgtype.UUID, string) ([]TrechoBase, error) {
			return []TrechoBase{{Fonte: "Manual", Conteudo: "Tese do escritório"}}, nil
		},
	}}
	var uso ia.Uso
	sig := apuracao{sigilosa: true}
	if err := m.buscarPasso(context.Background(), pgtype.UUID{}, "passo", &sig, &uso); err != nil {
		t.Fatal(err)
	}
	if f.comWeb != 0 || len(sig.fontes) != 2 {
		t.Fatalf("sigilosa: web=%d fontes=%+v", f.comWeb, sig.fontes)
	}
	pub := apuracao{}
	if err := m.buscarPasso(context.Background(), pgtype.UUID{}, "passo", &pub, &uso); err != nil {
		t.Fatal(err)
	}
	if f.comWeb != 1 || len(pub.fontes) != 3 || pub.fontes[2].Numero != 3 || pub.fontes[2].Tipo != FonteWebTipo {
		t.Fatalf("pública: web=%d fontes=%+v", f.comWeb, pub.fontes)
	}
}

// Decisão 038: a fonte da web vem sem o trecho da página; ela fica, e o relatório recebe o que a busca respondeu.
func TestRelatorio_FonteWebSemTrechoLevaAResposta(t *testing.T) {
	f := &modeloPesquisa{r: ia.Resposta{Texto: "O STJ fixou cinco anos.", Citacoes: []ia.Citacao{
		{URL: "https://stj.jus.br/x", Titulo: "STJ"}, {URL: "https://tjsp.jus.br/y", Titulo: "TJSP"}, {URL: "https://stj.jus.br/x", Titulo: "STJ"}}}}
	m := &Modulo{modelo: f}
	var uso ia.Uso
	var a apuracao
	for range 2 { // o segundo passo cita as mesmas páginas: a resposta dele também vai, com os mesmos números
		if err := m.buscarPasso(t.Context(), pgtype.UUID{}, "Qual o prazo?", &a, &uso); err != nil {
			t.Fatal(err)
		}
	}
	if len(a.fontes) != 2 || a.fontes[0].Trecho != "" {
		t.Fatalf("fontes = %+v, quero as 2 páginas, sem trecho inventado", a.fontes)
	}
	if _, err := m.escreverRelatorio(t.Context(), "pergunta", []string{"Qual o prazo?"}, a, &uso); err != nil {
		t.Fatal(err)
	}
	pedido := f.ultimo.Mensagens[0].Texto
	if strings.Count(pedido, "[1][2] O STJ fixou cinco anos.") != 2 || !strings.Contains(pedido, "[2] TJSP (web)\n") {
		t.Errorf("o relatório não recebeu o que a web disse:\n%s", pedido)
	}
}
