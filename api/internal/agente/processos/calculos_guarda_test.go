package processos

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func TestFormatar_SemArredondar(t *testing.T) {
	casos := []struct{ valor, tipo, quero string }{
		{"1234567.891", motor.ValorMoeda, "R$ 1.234.567,891"},
		{"-12.30", motor.ValorMoeda, "R$ -12,30"},
		{"999", motor.ValorMoeda, "R$ 999"},
		{"R$ 1,00", motor.ValorMoeda, "R$ 1,00"},
		{"0.4412", motor.ValorPercentual, "0,4412%"},
		{"1.0234567", motor.ValorFator, "1,0234567"},
		{"2021-12-01", motor.ValorData, "01/12/2021"},
		{"2021-12", motor.ValorMes, "12/2021"},
		{"30", motor.ValorDias, "30 dias"},
		{"RPV", motor.ValorTexto, "RPV"},
		{"abc", motor.ValorMoeda, "R$ abc"},
	}
	for _, c := range casos {
		if got := formatar(c.valor, c.tipo); got != c.quero {
			t.Errorf("formatar(%q, %s) = %q, quero %q", c.valor, c.tipo, got, c.quero)
		}
	}
}

// Spec 094, teste (b): comparação de strings dos valores monetários e das datas.
func TestNumerosFora(t *testing.T) {
	resultado := "Total: R$ 52.183,47; prescritas R$ 1.200,00; data-base 30/11/2026; competência 03/2021"
	casos := []struct {
		resposta string
		fora     int
	}{
		{"O total é R$ 52.183,47 (data-base 30/11/2026).", 0},
		{"Total R$52183,47 e prescritas R$ 1.200,00, desde 03/2021.", 0},
		{"Total R$ 52.183,47; dá uns R$ 52.200,00.", 1},
		{"A conta vai até 1/12/2026 e começa em 3/2021.", 1},
		{"O mês 11/2026 é o da data-base.", 0},
		{"Sem números aqui, só o link /v1/calculos/0190f000-0000-7000-8000-0000000000c1/arquivo?formato=pdf.", 0},
		{"R$ 1.200", 0},
	}
	for _, c := range casos {
		if got := numerosFora(c.resposta, resultado); len(got) != c.fora {
			t.Errorf("%q: fora %v, quero %d", c.resposta, got, c.fora)
		}
	}
}

// O enum de tipo do fazer_calculo é o do POST /v1/calculos no contrato.
func TestFazerCalculo_TiposDoContrato(t *testing.T) {
	bruto, err := os.ReadFile("../../../../contrato/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(bruto, &doc); err != nil {
		t.Fatal(err)
	}
	var op struct {
		RequestBody struct {
			Content map[string]struct {
				Schema struct {
					Properties map[string]struct {
						Enum []string `yaml:"enum"`
					} `yaml:"properties"`
				} `yaml:"schema"`
			} `yaml:"content"`
		} `yaml:"requestBody"`
	}
	no := doc.Paths["/v1/calculos"]["post"]
	if err := no.Decode(&op); err != nil {
		t.Fatal(err)
	}
	enum := op.RequestBody.Content["application/json"].Schema.Properties["tipo"].Enum
	var nossos []string
	for tp := range tiposDoCatalogo {
		nossos = append(nossos, tp)
	}
	slices.Sort(enum)
	slices.Sort(nossos)
	var esquema struct {
		Properties struct{ Tipo struct{ Enum []string } }
	}
	if err := json.Unmarshal(FazerCalculo.Esquema, &esquema); err != nil {
		t.Fatal(err)
	}
	slices.Sort(esquema.Properties.Tipo.Enum)
	if len(enum) == 0 || !slices.Equal(enum, nossos) || !slices.Equal(enum, esquema.Properties.Tipo.Enum) {
		t.Errorf("contrato %v, validação %v, esquema %v", enum, nossos, esquema.Properties.Tipo.Enum)
	}
}
