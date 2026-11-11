package automacao

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// ItemCondicao é uma condição simples ou um grupo {ou}: os itens da lista valem juntos ("E") e o grupo casa se uma
// das condições dele casar. Ou nil é condição simples.
type ItemCondicao struct {
	Condicao
	Ou []Condicao `json:"ou,omitempty"`
}

// MarshalJSON grava a condição simples como antes da spec 055 (lista plana) e o grupo só com a chave ou.
func (i ItemCondicao) MarshalJSON() ([]byte, error) {
	if i.Ou == nil {
		return json.Marshal(i.Condicao)
	}
	return json.Marshal(struct {
		Ou []Condicao `json:"ou"`
	}{i.Ou})
}

// folhas são as condições do item: a própria, ou as do grupo.
func (i ItemCondicao) folhas() []Condicao {
	if i.Ou == nil {
		return []Condicao{i.Condicao}
	}
	return i.Ou
}

// contarCondicoes soma as condições dos grupos, para o limite da regra.
func contarCondicoes(itens []ItemCondicao) int {
	n := 0
	for _, i := range itens {
		n += len(i.folhas())
	}
	return n
}

// alvo é o que as condições olham: a conversa na hora do evento, a fonte do lead e o texto da mensagem.
type alvo struct {
	Canal, Origem, Texto string
	Etiquetas            []string
	FonteID              pgtype.UUID
}

// passa diz se o alvo entra na regra: o filtro de fonte do gatilho e todos os itens (item 6); o grupo, por uma delas.
func passa(cfg ConfigGatilho, condicoes []ItemCondicao, a alvo) bool {
	if cfg.FonteID.Valid && cfg.FonteID != a.FonteID {
		return false
	}
	for _, item := range condicoes {
		if !slices.ContainsFunc(item.folhas(), func(c Condicao) bool { return casa(c, a) }) {
			return false
		}
	}
	return true
}

// olhaTexto diz se alguma condição precisa do texto da mensagem, que só é lido nesse caso.
func olhaTexto(condicoes []ItemCondicao) bool {
	return slices.ContainsFunc(condicoes, func(i ItemCondicao) bool {
		return slices.ContainsFunc(i.folhas(), func(c Condicao) bool { return c.Campo == "texto_mensagem" })
	})
}

// casa compara sem diferenciar maiúscula; em etiquetas, "é" é ter a etiqueta exata (nm-connect conditions.ts:31-39).
func casa(c Condicao, a alvo) bool {
	var valor string
	switch c.Campo {
	case "etiquetas":
		return casaEtiquetas(c, a.Etiquetas)
	case "canal":
		valor = a.Canal
	case "origem":
		valor = a.Origem
	case "texto_mensagem":
		valor = a.Texto
	}
	switch c.Operador {
	case "e":
		return strings.EqualFold(valor, c.Valor)
	case "nao_e":
		return !strings.EqualFold(valor, c.Valor)
	}
	return strings.Contains(strings.ToLower(valor), strings.ToLower(c.Valor))
}

func casaEtiquetas(c Condicao, etiquetas []string) bool {
	switch c.Operador {
	case "e":
		return slices.Contains(etiquetas, c.Valor)
	case "nao_e":
		return !slices.Contains(etiquetas, c.Valor)
	}
	return slices.ContainsFunc(etiquetas, func(e string) bool {
		return strings.Contains(strings.ToLower(e), strings.ToLower(c.Valor))
	})
}
