package civelatualizacao

import (
	"context"
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func TestRecusasComCampo(t *testing.T) {
	parcela := func(base string) []map[string]any { return []map[string]any{{"valor": "100", "dataBase": base}} }
	muitas := make([]map[string]any, maxParcelas+1)
	for i := range muitas {
		muitas[i] = map[string]any{"valor": "100", "dataBase": "2025-01-01"}
	}
	base := map[string]any{"natureza": "contratual_liquida", "dataFinal": "2025-06-01", "parcelas": parcela("2025-01-01")}
	casos := []struct {
		nome  string
		extra map[string]any
		campo string
	}{
		{"sem natureza", map[string]any{"natureza": ""}, "natureza"},
		{"natureza inválida", map[string]any{"natureza": "trabalhista"}, "natureza"},
		{"sem data final", map[string]any{"dataFinal": ""}, "dataFinal"},
		{"31 parcelas (cenário 42)", map[string]any{"parcelas": muitas}, "parcelas"},
		{"data impossível", map[string]any{"parcelas": parcela("2025-02-30")}, "parcelas[0].dataBase"},
		{"depois da data final", map[string]any{"parcelas": parcela("2025-07-01")}, "parcelas[0].dataBase"},
		{"CC/1916", map[string]any{"parcelas": parcela("2002-12-01")}, "parcelas[0].dataBase"},
		{"valor zero", map[string]any{"parcelas": []map[string]any{{"valor": "0", "dataBase": "2025-01-01"}}}, "parcelas[0].valor"},
		{"ilíquida sem citação", map[string]any{"natureza": "contratual_iliquida"}, "dataCitacao"},
		{"dano moral sem arbitramento", map[string]any{"natureza": "dano_moral"}, "parcelas[0].dataArbitramento"},
		{"523 sem intimação", map[string]any{"multa523": true}, "dataIntimacao"},
		{"base causa sem valor", map[string]any{"honorariosPercentual": "10", "honorariosBase": "causa"}, "valorDaCausa"},
		{"pagamento depois da data final", map[string]any{"pagamentos": []map[string]any{{"data": "2025-07-01", "valor": "10"}}}, "pagamentos[0].data"},
		{"juros do título inválidos", map[string]any{"regime": "titulo", "jurosTitulo": "2_por_cento"}, "jurosTitulo"},
		{"tipo errado", map[string]any{"multa523": "sim"}, "multa523"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := Novo().Calcular(context.Background(), entrada(formularioCom(base, c.extra)), leitorFalso{})
			var ec *motor.ErroDeCampo
			if !errors.As(err, &ec) || ec.Campo != c.campo {
				t.Errorf("erro = %v, quer campo %s", err, c.campo)
			}
		})
	}
}

func TestCatalogo(t *testing.T) {
	tipo := Novo().Tipo()
	if tipo.Tipo != "civel_atualizacao" || len(tipo.Grupos) != 5 {
		t.Fatalf("tipo = %s com %d grupos", tipo.Tipo, len(tipo.Grupos))
	}
	ordem := []string{"processo", "parametros", "lancamentos", "criterios", "observacoes"}
	chaves := map[string]bool{}
	for i, g := range tipo.Grupos {
		if g.Chave != ordem[i] {
			t.Errorf("grupo %d = %s, quer %s", i, g.Chave, ordem[i])
		}
		for _, c := range g.Campos {
			chaves[c.Chave] = true
		}
	}
	for _, k := range []string{"numeroProcesso", "vara", "autor", "reu", "natureza", "dataCitacao", "parcelas", "dataFinal",
		"pagamentos", "imputacao", "custas", "honorariosPercentual", "honorariosBase", "valorDaCausa", "dataValorDaCausa",
		"multa523", "dataIntimacao", "regime", "correcaoAntes", "correcaoTitulo", "jurosTitulo", "jurosMensal", "base523"} {
		if !chaves[k] {
			t.Errorf("formulário sem o campo %s", k)
		}
	}
	if g := tipo.Grupos[0]; g.Campos[2].Rotulo != "Exequente" || g.Campos[3].Rotulo != "Executado" {
		t.Errorf("rótulos das partes = %s / %s", g.Campos[2].Rotulo, g.Campos[3].Rotulo)
	}
}
