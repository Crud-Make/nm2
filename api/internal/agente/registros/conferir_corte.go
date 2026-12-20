package registros

import "regexp"

// A data de corte dos dados do ClickUp não está registrada (spec 094, etapa B): a fotografia só traz a data em que
// foi validada. Toda data dita como corte ("dados até", "atualizados em", "corte em", "posição de") é inventada,
// seja a de validação, seja outra; a mesma data dita como validação ("validada em DD/MM/AAAA") passa.
const dataRe = `(?:o\s+)?(?:dia\s+)?(?:\d{1,2}/\d{1,2}(?:/\d{4})?|\d{4}-\d{2}-\d{2}|\d{1,2}\s+de\s+(?:` + mesesRe + `))`

const mesesRe = `janeiro|fevereiro|marco|abril|maio|junho|julho|agosto|setembro|outubro|novembro|dezembro`

var reCorte = regexp.MustCompile(`\b(?:` +
	`(?:dados|registros|informacoes|base|fotografia)(?:\s+(?:historic[oa]s?|do\s+clickup|da\s+fotografia|vao|sao|estao|valem|chegam|cobrem|vem))*\s+ate|` +
	`atualizad[oa]s?\s+(?:em|ate)|ultima\s+atualizacao(?:\s+(?:em|de|:))?|corte(?:\s+(?:em|de|e|:))?|posicao\s+(?:de|em))\s*:?\s+` + dataRe)

// datasDitasConferem: o prazo relativo casa com um prazo devolvido e nenhuma data é dita como corte dos dados.
func datasDitasConferem(n string, c *colhido) bool {
	return prazosRelativosConferem(n, c) && !corteAfirmado(n)
}

// corteAfirmado: o texto normalizado diz uma data como corte dos dados.
func corteAfirmado(n string) bool {
	return reCorte.MatchString(n)
}
