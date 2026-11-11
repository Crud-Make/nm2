package acao

import (
	"strings"

	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// valoresDoContato são as variáveis que a automação sabe preencher, no texto e no template.
func valoresDoContato(nome string) map[string]string {
	primeiro, _, _ := strings.Cut(strings.TrimSpace(nome), " ")
	return map[string]string{"nome": strings.TrimSpace(nome), "primeiro_nome": primeiro}
}

// preencherTexto troca {{nome}} e {{primeiro_nome}} no texto da regra.
func preencherTexto(texto string, valores map[string]string) string {
	return strings.NewReplacer("{{nome}}", valores["nome"], "{{primeiro_nome}}", valores["primeiro_nome"]).Replace(texto)
}

// recusaDoTemplate devolve o motivo de o template não servir; valores nil confere só os nomes das variáveis.
func recusaDoTemplate(m conversa.Modelo, valores map[string]string) string {
	if m.Situacao != "aprovado" {
		return MotivoTemplateNaoAprovado
	}
	if !m.Suportado {
		return MotivoTemplateIncompativel
	}
	conhecidas := valoresDoContato("x y")
	for _, v := range m.Variaveis {
		if _, ok := conhecidas[v]; !ok || (valores != nil && valores[v] == "") {
			return MotivoTemplateIncompativel
		}
	}
	return ""
}
