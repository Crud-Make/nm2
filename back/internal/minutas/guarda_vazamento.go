package minutas

import "regexp"

// ErrDadoPessoalSobrou diz que a tarja deixou passar dado pessoal: nada sai para a IA.
// Origem já vem com o artigo: "o documento x.pdf", "as peças de estilo".
type ErrDadoPessoalSobrou struct{ Origem string }

func (e ErrDadoPessoalSobrou) Error() string {
	return "sobrou dado pessoal no texto; confira " + e.Origem
}

// vazamentos é o que não pode sobrar depois da tarja: CPF com ou sem pontos (mesmo com dígito errado), e-mail, telefone.
var vazamentos = []*regexp.Regexp{
	regexp.MustCompile(`\d{3}\.\d{3}\.\d{3}-\d{2}`),
	regexp.MustCompile(`[^\s@\[\]]+@[^\s@]+\.[A-Za-z]{2,}`),
	regexp.MustCompile(`\(\d{2}\)\s?9?\d{4}-?\d{4}`),
	// celular sem parênteses, com ou sem +55 e separadores; fora de sequência maior de dígitos (número de processo).
	regexp.MustCompile(`(?:^|\D)(?:\+?55[\s-]?)?\d{2}[\s-]?9\d{4}[\s-]?\d{4}(?:\D|$)`),
}

// tarjarGuardado tarja e confere o resultado; origem é o que o advogado reconhece, com artigo ("o documento x.pdf").
func (a *anonimizador) tarjarGuardado(texto, origem string) (string, error) {
	t := a.tarjar(texto)
	if sobrou(t) {
		return "", ErrDadoPessoalSobrou{Origem: origem}
	}
	return t, nil
}

func sobrou(t string) bool {
	for _, re := range vazamentos {
		if re.MatchString(t) {
			return true
		}
	}
	p := padroes[2] // CPF sem pontos e com dígito válido que escapou da tarja por estar colado
	for _, loc := range p.re.FindAllStringIndex(t, -1) {
		if p.valido(soDigitos(t[loc[0]:loc[1]])) {
			return true
		}
	}
	return false
}
