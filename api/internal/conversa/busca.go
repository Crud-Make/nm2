package conversa

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// Limites da busca, iguais aos do contrato; telefone só a partir de 4 dígitos (spec 010).
const (
	buscaMinima    = 2
	buscaMaxima    = 80
	digitosMinimos = 4
)

// escaparLike tira o sentido de %, _ e \ no ILIKE: a pessoa procura o texto, não um padrão.
var escaparLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// termosDaBusca separa o que a busca procura: o texto (nome e prévia) e, se o termo parece telefone, os dígitos.
// Termo vazio não busca (nulos); com menos de 2 letras ou mais de 80 é ErrFiltroInvalido.
func termosDaBusca(bruto string) (texto, digitos pgtype.Text, err error) {
	termo := strings.TrimSpace(bruto)
	if bruto == "" {
		return texto, digitos, nil
	}
	if n := utf8.RuneCountInString(termo); n < buscaMinima || n > buscaMaxima {
		return texto, digitos, ErrFiltroInvalido
	}
	texto = pgtype.Text{String: escaparLike.Replace(termo), Valid: true}
	if d, ehTelefone := soDigitos(termo); ehTelefone && len(d) >= digitosMinimos {
		digitos = pgtype.Text{String: d, Valid: true}
	}
	return texto, digitos, nil
}

// soDigitos devolve os dígitos do termo e se ele só tem dígitos e a pontuação de telefone (+, -, espaço, parênteses).
func soDigitos(termo string) (string, bool) {
	var b strings.Builder
	for _, r := range termo {
		switch {
		case unicode.IsDigit(r):
			b.WriteRune(r)
		case strings.ContainsRune("+-() ", r):
		default:
			return "", false
		}
	}
	return b.String(), true
}
