package processo

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

var (
	entrePartes = regexp.MustCompile(`(?i)[;,/\n]|\s+(?:e|x|vs\.?)\s+`)
	// entePublico é parte de muitos processos e assunto público: citar o INSS não identifica ninguém.
	entePublico = regexp.MustCompile(`(?i)^(?:inss|instituto nacional d|uni[ãa]o(?: federal)?$|estado d|munic[íi]pio d|prefeitura|distrito federal|minist[ée]rio|receita federal|fazenda|caixa econ[ôo]mica|banco do brasil|tribunal)`)
)

// NomesDePartesComPalavra devolve as partes contrárias do tenant que têm alguma das palavras (sem acento, em minúscula):
// o campo como está e, quando ele junta várias, cada uma. Órgão público fica de fora.
func NomesDePartesComPalavra(ctx context.Context, b Banco, tenant pgtype.UUID, palavras []string) ([]string, error) {
	campos, err := db.New(b).PartesComPalavra(ctx, db.PartesComPalavraParams{TenantID: tenant, Palavras: palavras})
	if err != nil {
		return nil, fmt.Errorf("partes dos processos pela palavra: %w", err)
	}
	var nomes []string
	for _, c := range campos {
		partes := entrePartes.Split(c, -1)
		if len(partes) > 1 { // "Souza e Prado Ltda" também é um nome só
			partes = append(partes, c)
		}
		for _, p := range partes {
			if p = strings.TrimSpace(p); p != "" && !entePublico.MatchString(p) {
				nomes = append(nomes, p)
			}
		}
	}
	return nomes, nil
}
