package historico

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
)

const removida = conhecimento.CredencialRemovida

// padroes completam a máscara do acervo (conhecimento.MascararCredenciais) com o que aparece em link e metadado.
var padroes = []struct {
	re   *regexp.Regexp
	troc string
}{
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}`), removida},
	{regexp.MustCompile(`(?i)\b(Bearer)\s+[A-Za-z0-9._~+/=-]{8,}`), "$1 " + removida},
	{regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}`), removida},
	{regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), removida},
	{regexp.MustCompile(`\bghp_[A-Za-z0-9]{20,}`), removida},
	{regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.-]*://)[^\s/:@\[]+:[^\s/@]+@`), "${1}" + removida + "@"},
	{regexp.MustCompile(`(?i)\b(token|key|senha|api_key|apikey|access_token|password)=[^\s&\[]+`), "$1=" + removida},
}

// candidatoSegredo é uma palavra longa só de caracteres de chave (sem ponto nem dois-pontos: link e e-mail não entram).
var candidatoSegredo = regexp.MustCompile(`[A-Za-z0-9+/=_-]{32,}`)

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
		// spec 094, Fase 2: todo registro que teve algo mascarado só fica visível à equipe depois da revisão do admin
		s.aRevisar = s.aRevisar || entropia || limpo != t
		return limpo
	case []any:
		for i, item := range t {
			t[i] = s.percorrer(caminho+"["+strconv.Itoa(i)+"]", item)
		}
	case map[string]any:
		for k, item := range t {
			t[k] = s.percorrer(caminho+"."+k, item)
		}
	}
	return v
}

// mascarar aplica os padrões e, por fim, troca palavra longa de alta entropia (diz true: a linha vai para revisão).
func mascarar(texto string) (string, bool) {
	t := conhecimento.MascararCredenciais(texto)
	for _, p := range padroes {
		t = p.re.ReplaceAllString(t, p.troc)
	}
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
