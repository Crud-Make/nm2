package docliente

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// SemPasta é uma tarefa que ninguém ligou a cliente nenhum.
type SemPasta struct {
	TarefaID       pgtype.UUID
	Titulo, Status string
	Responsaveis   []string
}

// QueCitam devolve até teto tarefas sem cliente ligado que trazem o nome completo no título ou na descrição, a mais nova primeiro, com o
// total (spec 116, item 25). Nome de uma palavra só acharia demais e não é procurado; a de espaço privado que a pessoa não vê não entra
// nem no total.
func QueCitam(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, nome string, teto int32) ([]SemPasta, int, error) {
	padrao := padraoDoNome(nome)
	if padrao == "" {
		return nil, 0, nil
	}
	linhas, err := db.New(b).TarefasSemClienteQueCitam(ctx, db.TarefasSemClienteQueCitamParams{TenantID: quem.TenantID, Padrao: padrao,
		VePrivado: tarefa.PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID, Teto: teto})
	if err != nil {
		return nil, 0, fmt.Errorf("tarefas sem cliente que citam o nome: %w", err)
	}
	total, out := 0, make([]SemPasta, len(linhas))
	for i, l := range linhas {
		total = int(l.Total)
		out[i] = SemPasta{TarefaID: l.ID, Titulo: l.Titulo, Status: l.Status, Responsaveis: l.Responsaveis}
	}
	return out, total, nil
}

// padraoDoNome é a expressão que acha o nome completo por palavra inteira, com ou sem acento e com qualquer pontuação entre as palavras;
// vazio é nome de uma palavra só. Só letra e número passam, então nada do nome vale como operador. O acento vai no padrão porque tirá-lo
// do texto de cada tarefa custava vinte vezes mais.
func padraoDoNome(nome string) string {
	palavras := strings.FieldsFunc(strings.ToLower(nome), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	if len(palavras) < 2 {
		return ""
	}
	for i, p := range palavras {
		palavras[i] = comAcento.Replace(p)
	}
	return "(^|[^[:alnum:]])" + strings.Join(palavras, "[^[:alnum:]]+") + "([^[:alnum:]]|$)"
}

var comAcento = formasDaLetra("aáàâãä", "eéèêë", "iíìîï", "oóòôõö", "uúùûü", "cç", "nñ")

// formasDaLetra troca cada letra pela classe com todas as formas dela.
func formasDaLetra(letras ...string) *strings.Replacer {
	var pares []string
	for _, formas := range letras {
		for _, l := range formas {
			pares = append(pares, string(l), "["+formas+"]")
		}
	}
	return strings.NewReplacer(pares...)
}
