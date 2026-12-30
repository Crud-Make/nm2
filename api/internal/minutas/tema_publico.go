package minutas

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// maxRunasTema é o teto do tema que sai para a pesquisa na internet (spec 107, item 2).
const maxRunasTema = 200

// tirado fica no lugar do que saiu até o tema ser refeito (caractere de uso privado: não há no texto de ninguém).
const tirado = "\uE000"

var (
	// foraDoTema vira espaço marcado antes de separar as palavras: link, ID do sistema e endereço em minúscula.
	foraDoTema = []*regexp.Regexp{
		regexp.MustCompile(`(?i)https?://\S+|www\.\S+|\b[a-z0-9-]+(?:\.[a-z0-9-]+)*\.(?:com|br|org|net|gov|app|io)\b(?:/\S*)?`),
		regexp.MustCompile(`(?i)[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}`),
		regexp.MustCompile(`(?i)\b(?:rua|av\.?|avenida|travessa|alameda|praça)\s+[^,;\d]{1,80}?,?\s*(?:n[º°o]?\.?\s*)?\d+`),
		regexp.MustCompile(`#\d+`),
	}
	// numeroPublico é o que parece dado pessoal pelo tamanho e não é: "14.133/2021", "28/12/2026".
	numeroPublico = regexp.MustCompile(`^(?:\d{1,2}\.?\d{3}/(?:\d{2}|\d{4})|\d{1,2}/\d{1,2}/\d{4})$`)
	soNumero      = regexp.MustCompile(`^[+(]?\d[\d()./-]*$`)
	idDoSistema   = regexp.MustCompile(`(?i)^\d[0-9a-z]{6,}$`)
	palavraDoTema = regexp.MustCompile(`[\p{L}\p{N}]+|` + tirado)
	// papelPrivado acha na conversa o nome de quem é parte do caso, mesmo sem cadastro.
	papelPrivado = regexp.MustCompile(`(?i:\b(?:client[ea]|autora?|r[ée]u|parte contr[áa]ria|requerente|requerid[oa]|testemunha|paciente|segurad[oa]|lead|sr|sra|dona|seu)\b\.?)(?:\s+é|:)?\s+(\p{Lu}\p{L}+(?:\s+(?:d[aeo]s?\s+)?\p{Lu}\p{L}+)*)`)
)

var (
	ligacoes = conjunto("a as o os e de da do das dos em no na nos nas para pra pro por pela pelo com sem sobre ao aos um uma que qual quais como contra entre")
	titulos  = conjunto("sr sra dr dra dona seu doutor doutora cliente clienta autor autora reu requerente requerida requerido testemunha paciente segurado segurada lead")
	rotulos  = conjunto("cpf cnpj rg cep telefone celular fone email endereco id")
	// antesDeLugar: "em Salvador", "São Paulo", "Lei Maria da Penha" não falam da pessoa cadastrada.
	antesDeLugar = conjunto("em no na nos nas sao santa santo lei")
	artigos      = conjunto("o a do da ao para pra pro pela pelo com")
	// nomeQueEPalavra são primeiros nomes que o tema público usa como palavra: só contam com sinal de que é gente.
	nomeQueEPalavra = conjunto("rosa vitoria gloria graca aparecida conceicao cruz luz flor salvador natal jesus augusto socorro")
)

func conjunto(s string) map[string]bool {
	m := map[string]bool{}
	for _, p := range strings.Fields(s) {
		m[p] = true
	}
	return m
}

// palavra é uma palavra do texto: como veio, sem acento e em minúscula, e onde está.
type palavra struct {
	texto, base string
	ini, fim    int
	comeca      bool // abre a frase
	junto       bool // só espaço, hífen ou apóstrofo a separa da anterior
	sai         bool
}

func palavrasDe(texto string) []palavra {
	var ps []palavra
	ultimo := 0
	for _, l := range palavraDoTema.FindAllStringIndex(texto, -1) {
		ps = append(ps, palavra{texto: texto[l[0]:l[1]], base: semAcento(texto[l[0]:l[1]]), ini: l[0], fim: l[1],
			comeca: len(ps) == 0 || strings.ContainsAny(texto[ultimo:l[0]], ".!?:\n"),
			junto:  len(ps) > 0 && strings.Trim(texto[ultimo:l[0]], " -'’") == "", sai: texto[l[0]:l[1]] == tirado})
		ultimo = l[1]
	}
	return ps
}

func semAcento(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(strings.ToLower(s)))
}

// PalavrasDoTema são as palavras com que se procuram os nomes cadastrados que o tema pode citar, sem acento.
func PalavrasDoTema(tema string) []string {
	var out []string
	for _, p := range palavrasDe(norm.NFC.String(tema)) {
		if utf8.RuneCountInString(p.base) > 1 && !ligacoes[p.base] && !slices.Contains(out, p.base) {
			out = append(out, p.base)
		}
	}
	return out
}

