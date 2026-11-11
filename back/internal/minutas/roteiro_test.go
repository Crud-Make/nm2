package minutas

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Spec 056, item 7: cada esforço escolhe o modelo e o effort; o Profundo sobe o teto da redação para 32k.
func TestPerfilPorEsforco(t *testing.T) {
	casos := map[string]perfil{
		EsforcoRapido:      {ia.ModeloRapido, ia.EsforcoBaixo, maxTokensMinuta},
		EsforcoEquilibrado: {ia.ModeloConversa, ia.EsforcoMedio, maxTokensMinuta},
		EsforcoProfundo:    {ia.ModeloConversa, ia.EsforcoAlto, 32000},
		"":                 {ia.ModeloConversa, ia.EsforcoMedio, maxTokensMinuta},
	}
	for esforco, quero := range casos {
		pl := plano{perfil: perfilDe(esforco)}
		p := pl.pedido("x", "", pl.perfil.maxRedacao, "caso")
		if pl.perfil != quero || p.Modelo != quero.modelo || p.Esforco != quero.esforco || p.MaxTokens != quero.maxRedacao {
			t.Errorf("esforço %q: pedido %+v, quero %+v", esforco, p, quero)
		}
	}
}

// Spec 056, item 8: o tamanho muda a regra de extensão da redação.
func TestInstrucaoTamanho(t *testing.T) {
	if !strings.Contains(instrucaoTamanho(TamanhoCurto), "sem cortar nenhuma tese") || !strings.Contains(instrucaoTamanho(TamanhoLongo), "desenvolvida") {
		t.Error("instrução de extensão errada")
	}
}

func TestOpcoesPadroesEValidacao(t *testing.T) {
	o := opcoes{}.comPadroes()
	if o != (opcoes{EsforcoEquilibrado, TamanhoLongo, PlanejamentoInstantanea}) || !o.validas() {
		t.Errorf("padrões = %+v", o)
	}
	for _, ruim := range []opcoes{{esforco: "maximo"}, {tamanho: "medio"}, {planejamento: "depois"}} {
		if ruim.comPadroes().validas() {
			t.Errorf("%+v passou", ruim)
		}
	}
}

func TestLerRoteiroGerado(t *testing.T) {
	devolver := func(s string) string { return strings.ReplaceAll(s, "[NOME_0001]", "Maria") }
	itens, err := lerRoteiroGerado("Segue:\n```json\n[{\"tipo\":\"secao\",\"titulo\":\"Dos fatos de [NOME_0001]\"},"+
		"{\"tipo\":\"pedido\",\"titulo\":\"Pagamento\",\"detalhe\":\"aluguéis\"}]\n```", devolver)
	if err != nil || len(itens) != 2 || itens[0].ID != "i1" || itens[1].ID != "i2" || itens[0].Titulo != "Dos fatos de Maria" {
		t.Fatalf("itens = %+v, %v", itens, err)
	}
	if txt := textoRoteiro(itens); !strings.Contains(txt, "- Seção: Dos fatos de Maria") || !strings.Contains(txt, "Pedido: Pagamento — aluguéis") {
		t.Errorf("texto do roteiro = %q", txt)
	}
	for _, ruim := range []string{"sem json", `[]`, `[{"tipo":"tese","titulo":"Dívida de [NOME_0009]"}]`, `[{"tipo":"capitulo","titulo":"x"}]`, `[{"tipo":"tese","titulo":""}]`} {
		if _, err := lerRoteiroGerado(ruim, devolver); !errors.Is(err, motivoRoteiroIlegivel) {
			t.Errorf("%q: err = %v, quero motivo de roteiro ilegível", ruim, err)
		}
	}
}

func TestValidarRoteiroDoAdvogado(t *testing.T) {
	ok := []ItemRoteiro{{ID: "a", Tipo: "tese", Titulo: "Mora"}, {ID: "b", Tipo: "fonte", Titulo: "Contrato"}}
	if validarRoteiro(ok) != nil {
		t.Fatal("roteiro válido recusado")
	}
	longo := strings.Repeat("x", maxTituloRoteiro+1)
	for _, ruim := range [][]ItemRoteiro{nil, {{ID: "a", Tipo: "tese", Titulo: "x"}, {ID: "a", Tipo: "tese", Titulo: "y"}},
		{{ID: "", Tipo: "tese", Titulo: "x"}}, {{ID: "a", Tipo: "tese", Titulo: "x", Detalhe: "de [CPF_0001]"}}, {{ID: "a", Tipo: "tese", Titulo: longo}}, make([]ItemRoteiro, maxItensRoteiro+1)} {
		if !errors.Is(validarRoteiro(ruim), ErrRoteiroInvalido) {
			t.Errorf("%d itens: passou", len(ruim))
		}
	}
}

// 056-A1: minuta de lote é sempre Instantânea; a aprovada lê o roteiro e soma o que já gastou.
func TestPlanoDaMinuta(t *testing.T) {
	lote := db.Minuta{Planejamento: PlanejamentoPlanejada, LoteID: pgtype.UUID{Valid: true}}
	if pl, _ := planoDe(lote); pl.planejada {
		t.Error("minuta de lote ficou Planejada")
	}
	aprovada := db.Minuta{Planejamento: PlanejamentoPlanejada, RoteiroAprovadoEm: pgtype.Timestamptz{Valid: true},
		Roteiro: []byte(`[{"id":"i1","tipo":"secao","titulo":"Dos fatos"}]`), TokensEntrada: 10, TokensSaida: 5, CustoCentavos: numerico(0.5)}
	pl, err := planoDe(aprovada)
	if err != nil || len(pl.aprovado) != 1 {
		t.Fatalf("plano = %+v, %v", pl, err)
	}
	if u := usoAnterior(aprovada, pl); u.Entrada != 10 || u.Saida != 5 || u.CustoCentavos != 0.5 {
		t.Errorf("uso anterior = %+v", u)
	}
	if _, err := planoDe(db.Minuta{Planejamento: PlanejamentoPlanejada, RoteiroAprovadoEm: pgtype.Timestamptz{Valid: true}}); err == nil {
		t.Error("aprovada sem roteiro passou")
	}
}
