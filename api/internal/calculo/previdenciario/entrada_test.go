package previdenciario

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// decimosRecebidos monta a lista a partir dos pares ano, valor.
func decimosRecebidos(pares ...any) map[string]any {
	var linhas []map[string]any
	for par := range slices.Chunk(pares, 2) {
		linhas = append(linhas, map[string]any{"ano": par[0], "valor": par[1]})
	}
	return map[string]any{"decimosRecebidos": linhas}
}

func TestValidarRecusaCampoInvalido(t *testing.T) {
	recebidos := []map[string]any{{"competencia": "2025-04", "valor": "100.00"}, {"competencia": "2025-05", "valor": "x"}}
	casos := []struct {
		nome  string
		mudar map[string]any
		campo string
	}{
		{"sem DIB", map[string]any{"dib": nil}, "dib"},
		{"DIB com tipo errado", map[string]any{"dib": 123}, "dib"},
		{"DIB impossível", map[string]any{"dib": "2025-02-30"}, "dib"},
		{"DIB antes de set./2006", map[string]any{"dib": "2006-08-31", "dataFinal": "2007-01-31"}, "dib"},
		{"sem RMI", map[string]any{"rmi": nil}, "rmi"},
		{"RMI negativa", map[string]any{"rmi": "-1"}, "rmi"},
		{"natureza fora da lista", map[string]any{"natureza": "militar"}, "natureza"},
		{"sem data final", map[string]any{"dataFinal": nil}, "dataFinal"},
		{"data final antes da DIB", map[string]any{"dataFinal": "2025-01-31"}, "dataFinal"},
		{"mais de 600 competências", map[string]any{"dib": "2006-09-01", "dataFinal": "2056-09-01"}, "dataFinal"},
		{"conta antes do fim", map[string]any{"dataConta": "2026-05"}, "dataConta"},
		{"conta inválida", map[string]any{"dataConta": "2026-13"}, "dataConta"},
		{"sem ajuizamento", map[string]any{"dataAjuizamento": nil}, "dataAjuizamento"},
		{"juros da citação sem citação", map[string]any{"dataCitacao": nil}, "dataCitacao"},
		{"juros do título sem data", map[string]any{"termoInicialJuros": "titulo"}, "dataInicioJuros"},
		{"DER sem decisão", map[string]any{"der": "2024-01-10"}, "decisaoAdministrativa"},
		{"decisão sem DER", map[string]any{"decisaoAdministrativa": "2024-01-10"}, "der"},
		{"decisão antes da DER", map[string]any{"der": "2024-05-10", "decisaoAdministrativa": "2024-01-10"},
			"decisaoAdministrativa"},
		{"honorários sem sentença", map[string]any{"honorariosPercentual": "10"}, "dataSentenca"},
		{"honorários pelo acórdão sem acórdão", map[string]any{"honorariosPercentual": "10",
			"honorariosMarco": "acordao"}, "dataAcordao"},
		{"honorários acima de 100%", map[string]any{"honorariosPercentual": "120"}, "honorariosPercentual"},
		{"valor recebido inválido", map[string]any{"recebidos": recebidos}, "recebidos[1].valor"},
		{"recebido fora do período", map[string]any{"recebidos": []map[string]any{
			{"competencia": "2024-01", "valor": "1"}}}, "recebidos[0].competencia"},
		{"recebido repetido", map[string]any{"recebidos": []map[string]any{
			{"competencia": "2025-04", "valor": "1"}, {"competencia": "2025-04", "valor": "2"}}}, "recebidos[1].competencia"},
		{"13º recebido negativo", decimosRecebidos(2025, "-1"), "decimosRecebidos[0].valor"},
		{"13º recebido sem valor", decimosRecebidos(2025, nil), "decimosRecebidos[0].valor"},
		{"13º recebido com valor inválido", decimosRecebidos(2025, "x"), "decimosRecebidos[0].valor"},
		{"13º recebido sem ano", decimosRecebidos(nil, "1"), "decimosRecebidos[0].ano"},
		{"13º recebido com ano inválido", decimosRecebidos("25/26", "1"), "decimosRecebidos[0].ano"},
		{"13º recebido de ano fora do período", decimosRecebidos(2024, "1"), "decimosRecebidos[0].ano"},
		{"13º recebido de ano sem 13º na conta", decimosRecebidos(2026, "1"), "decimosRecebidos[0].ano"},
		{"13º recebido repetido", decimosRecebidos(2025, "1", 2025, "2"), "decimosRecebidos[1].ano"},
		{"13º recebido acima do limite", decimosRecebidos(make([]any, 104)...), "decimosRecebidos"},
		{"critério fora da lista", map[string]any{"arredondamento": "banqueiro"}, "arredondamento"},
		{"observações longas", map[string]any{"observacoes": strings.Repeat("a", 4001)}, "observacoes"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := Novo().Calcular(t.Context(), motor.Entrada{Formulario: formularioBase(c.mudar), Hoje: hojeDeTeste},
				novoLeitor(t))
			var e *motor.ErroDeCampo
			if !errors.As(err, &e) {
				t.Fatalf("esperava ErroDeCampo em %s, veio %v", c.campo, err)
			}
			if e.Campo != c.campo {
				t.Fatalf("campo %q (%s), esperava %q", e.Campo, e.Motivo, c.campo)
			}
		})
	}
}

func TestValidarPadroes(t *testing.T) {
	p := novoPedido(t, map[string]any{"dataConta": nil, "rmi": 2000.5})
	if p.conta.String() != "2026-11" {
		t.Errorf("conta padrão %s, esperava o mês anterior a hoje", p.conta)
	}
	if p.rmi.Cmp(r(t, "2000.5")) != 0 {
		t.Errorf("RMI numérica lida como %s", p.rmi.FloatString(2))
	}
	if !p.proRata || !p.reajusteProp || !p.soAposCitacao || !p.truncar || !p.decimoProp || p.posAgo != PosAgoManual {
		t.Errorf("critérios fora do padrão: %+v", p)
	}
	bpc := novoPedido(t, map[string]any{"natureza": "assistencial", "rmi": nil})
	if !bpc.assistencial || bpc.rmi != nil {
		t.Errorf("BPC sem RMI deveria valer: %+v", bpc)
	}
	if e := opcoesDe(bpc); e.Regime != RegimeCondenatoriasGerais || e.Citacao != "2026-02" || e.DataConta != "2026-11" ||
		!e.SoAposCitacao || !e.Truncar {
		t.Errorf("opções da atualização do BPC: %+v", e)
	}
}
