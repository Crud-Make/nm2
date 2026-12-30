package minutas

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var (
	codigoInterno   = regexp.MustCompile(`(?i)\b(\p{L}{1,12})-(\d+(?:-\d+)*)\b`)
	numeroDeRecurso = regexp.MustCompile(`^(?:\d{1,3}(?:\.\d{3}){1,2}|\d{3,7})(?:[/-][A-Za-z]{2})?$`)
	abreviaNumero   = regexp.MustCompile(`^(?i:n[º°o.]{0,3})$`)
	numeroDeNorma   = regexp.MustCompile(`^\d{1,3}(?:\.?\d{3})?(?:/(?:\d{2}|\d{4}|[A-Za-z]{2}))?$`)
	entreNormaENum  = regexp.MustCompile(`^(?i:n[º°o.]{0,3}|complementar|vinculante)$`)
)

// semCodigoInterno marca o código que a conversa traz ("ABC-123"), também quando o tema o escreve sem o hífen.
func semCodigoInterno(tema, conversa string) string {
	for _, m := range codigoInterno.FindAllStringSubmatch(conversa, -1) {
		if siglasPublicas[semAcento(m[1])] {
			continue
		}
		re := regexp.MustCompile(`(?i)\b` + m[1] + `[-\s]?` + strings.ReplaceAll(m[2], "-", `[-\s]?`) + `\b`)
		tema = re.ReplaceAllString(tema, " "+tirado+" ")
	}
	return tema
}

// recursoPublico diz se o campo i é o número de um recurso citado pela classe ("REsp 1.061.530/RS", "RE nº 1234567"): é
// precedente, não o caso de alguém (spec 113, item 1).
func recursoPublico(campos []string, i int) bool {
	antes := i - 1
	if antes > 0 && abreviaNumero.MatchString(campos[antes]) {
		antes--
	}
	return antes >= 0 && numeroDeRecurso.MatchString(aparado(campos[i])) && classeDeRecurso.MatchString(aparado(campos[antes]))
}

// soPublicas é o que sai do tema acima do teto: quem o escreveu contou o caso, então só passa palavra de lista fechada
// (comuns, sigla pública, norma e recurso com o número), na ordem, sem repetir (spec 115, item 8).
func soPublicas(tema string) string {
	limpo, vistas := "", map[string]bool{}
	campos := strings.Fields(tema)
	for i := range campos {
		for _, p := range publicasDe(campos, i) {
			if vistas[semAcento(p)] {
				continue
			}
			vistas[semAcento(p)] = true
			if sigla, _, ok := strings.Cut(p, " "); ok { // "REsp" saiu antes do número dele
				limpo = strings.TrimSuffix(limpo, " "+sigla)
			}
			if utf8.RuneCountInString(limpo+p) > MaxRunasTema {
				return strings.TrimSpace(limpo)
			}
			limpo += " " + p
		}
	}
	return strings.TrimSpace(limpo)
}

// publicasDe são as palavras públicas do campo i; o número só vai com a norma, a sigla ou a classe que o antecede.
func publicasDe(campos []string, i int) []string {
	c := strings.Trim(campos[i], ".,;:!?\"'()")
	if numeroDeNorma.MatchString(c) || recursoPublico(campos, i) {
		return normaDe(campos[:i], c)
	}
	if m := codigoInterno.FindStringSubmatch(c); m != nil && m[0] == c && siglasPublicas[semAcento(m[1])] {
		return []string{c}
	}
	var out []string
	for _, p := range palavrasDe(c) {
		if conhecida(p) {
			out = append(out, p.texto)
		}
	}
	return out
}

// normaDe junta o número à norma que vem logo antes dele: "Lei 8.213/91", "Súmula nº 331", "REsp 1.061.530/RS".
func normaDe(antes []string, numero string) []string {
	i := len(antes) - 1
	for i > 0 && entreNormaENum.MatchString(antes[i]) {
		i--
	}
	if i < 0 {
		return nil
	}
	ps := palavrasDe(antes[i])
	if len(ps) != 1 || ps[0].base == "codigo" || !normas[ps[0].base] && (!conhecida(ps[0]) || comum(ps[0].base)) {
		return nil
	}
	return []string{strings.Join(append([]string{ps[0].texto}, append(slices.Clone(antes[i+1:]), numero)...), " ")}
}

// identifica diz se há no trecho palavra que pode ser de alguém: nem ligação nem comum.
func identifica(ps []palavra) bool {
	return slices.ContainsFunc(ps, func(p palavra) bool { return !ligacoes[p.base] && !comum(p.base) })
}

