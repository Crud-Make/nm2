package alimentos

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Cenários 4 e 42: campo errado ou data impossível volta 422 com o campo, sem calcular nada.
func TestValidacao(t *testing.T) {
	casos := []struct {
		nome  string
		mudar map[string]any
		campo string
	}{
		{"data impossível", map[string]any{"fim": "2026-02-30"}, "fim"},
		{"fim antes do início", map[string]any{"fim": "2023-12-31"}, "fim"},
		{"mais de 600 competências", map[string]any{"inicio": "2003-02-01", "fim": "2053-02-01"}, "fim"},
		{"antes das regras", map[string]any{"inicio": "2002-12-01"}, "inicio"},
		{"sem título", map[string]any{"tituloData": nil}, "tituloData"},
		{"modalidade inválida", map[string]any{"modalidade": "misto"}, "modalidade"},
		{"sem percentual", map[string]any{"percentual": nil}, "percentual"},
		{"percentual acima de 100", map[string]any{"percentual": "120"}, "percentual"},
		{"valor fixo sem valor", map[string]any{"modalidade": valorFixo}, "valor"},
		{"dia 32", map[string]any{"diaVencimento": 32}, "diaVencimento"},
		{"dia quebrado", map[string]any{"diaVencimento": "10.5"}, "diaVencimento"},
		{"tipo errado", map[string]any{"rito": 3}, "rito"},
		{"rito inválido", map[string]any{"rito": "outro"}, "rito"},
		{"ajuizamento antes do início", map[string]any{"dataAjuizamento": "2023-01-01"}, "dataAjuizamento"},
		{"nascimento depois do fim", map[string]any{"dataNascimentoAlimentando": "2027-01-01"}, "dataNascimentoAlimentando"},
		{"emancipação antes do nascimento", map[string]any{"dataNascimentoAlimentando": "2010-01-01",
			"dataEmancipacao": "2009-01-01"}, "dataEmancipacao"},
		{"férias sem mês", map[string]any{"incideFerias": true}, "mesFerias"},
		{"pagamento depois do fim", map[string]any{"pagamentos": []map[string]any{{"data": "2026-12-01", "valor": "1"}}},
			"pagamentos[0].data"},
		{"pagamento sem valor", map[string]any{"pagamentos": []map[string]any{{"data": "2025-01-01"}}}, "pagamentos[0].valor"},
		{"indicada fora do período", map[string]any{"pagamentos": []map[string]any{{"data": "2025-01-01", "valor": "1",
			"prestacaoIndicada": "2023-05"}}}, "pagamentos[0].prestacaoIndicada"},
		{"imputação inválida", map[string]any{"pagamentos": []map[string]any{{"data": "2025-01-01", "valor": "1",
			"imputacao": "juros"}}}, "pagamentos[0].imputacao"},
		{"juros do título sem taxa", map[string]any{"regime": "titulo", "correcaoTitulo": "inpc", "jurosTitulo": "mensal"},
			"jurosMensal"},
		{"nenhum vencimento", map[string]any{"inicio": "2026-11-11", "fim": "2026-11-30", "dataAjuizamento": nil}, "fim"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := Novo().Calcular(context.Background(),
				motor.Entrada{Formulario: formularioBase(c.mudar), Hoje: hojeDeTeste}, novoLeitor(t))
			if got := campoDoErro(err); got != c.campo {
				t.Errorf("campo = %q (%v), quer %q", got, err, c.campo)
			}
		})
	}
}

func TestPadroes(t *testing.T) {
	p := novoPedido(t, nil)
	if p.rito != ritoAmbos || !p.prescricao || p.vinculo != vinculoPoderFamiliar || p.criterios.Regime != "legal" {
		t.Errorf("padrões: rito %s, prescrição %v, vínculo %s, regime %s", p.rito, p.prescricao, p.vinculo, p.criterios.Regime)
	}
	if !p.criterios.Hoje.Equal(hojeDeTeste) {
		t.Error("Hoje não chegou à peça comum")
	}
}
