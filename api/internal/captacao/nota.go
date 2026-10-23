package captacao

import (
	"fmt"
	"sort"
	"strings"
)

// notaDoLead é o texto da nota interna com o que o formulário trouxe, em português, um campo por linha.
func notaDoLead(l Lead, telefone string) string {
	var b strings.Builder
	linha := func(rotulo, valor string) {
		if valor != "" {
			fmt.Fprintf(&b, "%s: %s\n", rotulo, valor)
		}
	}
	linha("Nome", l.Nome)
	if telefone != "" {
		linha("Telefone", telefone)
	} else if l.Telefone != "" {
		linha("Telefone", l.Telefone+" (inválido)")
	}
	linha("E-mail", l.Email)
	linha("Mensagem", l.Mensagem)
	consentimento := "não"
	if l.Consentimento {
		consentimento = "sim"
	}
	linha("Consentiu receber WhatsApp", consentimento)
	chaves := make([]string, 0, len(l.Extras))
	for k := range l.Extras {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	for _, k := range chaves {
		linha(k, l.Extras[k])
	}
	return strings.TrimSpace(b.String())
}
