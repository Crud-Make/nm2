package minutas

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Os sinais de que há nome sem cadastro e sem primeiro nome conhecido: a caixa, o sufixo de empresa e o papel no caso.

// emMaiusculas acha o nome que só a caixa denuncia, no meio do texto em minúscula ("aposentadoria de QUITERIA QUIXABA");
// soNoMeio falso aceita também a frase toda em maiúscula, do primeiro nome conhecido em diante ("PENSÃO DE ANA LIMA").
func emMaiusculas(ps []palavra, soNoMeio bool) [][2]int {
	var out [][2]int
	for i := 0; i < len(ps); i++ {
		if fim, ok := nomeDaNorma(ps, i); ok {
			i = fim
			continue
		}
		if !grita(ps[i]) {
			continue
		}
		fim := i
		for j := i + 1; j < len(ps) && ps[j].junto && (grita(ps[j]) || ligaNome[ps[j].base]); j++ {
			if grita(ps[j]) {
				fim = j
			}
		}
		if ini, ok := nomeGritado(ps, i, fim); ok && (noMeio(ps, i, fim) || !soNoMeio && ehPrimeiroNome(ps[ini])) {
			out = append(out, [2]int{ini, fim})
		}
		i = fim
	}
	return out
}

// nomeGritado diz onde o nome começa no trecho em maiúscula: duas palavras que não são públicas, e não só siglas.
func nomeGritado(ps []palavra, i, fim int) (ini int, ok bool) {
	n, longa := 0, false
	for j := i; j <= fim; j++ {
		if !grita(ps[j]) || conhecida(ps[j]) || publico(ps, j) || santos[ps[j].base] || j > 0 && santos[ps[j-1].base] {
			continue
		}
		if n++; n == 1 {
			ini = j
		}
		longa = longa || !ehSigla(ps[j])
	}
	return ini, n > 1 && longa
}

// noMeio diz se a mesma frase segue em minúscula antes ou depois do trecho; "em SÃO JOSÉ" é lugar.
func noMeio(ps []palavra, ini, fim int) bool {
	antes := ini > 0 && !ps[ini].comeca
	if antes && antesDeLugar[ps[ini-1].base] {
		return false
	}
	return antes && minuscula(ps[ini-1]) || fim+1 < len(ps) && !ps[fim+1].comeca && minuscula(ps[fim+1])
}

func minuscula(p palavra) bool {
	r, _ := utf8.DecodeRuneInString(p.texto)
	return unicode.IsLower(r)
}

// empresas acha o nome antes do sufixo, sem ele e sem a palavra comum das pontas: "Varejo Azul Ltda", "da mandacaru s/a".
// Em minúscula, só depois de artigo, "contra" ou palavra comum ("construtora mandacaru ltda"): "como encerrar ltda" não é nome.
func empresas(ps []palavra) [][2]int {
	var out [][2]int
	for i := range ps {
		if sufixoDeEmpresa(ps, i) == 0 {
			continue
		}
		ini, fim := i, -1
		for j := i - 1; j >= 0 && ps[j+1].junto; j-- {
			if daEmpresa(ps, j) {
				ini, fim = j, max(fim, j)
			} else if !(maiuscula(ps[j]) && conhecida(ps[j])) && !(ligaNome[ps[j].base] && j > 0 && maiuscula(ps[j-1])) {
				break
			}
		}
		if fim >= 0 && (maiuscula(ps[ini]) || ini > 0 && chamaEmpresa(ps[ini-1].base)) {
			out = append(out, [2]int{ini, fim})
		}
	}
	return out
}

func chamaEmpresa(base string) bool { return artigos[base] || base == "contra" || comum(base) }

func daEmpresa(ps []palavra, i int) bool {
	return !ligacoes[ps[i].base] && !conhecida(ps[i]) && !ehTitulo(ps, i) && sufixoDeEmpresa(ps, i) == 0 &&
		(maiuscula(ps[i]) || !reNaoENome.MatchString(ps[i].base))
}

// sufixoDeEmpresa conta as palavras do sufixo que começa em i: uma em "Ltda", duas em "S.A." e "S/A". "ME" só em maiúscula.
func sufixoDeEmpresa(ps []palavra, i int) int {
	p := ps[i]
	switch {
	case ehSufixo(p):
		return 1
	case p.base == "s" && i+1 < len(ps) && ps[i+1].base == "a" && !ps[i+1].junto && ps[i+1].ini == p.fim+1:
		return 2
	}
	return 0
}

