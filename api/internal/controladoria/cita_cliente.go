package controladoria

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgtype"
)

// minNomeSozinho é o mínimo de letras do nome de uma palavra só; menor que isso é sigla.
const minNomeSozinho = 4

var ligacoesDoNome = []string{"de", "da", "do", "das", "dos", "e"}

// CitaCliente diz se algum texto traz CPF ou CNPJ válido ou o nome de um cliente do escritório: o primeiro nome seguido
// de outro nome dele, sem ligar para acento, caixa e "de/da/dos". Na dúvida, diz que cita (spec 112, item 7).
func CitaCliente(ctx context.Context, b Banco, tenant pgtype.UUID, textos ...string) (bool, error) {
	if len(documentosValidos(textos)) > 0 {
		return true, nil
	}
	var texto string
	var nomes []string
	err := b.QueryRow(ctx, `SELECT `+fmt.Sprintf(nomeNormalizado, "$2::text")+`, coalesce(array_agg(`+fmt.Sprintf(nomeNormalizado, "nome")+`), '{}')
		FROM clientes WHERE tenant_id = $1`, tenant, strings.Join(textos, "\n. ")).Scan(&texto, &nomes)
	if err != nil {
		return false, fmt.Errorf("nomes de clientes citados: %w", err)
	}
	ditas := palavrasDoNome(texto)
	return slices.ContainsFunc(nomes, func(n string) bool { return citaNome(ditas, palavrasDoNome(n)) }), nil
}

func citaNome(ditas, nome []string) bool {
	if len(nome) == 1 {
		return len(nome[0]) >= minNomeSozinho && slices.Contains(ditas, nome[0])
	}
	for i := 1; i < len(ditas) && len(nome) > 1; i++ {
		if ditas[i-1] == nome[0] && slices.Contains(nome[1:], ditas[i]) {
			return true
		}
	}
	return false
}

func palavrasDoNome(s string) []string {
	ps := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	return slices.DeleteFunc(ps, func(p string) bool { return slices.Contains(ligacoesDoNome, p) })
}
