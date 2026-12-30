package controladoria

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/citado"
)

// Spec 116, item 6: o nome que também é da equipe só vale com tratamento de cliente, e sem saber quem é da equipe nenhum vale.
func TestForaDaEquipe(t *testing.T) {
	cliente := citado.NovoCliente(pgtype.UUID{Valid: true}, "Osvaldo Jurema", false)
	for nome, c := range map[string]struct {
		texto  string
		equipe []string
		falha  error
		quero  int
	}{
		"ninguém da equipe":      {"o Osvaldo ligou?", nil, nil, 1},
		"é da equipe":            {"o Osvaldo ligou?", []string{"Osvaldo Prado"}, nil, 0},
		"é da equipe, com seu":   {"o seu Osvaldo ligou?", []string{"Osvaldo Prado"}, nil, 1},
		"equipe fora do ar":      {"o seu Osvaldo ligou?", nil, errors.New("fora do ar"), 0},
		"sem nome, não pergunta": {"quem ligou?", nil, errors.New("não era para ler"), 0},
	} {
		got := foraDaEquipe(t.Context(), nil, pgtype.UUID{}, citado.Curtos(c.texto, []citado.Cliente{cliente}),
			func(context.Context, Banco, pgtype.UUID, []string) ([]string, error) { return c.equipe, c.falha })
		if len(got) != c.quero || len(got) == 1 && !got[0].Curto {
			t.Errorf("%s: %+v", nome, got)
		}
	}
}
