package minutas

import "regexp"

// ErrDadoPessoalSobrou diz que a tarja deixou passar dado pessoal: nada sai para a IA.
type ErrDadoPessoalSobrou struct{ Documento string }

func (e ErrDadoPessoalSobrou) Error() string {
	return "sobrou dado pessoal no texto; confira o documento " + e.Documento
}

// vazamentos é o que não pode sobrar depois da tarja: CPF com ou sem pontos (mesmo com dígito errado), e-mail, telefone.
var vazamentos = []*regexp.Regexp{
	regexp.MustCompile(`\d{3}\.\d{3}\.\d{3}-\d{2}`),
	regexp.MustCompile(`[^\s@\[\]]+@[^\s@]+\.[A-Za-z]{2,}`),
	regexp.MustCompile(`\(\d{2}\)\s?9?\d{4}-?\d{4}`),
}

// tarjarGuardado tarja e confere o resultado; documento é o nome que o advogado reconhece.
func (a *anonimizador) tarjarGuardado(texto, documento string) (string, error) {
	t := a.tarjar(texto)
	if sobrou(t) {
		return "", ErrDadoPessoalSobrou{Documento: documento}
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
