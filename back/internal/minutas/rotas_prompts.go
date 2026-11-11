package minutas

import (
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
)

// rotasPromptsPDF são o PDF no servidor (decisão 023) e os prompts salvos (spec 056, itens 20 e 25).
func (m *Modulo) rotasPromptsPDF(proteger func(int, http.HandlerFunc) http.HandlerFunc) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/{id}/pdf", Handler: proteger(10, m.exportarPDFHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/prompts-minuta", Handler: proteger(120, m.listarPromptsHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/prompts-minuta", Handler: limitarCorpo(corpoMaxPrompt, proteger(30, m.criarPromptHTTP))},
		{Metodo: http.MethodPut, Caminho: "/v1/prompts-minuta/{id}", Handler: limitarCorpo(corpoMaxPrompt, proteger(30, m.editarPromptHTTP))},
		{Metodo: http.MethodDelete, Caminho: "/v1/prompts-minuta/{id}", Handler: proteger(30, m.apagarPromptHTTP)},
	}
}
