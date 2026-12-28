package busca

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func TestTermosDaBusca(t *testing.T) {
	casos := map[string][]string{
		"  ":                     nil,
		"maria":                  {"maria"},
		"auxilio da doenca":      {"auxilio da doenca", "auxilio", "doenca"},
		"0001234-56.2024.8.05.1": {"0001234-56.2024.8.05.1", "00012345620248051"},
	}
	for q, quer := range casos {
		if got := termosDaBusca(q); !slices.Equal(got, quer) {
			t.Errorf("%q: %v, quer %v", q, got, quer)
		}
	}
}

func TestEscaparCuringa(t *testing.T) {
	if got := escapar(`50%_a\b`); got != `50\%\_a\\b` {
		t.Errorf("escapar: %q", got)
	}
}

func TestRodizioUmDeCadaTipo(t *testing.T) {
	rs := []Resultado{{Tipo: "mensagem", ID: "1"}, {Tipo: "mensagem", ID: "2"}, {Tipo: "contato", ID: "3"}}
	got := rodizio(rs)
	if len(got) != 3 || got[0].ID != "1" || got[1].ID != "3" || got[2].ID != "2" {
		t.Errorf("rodizio: %+v", got)
	}
}

type cenario struct {
	inv    *Investigador
	modelo *iateste.Falso
	gasto  float64
	termos []string
}

func novo(estourado bool, roteiro ...iateste.Passo) *cenario {
	c := &cenario{modelo: iateste.Novo(roteiro...)}
	c.inv = &Investigador{
		Modelo: c.modelo, TemChave: func(context.Context) bool { return true },
		Teto: Teto{
			Estourado: func(context.Context, pgtype.UUID) bool { return estourado },
			Somar:     func(_ context.Context, _ pgtype.UUID, v float64) { c.gasto += v },
		},
		procurar: func(_ context.Context, _ sessao.Identidade, termos []string, _ int) ([]Resultado, error) {
			c.termos = termos
			return []Resultado{{Tipo: "contato", ID: "a"}, {Tipo: "mensagem", ID: "b"}}, nil
		},
	}
	return c
}

func TestInvestigar_SemChaveNaoChamaIA(t *testing.T) {
	c := novo(false)
	c.inv.TemChave = func(context.Context) bool { return false }
	_, err := c.inv.Investigar(t.Context(), sessao.Identidade{}, "quem reclamou", nil)
	var e *ErroIA
	if !errors.As(err, &e) || e.Motivo != MotivoSemChave || len(c.modelo.Pedidos()) != 0 {
		t.Errorf("erro %v, pedidos %d", err, len(c.modelo.Pedidos()))
	}
}

func TestInvestigar_TetoEstourado(t *testing.T) {
	_, err := novo(true).inv.Investigar(t.Context(), sessao.Identidade{}, "quem reclamou", nil)
	var e *ErroIA
	if !errors.As(err, &e) || e.Motivo != MotivoSemCredito {
		t.Errorf("erro %v", err)
	}
}

func TestInvestigar_PerguntaCurta(t *testing.T) {
	if _, err := novo(false).inv.Investigar(t.Context(), sessao.Identidade{}, " a ", nil); !errors.Is(err, ErrPerguntaCurta) {
		t.Errorf("erro %v", err)
	}
}

func TestInvestigar_IAFalhaUsaAsPalavras(t *testing.T) {
	c := novo(false, iateste.Falha(ia.ErrIndisponivel), iateste.Falha(ia.ErrIndisponivel))
	inv, err := c.inv.Investigar(t.Context(), sessao.Identidade{}, "pericia maria", nil)
	if err != nil || !slices.Contains(c.termos, "pericia") || len(inv.Resultados) != 2 || inv.Resposta == "" {
		t.Errorf("inv %+v, termos %v, erro %v", inv, c.termos, err)
	}
}

func TestInvestigar_AchadoSobeECitacaoInventadaSai(t *testing.T) {
	parecer := `{"resposta":"Pode ser [2].","achados":[{"n":9,"por_que_importa":"x"},{"n":2,"por_que_importa":"reclamou"}],` +
		`"nao_encontrei":null,"buscar_tambem":["a","b","c","d"]}`
	passo := iateste.Texto(parecer)
	passo.Resposta.Uso.CustoCentavos = 1
	c := novo(false, iateste.Texto("```json\n{\"termos\":[\"pericia\"]}\n```"), passo)
	inv, err := c.inv.Investigar(t.Context(), sessao.Identidade{}, "quem reclamou da pericia", []Anterior{{}, {}, {}, {}})
	if err != nil || inv.Resultados[0].ID != "b" || *inv.Resultados[0].Numero != 2 || len(inv.BuscarTambem) != 3 {
		t.Fatalf("inv %+v, erro %v", inv, err)
	}
	if !slices.Equal(c.termos, []string{"pericia"}) || c.gasto != 1 {
		t.Errorf("termos %v, gasto %v", c.termos, c.gasto)
	}
}

func TestRecortarEmVoltaDoTermo(t *testing.T) {
	longo := strings.Repeat("x", 300) + " pericia " + strings.Repeat("y", 300)
	if got := recortar(longo, []string{"pericia"}); !strings.Contains(got, "pericia") || len([]rune(got)) > maxTrecho+1 {
		t.Errorf("recorte %q", got)
	}
}