// Por que o tema não sai (spec 115, item 10).
const (
	TemaComDado    = "dado_do_escritorio"
	TemaSemAssunto = "sem_assunto"
)

// TemaPublico é o LimparTema do texto que ninguém escreveu como tema (a pergunta inteira, a ida do coordenador): acima do
// teto ele conta o caso, e encurtá-lo mandaria o começo do caso para fora. ok falso é não sair.
func TemaPublico(tema, conversa string, nomes []string) (limpo string, ok bool) {
	if utf8.RuneCountInString(emUmaLinha(tema)) > maxRunasTema {
		return "", false
	}
	limpo, recusa := LimparTema(tema, conversa, nomes)
	return limpo, recusa == ""
}

// LimparTema tira do tema o que identifica alguém do escritório ou um caso, para ele poder sair na pesquisa da internet
// (spec 107, item 2), e só depois de limpo o encurta. nomes são os cadastrados que dividem palavra com o tema; a conversa
// diz de quem se fala. recusa vazia é poder sair.
func LimparTema(tema, conversa string, nomes []string) (limpo, recusa string) {
	tema = emUmaLinha(tema)
	marcado, err := novoAnonimizador().tarjarGuardado(tema, "o tema")
	if err != nil {
		return "", TemaComDado
	}
	marcado = reMarcador.ReplaceAllString(marcado, tirado)
	for _, re := range foraDoTema {
		marcado = re.ReplaceAllString(marcado, " "+tirado+" ")
	}
	conversa = norm.NFC.String(conversa)
	marcado = semNumeroPrivado(semCodigoInterno(marcado, conversa))
	for _, m := range papelPrivado.FindAllStringSubmatch(conversa, -1) {
		if identifica(nomeDe(m[1])) {
			nomes = append(nomes, m[1])
		}
	}
	ps, ditas := palavrasDe(marcado), palavrasDe(conversa)
	for _, n := range nomes {
		tirarNome(ps, ditas, nomeDe(n))
	}
	tirarSemCadastro(ps, ditas)
	inteiro := juntar(marcado, ps)
	if sobrou(inteiro) {
		return "", TemaComDado
	}
	limpo = encurtar(inteiro)
	tirou := slices.ContainsFunc(ps, func(p palavra) bool { return p.sai })
	switch n := assunto(limpo); {
	case n > 1, n == 1 && !tirou && limpo == inteiro: // do que saiu sobrou uma palavra só: não dá para saber se ainda é o assunto
		return limpo, ""
	case tirou:
		return "", TemaComDado
	}
	return "", TemaSemAssunto
}

func emUmaLinha(tema string) string { return strings.Join(strings.Fields(norm.NFC.String(tema)), " ") }

// semNumeroPrivado marca o número comprido (CNJ, documento, telefone, também o separado por espaços) e o ID do sistema.
func semNumeroPrivado(tema string) string {
	campos := strings.Fields(tema)
	for i := 0; i < len(campos); i++ {
		fim, digitos := i, 0
		for fim < len(campos) && soNumero.MatchString(aparado(campos[fim])) {
			digitos += len(soDigitos(campos[fim]))
			fim++
		}
		c := aparado(campos[i])
		switch n := len(soDigitos(c)); {
		case fim-i > 1 && digitos > 8 && !slices.ContainsFunc(campos[i:fim], func(s string) bool { return numeroPublico.MatchString(aparado(s)) }):
			for j := i; j < fim; j++ {
				campos[j] = tirado
			}
		case n > 6 && !numeroPublico.MatchString(c) && !recursoPublico(campos, i),
			n > 1 && n < len(c) && idDoSistema.MatchString(c):
			campos[i] = tirado
		}
	}
	return strings.Join(campos, " ")
}

func aparado(s string) string { return strings.Trim(s, ".,;:!?\"'") }

// nomeDe são as palavras de um nome cadastrado, sem título nem ligação.
func nomeDe(nome string) []palavra {
	ps := palavrasDe(norm.NFC.String(nome))
	for len(ps) > 1 && titulos[ps[0].base] {
		ps = ps[1:]
	}
	return slices.DeleteFunc(ps, func(p palavra) bool { return ligacoes[p.base] || utf8.RuneCountInString(p.base) < 2 })
}