// tirarSemCadastro marca o nome próprio e o logradouro que o tema escreve com maiúscula, e os que a conversa cita, de
// qualquer jeito que o tema os escreva.
func tirarSemCadastro(ps, ditas []palavra) {
	noTema := enderecos(ps) // antes dos nomes: "avenida Maria Souza" sai com a avenida
	doTema := slices.Concat(nomesProprios(ps), emMaiusculas(ps, false), empresas(ps), comPapel(ps))
	marcar(ps, doTema, func(p palavra) bool { return !conhecida(p) })
	for _, t := range doTema {
		tirarSobrenomeComum(ps, ps[t[0]:t[1]+1], false)
	}
	for i := 1; i < len(ps); i++ {
		if n := sufixoDeEmpresa(ps, i); n > 0 && ps[i-1].sai && ps[i].junto {
			ps[i].sai, ps[i+n-1].sai = true, true
		}
	}
	marcar(ps, noTema, func(palavra) bool { return true })
	for _, t := range enderecos(ditas) {
		tirarIgual(ps, ditas[t[0]:t[1]+1])
	}
	for _, t := range empresas(ditas) {
		if maiuscula(ditas[t[0]]) {
			tirarIgual(ps, ditas[t[0]:t[1]+1])
		}
	}
	for _, t := range slices.Concat(nomesProprios(ditas), emMaiusculas(ditas, true)) {
		citado := ditas[t[0] : t[1]+1]
		tirarIgual(ps, citado)
		if citado[0].comeca && !ehPrimeiroNome(citado[0]) { // "Pesquise Maria Souza": o verbo não é da pessoa
			citado = citado[1:]
		}
		tirarSobrenomeComum(ps, citado, false)
		citado = semAssunto(ps, citado)
		tirarSoltas(ps, func(i int) bool { return daPessoa(ps, citado, i) })
	}
	tirarSoltas(ps, func(i int) bool { // "a Joana ligou": o primeiro nome sozinho
		p := ps[i]
		return maiuscula(p) && ehPrimeiroNome(p) && !nomeQueEPalavra[p.base] && citadaCom(ditas, p.base, comoNome)
	})
}

func marcar(ps []palavra, trechos [][2]int, sai func(palavra) bool) {
	for _, t := range trechos {
		for i := t[0]; i <= t[1]; i++ {
			ps[i].sai = ps[i].sai || sai(ps[i])
		}
	}
}

// tirarSoltas marca a palavra que é de alguém, fora do santo, da norma e do lugar que a têm no nome.
func tirarSoltas(ps []palavra, deAlguem func(int) bool) {
	for i, p := range ps {
		if utf8.RuneCountInString(p.base) > 2 && !ligacoes[p.base] && !comum(p.base) && deAlguem(i) &&
			(i == 0 || !santos[ps[i-1].base] && !normas[ps[i-1].base]) && !publico(ps, i) {
			ps[i].sai = true
		}
	}
}

// tirarIgual marca as palavras do trecho onde o tema as repete em sequência.
func tirarIgual(ps, trecho []palavra) {
	for i := 0; i+len(trecho) <= len(ps); i++ {
		if slices.EqualFunc(ps[i:i+len(trecho)], trecho, func(a, b palavra) bool { return a.base == b.base }) {
			for j := range trecho {
				ps[i+j].sai = true
			}
		}
	}
}

// nomesProprios acha as sequências de duas ou mais palavras com inicial maiúscula que têm um primeiro nome conhecido.
func nomesProprios(ps []palavra) [][2]int {
	var out [][2]int
	for i := 0; i < len(ps); i++ {
		if !maiuscula(ps[i]) {
			continue
		}
		if fim, ok := nomeDaNorma(ps, i); ok {
			i = fim
			continue
		}
		fim := fimDoNome(ps, i)
		conhecido := false
		for j := i; j <= fim; j++ {
			conhecido = conhecido || ehPrimeiroNome(ps[j]) && (j == 0 || !santos[ps[j-1].base]) && !publico(ps, j)
		}
		if fim > i && conhecido {
			out = append(out, [2]int{i, fim})
		}
		i = fim
	}
	return out
}

// nomeDaNorma diz se em i começa o nome que batiza a norma ("Lei Maria da Penha") e onde ele acaba: antes do "e".
func nomeDaNorma(ps []palavra, i int) (fim int, ok bool) {
	if normas[ps[i].base] && i+1 < len(ps) && ps[i+1].junto {
		i++
	}
	if i == 0 || !normas[ps[i-1].base] || !ps[i].junto || !maiuscula(ps[i]) || !ehPrimeiroNome(ps[i]) {
		return 0, false
	}
	fim = fimDoNome(ps, i)
	for j := i; j <= fim; j++ {
		if ps[j].base == "e" {
			return j, true
		}
	}
	return fim, true
}

// fimDoNome anda pelas palavras com maiúscula a partir de i, passando por "de", "da" e "e"; sigla ("INSS") não é nome.
func fimDoNome(ps []palavra, i int) int {
	fim := i
	for j := i + 1; j < len(ps) && ps[j].junto; j++ {
		if maiuscula(ps[j]) && ehSigla(ps[j]) == ehSigla(ps[fim]) {
			fim = j
		} else if !ligaNome[ps[j].base] {
			break
		}
	}
	return fim
}

// enderecos acha o logradouro com o nome próprio que o segue, sem número: "Rua das Flores".
func enderecos(ps []palavra) [][2]int {
	var out [][2]int
	for i := range ps {
		if !logradouros[ps[i].base] {
			continue
		}
		j := i + 1
		for j < len(ps) && (ps[j].junto || ps[i].base == "av") && ligaNome[ps[j].base] {
			j++
		}
		if j < len(ps) && (ps[j].junto || ps[i].base == "av") && maiuscula(ps[j]) {
			out = append(out, [2]int{i, fimDoNome(ps, j)})
		}
	}
	return out
}

// assunto conta as palavras diferentes que dizem do que o tema trata.
func assunto(tema string) int {
	vistas := map[string]bool{}
	for _, p := range palavrasDe(tema) {
		if utf8.RuneCountInString(p.base) > 2 && !ligacoes[p.base] && !titulos[p.base] && p.base != "processo" && p.base != "caso" {
			vistas[p.base] = true
		}
	}
	return len(vistas)
}

// citadaCom diz se a palavra aparece no texto do jeito dado.
func citadaCom(ps []palavra, base string, jeito func([]palavra, int) bool) bool {
	for i := range ps {
		if ps[i].base == base && jeito(ps, i) {
			return true
		}
	}
	return false
}
