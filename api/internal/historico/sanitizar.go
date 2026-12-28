package historico

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
)

const removida = conhecimento.CredencialRemovida

// sanitizado é o resultado da sanitização de uma linha: os caminhos trocados e se ela vai para "a revisar".
type sanitizado struct {
	campos   []string
	aRevisar bool
}

// sanitizarLinha troca credenciais em todo texto do objeto (listas e metadados incluídos), exceto o clickup_id, que é a
// chave do registro. Grava só o caminho do campo, nunca o valor.
func sanitizarLinha(valores map[string]any) sanitizado {
	var s sanitizado
	for k, v := range valores {
		if k == "clickup_id" {
			continue
		}
		valores[k] = s.percorrer(k, v)
	}
	return s
}

func (s *sanitizado) percorrer(caminho string, v any) any {
	switch t := v.(type) {
	case string:
		limpo, entropia := mascarar(t)
		if limpo != t {
			s.campos = append(s.campos, caminho)
		}
		// spec 094, Fase 2: algo mascarado, ou o nome de uma credencial sem valor reconhecido, só depois da revisão do admin
		s.aRevisar = s.aRevisar || entropia || limpo != t || palavraSensivel.MatchString(normalizar(t))
		return limpo
	case []any:
		for i, item := range t {
			t[i] = s.percorrer(caminho+"["+strconv.Itoa(i)+"]", item)
		}
	case map[string]any:
		return s.objeto(caminho, t)
	}
	return v
}

// objeto troca o nome de chave com cara de segredo e, sob chave sensível, o valor inteiro (número e objeto inclusive).
func (s *sanitizado) objeto(caminho string, m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		nome := k
		if nomeSuspeito(k) {
			nome = livre(out, removida)
			s.aRevisar = true
		}
		c := caminho + "." + nome
		if chaveSensivel(k) {
			s.aRevisar = true
			if m[k] != nil {
				out[nome] = removida
				s.campos = append(s.campos, c)
				continue
			}
		}
		out[nome] = s.percorrer(c, m[k])
	}
	return out
}

// mascarar aplica a máscara do acervo, os padrões e, por fim, troca palavra longa de alta entropia (diz true: a linha
// vai para revisão). Se o texto normalizado (largura total, leet, letras separadas) esconder mais, vale o normalizado.
func mascarar(texto string) (string, bool) {
	limpo, entropia := mascararBruto(texto)
	if n := normalizar(texto); n != texto {
		if ln, en := mascararBruto(n); marcas(ln) > marcas(limpo) || en && !entropia {
			return ln, en
		}
	}
	return limpo, entropia
}

// mascararBruto é o mascarar sem a normalização; a chave de serviço sai antes da máscara do acervo.
func mascararBruto(texto string) (string, bool) {
	return mascararPadroes(conhecimento.MascararCredenciais(trocar(chavesServico, texto)))
}

// trocar aplica os padrões na ordem.
func trocar(lista []troca, t string) string {
	for _, p := range lista {
		t = p.re.ReplaceAllString(t, p.troc)
	}
	return t
}

// mascararPadroes é o mascarar sem a máscara do acervo, que troca "PIN-123" e serve mal a um ID.
func mascararPadroes(t string) (string, bool) {
	t = trocar(padroes, trocar(chavesServico, t))
	entropia := false
	t = candidatoSegredo.ReplaceAllStringFunc(t, func(w string) string {
		if !pareceSegredo(w) {
			return w
		}
		entropia = true
		return removida
	})
	return t, entropia
}

// pareceSegredo: letras e dígitos misturados e mais de 4 bits por caractere (texto e ID comuns ficam abaixo).
func pareceSegredo(w string) bool {
	if strings.Contains(w, strings.Trim(removida, "[]")) {
		return false
	}
	if !strings.ContainsAny(w, "0123456789") || strings.ToLower(w) == w && strings.ToUpper(w) == w {
		return false
	}
	if hexLongo.MatchString(w) {
		return true
	}
	freq := map[rune]float64{}
	for _, r := range w {
		freq[r]++
	}
	n := float64(len(w))
	h := 0.0
	for _, c := range freq {
		p := c / n
		h -= p * math.Log2(p)
	}
	return h > 4.0
}
