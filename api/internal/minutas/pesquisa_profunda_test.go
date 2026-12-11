package minutas

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// modeloPesquisa devolve sempre a mesma resposta e conta as chamadas com a web ligada.
type modeloPesquisa struct {
	r        ia.Resposta
	comWeb   int
	chamadas int
}

func (f *modeloPesquisa) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	f.chamadas++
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