// tirarNome marca o que o tema traz do nome: inteiro, sempre; em parte ou solto, quando a conversa cita a pessoa ou o
// jeito de escrever mostra que é gente ("o João", "dona Rosa"). "Outubro rosa" e "feriado na Bahia" ficam.
func tirarNome(ps, ditas, nome []palavra) {
	if len(nome) == 0 {
		return
	}
	citada := len(trechosDoNome(ditas, nome, false)) > 0
	for _, t := range trechosDoNome(ps, nome, citada) {
		for i := t[0]; i <= t[1]; i++ {
			ps[i].sai = true
		}
	}
	for i := range ps {
		if ps[i].sai || comum(ps[i].base) || !doNome(nome, ps[i].base) {
			continue
		}
		primeiro := ps[i].base == nome[0].base
		ps[i].sai = citada || comTitulo(ps, i) || citadaCom(ditas, ps[i].base, comTitulo) || primeiro && ehPessoa(ps, ditas, i)
	}
}

func doNome(nome []palavra, base string) bool {
	return slices.ContainsFunc(nome, func(n palavra) bool { return n.base == base })
}

// trechosDoNome acha as sequências de duas ou mais palavras do nome. Em parte, só com o primeiro nome no meio, ou com a
// pessoa já citada, e nunca só com palavra comum: sobrenome e apelido de contato ("Ana Auxílio Maternidade") também são assunto.
func trechosDoNome(ps, nome []palavra, citada bool) [][2]int {
	var out [][2]int
	for i := 0; i < len(ps); i++ {
		if !doNome(nome, ps[i].base) {
			continue
		}
		vistas, ultimo := map[string]bool{}, i
		for j := i; j < len(ps) && (doNome(nome, ps[j].base) || ligacoes[ps[j].base]); j++ {
			if doNome(nome, ps[j].base) {
				vistas[ps[j].base], ultimo = true, j
			}
		}
		inteiro := !slices.ContainsFunc(nome, func(n palavra) bool { return !vistas[n.base] })
		lugar := i > 0 && antesDeLugar[ps[i-1].base] || antesDeLugar[nome[0].base]
		if len(vistas) > 1 && (inteiro || identifica(ps[i:ultimo+1]) && (citada || vistas[nome[0].base] && !lugar)) {
			out = append(out, [2]int{i, ultimo})
		}
		i = ultimo
	}
	return out
}

func comTitulo(ps []palavra, i int) bool { return i > 0 && titulos[ps[i-1].base] }

// citadaCom diz se a palavra aparece no texto do jeito dado.
func citadaCom(ps []palavra, base string, jeito func([]palavra, int) bool) bool {
	for i := range ps {
		if ps[i].base == base && jeito(ps, i) {
			return true
		}
	}
	return false
}

// ehPessoa decide o primeiro nome solto de alguém cadastrado.
func ehPessoa(ps, ditas []palavra, i int) bool {
	p := ps[i]
	if antesDeLugar[p.base] || i > 0 && antesDeLugar[ps[i-1].base] {
		return false
	}
	conhecido := primeirosNomes[p.base] || primeirosNomes[strings.ToLower(p.texto)]
	switch {
	case conhecido && !nomeQueEPalavra[p.base]:
		return true
	case comoNome(ps, i), citadaCom(ditas, p.base, comoNome):
		return true
	case conhecido:
		return comArtigo(ps, i) || citadaCom(ditas, p.base, comArtigo) ||
			citadaCom(ditas, p.base, func(d []palavra, k int) bool { return d[k].comeca })
	}
	return false
}

func comArtigo(ps []palavra, i int) bool { return i > 0 && !ps[i].comeca && artigos[ps[i-1].base] }

// comoNome é a palavra com só a inicial maiúscula depois de uma em minúscula: "aposentadoria de Adeilton".
func comoNome(ps []palavra, i int) bool {
	if i == 0 || ps[i].comeca || antesDeLugar[ps[i-1].base] {
		return false
	}
	r := []rune(ps[i].texto)
	return len(r) > 2 && unicode.IsUpper(r[0]) && !unicode.IsUpper(r[1]) && ps[i-1].texto == strings.ToLower(ps[i-1].texto)
}

// juntar refaz o tema sem o que saiu, com a ligação, o título e o rótulo que vinham antes ("do cliente João", "CPF 1").
func juntar(tema string, ps []palavra) string {
	for i := len(ps) - 2; i >= 0; i-- {
		if ps[i+1].sai && (ligacoes[ps[i].base] || titulos[ps[i].base] || rotulos[ps[i].base]) {
			ps[i].sai = true
		}
	}
	var b strings.Builder
	pos := 0
	for i, p := range ps {
		if !p.sai {
			b.WriteString(tema[pos:p.ini])
			b.WriteString(p.texto)
		} else if i > 0 {
			b.WriteString(" ")
		}
		pos = p.fim
	}
	b.WriteString(tema[pos:])
	return strings.Trim(strings.Join(strings.Fields(b.String()), " "), " ,;:-/(")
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