func ehSufixo(p palavra) bool { return sufixos[p.base] || p.texto == "ME" || p.texto == "SA" }

// comPapel acha o nome que o próprio tema põe depois do papel: "cliente fulano beltrano", "dona quitéria", "o réu Quixaba".
// Em minúscula e fora do tratamento são precisas duas palavras: uma só costuma ser qualidade ("paciente oncológico").
func comPapel(ps []palavra) [][2]int {
	var out [][2]int
	for i := range len(ps) - 1 {
		if !ehTitulo(ps, i) || ps[i].base == "seu" {
			continue
		}
		n, fim := nomeEm(ps, i+1)
		if n > 1 || n == 1 && (tratamentos[ps[i].base] || minuscula(ps[i]) && maiuscula(ps[i+1])) {
			out = append(out, [2]int{i + 1, fim})
		}
	}
	return out
}

// ehTitulo diz se a palavra i é o papel ou o tratamento de alguém; em "Nossa Senhora" não é.
func ehTitulo(ps []palavra, i int) bool {
	return titulos[ps[i].base] && (i == 0 || ps[i-1].base != "nossa")
}

// nomeEm conta as palavras de nome a partir de i, passando por "da", e diz onde a última está.
func nomeEm(ps []palavra, i int) (n, fim int) {
	for j := i; j < len(ps) && (j == i || ps[j].junto); j++ {
		if ps[j].sai || pareceNome(ps[j]) {
			n, fim = n+1, j
		} else if n == 0 || !ligaNome[ps[j].base] {
			break
		}
	}
	return n, fim
}

func pareceNome(p palavra) bool {
	r, _ := utf8.DecodeRuneInString(p.texto)
	return unicode.IsLetter(r) && len(p.base) > 1 && !ligacoes[p.base] && !conhecida(p) && !titulos[p.base] && !ehSigla(p) &&
		!naoENome[strings.TrimSuffix(p.base, "s")] && !naoENome[p.base] && (ehPrimeiroNome(p) || !reNaoENome.MatchString(p.base))
}

// semLugar é o trecho do nome até onde começa o lugar: de "Ana Santos em Santos", "Ana Santos". O resto se decide palavra por palavra.
func semLugar(ps, nome []palavra, t [2]int) [2]int {
	if ps[t[0]].base != nome[0].base && !comTitulo(ps, t[0]) && noNome(lugarComposto, ps, t[0]) && noNome(lugarComposto, ps, t[1]) {
		return [2]int{t[0], t[0] - 1} // "no Espírito Santo"
	}
	for i := t[0]; i <= t[1]; i++ {
		if emLugar[ps[i].base] {
			return [2]int{t[0], i - 1}
		}
	}
	return t
}

// deLugar diz se a palavra i do tema, que também é do nome de alguém citado, é de um lugar (spec 116, item 30): "São Paulo", "Porto
// Alegre", "governo da Bahia" e, no sobrenome, o que vem depois de "em" ("em Santos"). Na dúvida é a pessoa.
func deLugar(ps, nome []palavra, i int) bool {
	antes := ""
	if i > 0 {
		antes = ps[i-1].base
	}
	primeiro := ps[i].base == nome[0].base || ehPrimeiroNome(ps[i])
	switch {
	case publico(ps, i), noNome(sinalDeLugar, ps, i):
		return true
	case comSanto(ps, i):
		return !doNome(nome, antes)
	case noNome(lugarComposto, ps, i):
		return !comTitulo(ps, i)
	case primeiro:
		return false
	case ehPrimeiroNome(nome[0]), noNome(lugarOuSobrenome, ps, i):
		return emLugar[antes]
	}
	return antes == "em" && !comum(nome[0].base) && !daLei[nome[0].base] // pode ser empresa: "na Mandacaru"
}

// daPessoa diz se a palavra i do tema é do nome citado e não de um lugar.
func daPessoa(ps, nome []palavra, i int) bool {
	return doNome(nome, ps[i].base) && !deLugar(ps, nome, i)
}

// comSanto diz se a palavra i completa "São", "Santo" ou "Santa".
func comSanto(ps []palavra, i int) bool {
	if i == 0 || !santos[ps[i-1].base] {
		return false
	}
	return ps[i-1].base != "sao" || maiuscula(ps[i-1]) || i > 1 && antesDoSanto[ps[i-2].base]
}
