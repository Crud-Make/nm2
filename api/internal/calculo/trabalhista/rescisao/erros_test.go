package rescisao

import (
	"math/big"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// TestErrosDeCampo: entrada inválida volta 422 com o campo (cenário 4).
func TestErrosDeCampo(t *testing.T) {
	casos := []struct {
		nome  string
		mexe  func(*verba.Contrato, *Entrada)
		campo string
	}{
		{"dispensa antes da admissão", func(c *verba.Contrato, _ *Entrada) { c.Dispensa = c.Admissao.AddDate(0, 0, -1) },
			"dataDispensa"},
		{"modalidade", func(c *verba.Contrato, _ *Entrada) { c.Modalidade = "outra" }, "modalidade"},
		{"aviso indenizado no pedido", func(c *verba.Contrato, _ *Entrada) { c.Modalidade = PedidoDemissao }, "avisoPrevio"},
		{"sem salário", func(c *verba.Contrato, _ *Entrada) { c.Salarios = nil }, "salarios"},
		{"período que não é aniversário", func(_ *verba.Contrato, e *Entrada) {
			e.Ferias = []PeriodoDeFerias{{Inicio: time.Date(2023, 6, 1, 0, 0, 0, 0, time.UTC)}}
		}, "ferias[0].inicio"},
		{"rubrica do TRCT", func(_ *verba.Contrato, e *Entrada) {
			e.PagoTRCT = []PagoNoTRCT{{"outra", big.NewRat(1, 1)}}
		}, "pagoTrct[0].rubrica"},
		{"TRCT sem a rubrica devida", func(_ *verba.Contrato, e *Entrada) {
			e.PagoTRCT = []PagoNoTRCT{{RubricaIndenizacao479, big.NewRat(1, 1)}}
		}, "pagoTrct[0].rubrica"},
		{"dano moral sem data", func(_ *verba.Contrato, e *Entrada) { e.DanoMoral = big.NewRat(1, 1) },
			"danoMoral.dataArbitramento"},
		{"antecipada sem termo", func(c *verba.Contrato, _ *Entrada) { c.Modalidade = RescisaoAntecipada }, "fimDoPrazo"},
		{"diferenças sem depositado", func(_ *verba.Contrato, e *Entrada) { e.DiferencasFGTS, e.FGTSDepositado = true, nil },
			"fgtsDepositado"},
		{"escolha do 484-A", func(_ *verba.Contrato, e *Entrada) { e.Projecao484A = "dobro" }, "projecao484A"},
		{"13º de outro ano", func(_ *verba.Contrato, e *Entrada) {
			e.DecimosPagos = []DecimoPago{{2023, big.NewRat(1, 1)}}
		}, "decimosPagos[0].ano"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			k, e := contrato(t, SemJustaCausa, AvisoIndenizado), exemplo(t)
			c.mexe(&k, &e)
			_, _, err := Calcular(k, e)
			if got := campoDoErro(err); got != c.campo {
				t.Errorf("campo %q (erro %v), quer %q", got, err, c.campo)
			}
		})
	}
}

// TestCriteriosMarcamNaoConferido: regra "conferir" do anexo entra como padrão com a marca.
func TestCriteriosMarcamNaoConferido(t *testing.T) {
	_, cs, err := Calcular(contrato(t, Acordo484A, AvisoIndenizado), exemplo(t))
	if err != nil {
		t.Fatal(err)
	}
	achou := map[string]bool{}
	for _, c := range cs {
		achou[c.Chave] = true
		if c.Chave == "projecao_484A" && (!c.Padrao || c.Fonte[len(c.Fonte)-len("(não conferido)"):] != "(não conferido)") {
			t.Errorf("critério do 484-A: %+v", c)
		}
	}
	for _, chave := range []string{"modalidade", "dias_aviso", "projecao_484A", "decimo_terceiro", "ferias", "multa_fgts"} {
		if !achou[chave] {
			t.Errorf("faltou o critério %s", chave)
		}
	}
}
