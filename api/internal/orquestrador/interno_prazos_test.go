package orquestrador

import (
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
)

// Spec 113, item 3: o número de dias tem de estar no que foi lido ou no que a pessoa escreveu; ter lido outra fonte jurídica
// não basta, e prazo de tarefa não é prazo processual.
func TestSemFonteLida_PrazoEmDias(t *testing.T) {
	lei := equipe.Lido{Ferramenta: "ler_artigo", Texto: `"Lei nº 13.105/2015\nArt. 335. O réu poderá contestar em 15 (quinze) dias."`}
	for _, c := range []struct {
		nome, dominio, resposta, dito string
		lido                          equipe.Lido
		quer                          []string
	}{
		{"está no artigo lido", dominioLeis, "Pelo art. 335 do CPC, o prazo é de 15 dias úteis.", "", lei, nil},
		{"não está no artigo lido", dominioLeis, "Pelo art. 335 do CPC, o prazo é de 10 dias úteis.", "", lei, []string{"prazo de 10 dias úteis"}},
		{"a pessoa escreveu", dominioProcessos, "O prazo de 10 dias vence amanhã.", "tenho prazo de 10 dias", lei, nil},
		{"em dobro", dominioCoord, "A Fazenda tem prazo em dobro: 30 dias.", "", lei, nil},
		{"dobro que a frase não diz", dominioCoord, "A Fazenda tem prazo de 30 dias.", "", lei, []string{"prazo de 30 dias"}},
		{"dobro de número não lido", dominioCoord, "O prazo em dobro é de 20 dias.", "", lei, []string{"prazo de 20 dias"}},
		{"por extenso na lei", dominioLeis, "Cabe recurso em 3 dias.", "", equipe.Lido{Texto: "no prazo de três dias"}, nil},
		{"lista na lei", dominioLeis, "Cabe recurso em 5 dias.", "", equipe.Lido{Texto: "em 5 (cinco), 10 ou 15 dias"}, nil},
		{"prazo do sistema", dominioProcessos, "O prazo do recurso é de 8 dias.", "", equipe.Lido{Texto: `{"prazos":[{"dias":8,"corrido":false}]}`}, nil},
		{"tabela", dominioAcervo, "O prazo do recurso é de 8 dias.", "", equipe.Lido{Texto: "| Ato | Prazo (dias) |\n|---|---|\n| Recurso | 8 |"}, nil},
		{"tarefa", dominioCoord, "Criei a tarefa com prazo de 5 dias.", "", lei, nil},
		{"tarefa do recurso", dominioCoord, "Criei a tarefa do recurso com prazo de 5 dias.", "", lei, nil},
		{"follow-up", dominioNenhum, "Marque o follow-up com prazo de 2 dias úteis.", "", lei, nil},
		{"cobrança", dominioNenhum, "Faça a cobrança no prazo de 7 dias.", "", lei, nil},
		{"tarefa e recurso", dominioCoord, "Criei a tarefa com prazo de 5 dias, pois o recurso é em 8 dias.", "", lei, []string{"prazo de 8 dias"}},
		{"ação de cobrança é processo", dominioProcessos, "Na ação de cobrança, o prazo é de 8 dias.", "", lei, []string{"prazo de 8 dias"}},
		{"área sem prazo processual", dominioFinanceiro, "O prazo do pagamento é de 8 dias.", "", lei, nil},
	} {
		if got := semFonteLida(c.dominio, c.resposta, c.dito, []equipe.Lido{c.lido}); !slices.Equal(got, c.quer) {
			t.Errorf("%s: %q, quer %q", c.nome, got, c.quer)
		}
	}
}
