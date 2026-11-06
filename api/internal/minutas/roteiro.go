package minutas

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Limites do roteiro, como no contrato.
const (
	maxItensRoteiro   = 60
	maxIDItemRoteiro  = 40
	maxTituloRoteiro  = 300
	maxDetalheRoteiro = 2000
)

// ErrRoteiroInvalido é o roteiro fora do contrato (item vazio, tipo desconhecido, texto longo): vira 422.
var ErrRoteiroInvalido = errors.New("minutas: roteiro inválido")

// motivoRoteiroIlegivel: o modelo devolveu algo que não é o roteiro; o advogado tenta de novo.
const motivoRoteiroIlegivel motivoFalha = "O roteiro gerado veio fora do formato; tente de novo."

// ItemRoteiro é uma linha do roteiro: seção, tese, pedido ou fonte que a redação vai usar.
type ItemRoteiro struct {
	ID      string `json:"id"`
	Tipo    string `json:"tipo"`
	Titulo  string `json:"titulo"`
	Detalhe string `json:"detalhe,omitempty"`
}

var tiposItemRoteiro = []string{"secao", "tese", "pedido", "fonte"}

const instrucoesRoteiro = `Você monta o roteiro de uma peça jurídica brasileira para o advogado aprovar antes da redação.
A partir da estrutura e dos fatos, liste na ordem da peça as seções, as teses de cada seção, os pedidos e as fontes do
contexto (documento, lei ou julgado citado) que a redação vai usar. Não redija a peça. Não invente fonte.
Responda SÓ com um array JSON, sem texto antes ou depois, em que cada item é
{"tipo": "secao"|"tese"|"pedido"|"fonte", "titulo": "uma linha", "detalhe": "o que vai nele, em até 3 frases"}.
No máximo 60 itens.
` + regraMarcadores

// lerRoteiroGerado tira o array JSON da resposta do modelo, devolve os dados reais no lugar dos marcadores, numera os
// itens e valida contra o contrato.
func lerRoteiroGerado(texto string, devolver func(string) string) ([]ItemRoteiro, error) {
	inicio, fim := strings.Index(texto, "["), strings.LastIndex(texto, "]")
	if inicio < 0 || fim < inicio {
		return nil, motivoRoteiroIlegivel
	}
	var itens []ItemRoteiro
	if err := json.Unmarshal([]byte(texto[inicio:fim+1]), &itens); err != nil {
		return nil, motivoRoteiroIlegivel
	}
	for i := range itens {
		itens[i].ID = fmt.Sprintf("i%d", i+1)
		itens[i].Titulo = strings.TrimSpace(devolver(itens[i].Titulo))
		itens[i].Detalhe = strings.TrimSpace(devolver(itens[i].Detalhe))
	}
	if validarRoteiro(itens) != nil {
		return nil, motivoRoteiroIlegivel
	}
	return itens, nil
}

// validarRoteiro confere cada item contra o contrato; ids repetidos também reprovam (o id é estável no roteiro).
func validarRoteiro(itens []ItemRoteiro) error {
	if len(itens) < 1 || len(itens) > maxItensRoteiro {
		return ErrRoteiroInvalido
	}
	vistos := make(map[string]bool, len(itens))
	for _, it := range itens {
		n := utf8.RuneCountInString(it.ID)
		t := utf8.RuneCountInString(it.Titulo)
		// Marcador no roteiro (inventado pelo modelo ou digitado) viraria dado real errado na redação.
		marcador := reMarcador.MatchString(it.Titulo) || reMarcador.MatchString(it.Detalhe)
		if marcador || n < 1 || n > maxIDItemRoteiro || vistos[it.ID] || !slices.Contains(tiposItemRoteiro, it.Tipo) ||
			t < 1 || t > maxTituloRoteiro || utf8.RuneCountInString(it.Detalhe) > maxDetalheRoteiro {
			return ErrRoteiroInvalido
		}
		vistos[it.ID] = true
	}
	return nil
}

// rotuloItem é como cada tipo aparece no texto que vai à redação.
var rotuloItem = map[string]string{"secao": "Seção", "tese": "Tese", "pedido": "Pedido", "fonte": "Fonte"}

// textoRoteiro é o roteiro aprovado como a redação lê, na ordem do advogado.
func textoRoteiro(itens []ItemRoteiro) string {
	var b strings.Builder
	for _, it := range itens {
		fmt.Fprintf(&b, "- %s: %s", rotuloItem[it.Tipo], it.Titulo)
		if it.Detalhe != "" {
			fmt.Fprintf(&b, " — %s", it.Detalhe)
		}
		b.WriteString("\n")
	}
	return b.String()
}
