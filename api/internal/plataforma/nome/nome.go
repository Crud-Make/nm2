// Package nome acha nome de gente escrito de ouvido: a palavra que soa igual ou que tem uma letra errada.
package nome

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

const (
	// minLetras é a partir de quantas letras uma errada ainda deixa a palavra reconhecível; menor que isso, só o som vale.
	minLetras = 6
	// maxNoAviso é quantos nomes a pergunta lista antes do "e".
	maxNoAviso = 5
)

// tratamentos vão na frente do nome de quem se fala e não estão no cadastro.
var tratamentos = []string{"sr", "sra", "dr", "dra", "seu", "dona", "senhor", "senhora", "doutor", "doutora"}

// Particulas ficam fora do nome procurado: quem escreve de ouvido troca ou esquece.
var Particulas = slices.Concat([]string{"de", "da", "do", "das", "dos", "e"}, tratamentos)

// palavra é uma palavra do nome nas formas que se comparam.
type palavra struct {
	escrita string // como veio
	igual   string // minúscula e sem acento
	som     string // a mesma para grafias que se leem igual; vazio quando tem número
}

// Termo é o nome procurado, em palavras.
type Termo []palavra

// Achado é como o nome procurado está escrito no texto e quantas palavras dele têm uma letra diferente (zero: soa igual).
type Achado struct {
	Escrito string
	Letras  int
}

// Ler separa o nome procurado em palavras, sem as partículas.
func Ler(s string) Termo {
	return slices.DeleteFunc(palavras(s), func(p palavra) bool { return slices.Contains(Particulas, p.igual) })
}

// SemTratamento tira o "dona" ou o "dr." da frente do nome procurado.
func SemTratamento(s string) string {
	for {
		s = strings.TrimSpace(s)
		primeira, resto, _ := strings.Cut(s, " ")
		if resto == "" || !slices.Contains(tratamentos, semAcento(strings.TrimRight(primeira, "."))) {
			return s
		}
		s = resto
	}
}

// Em diz se todas as palavras do nome estão no texto, em qualquer ordem, e como estão escritas lá.
func (t Termo) Em(texto string) (Achado, bool) {
	ps, a := palavras(texto), Achado{}
	escritas := make([]string, 0, len(t))
	for _, p := range t {
		melhor, letras := -1, 2
		for i, q := range ps {
			if n, ok := p.parecida(q); ok && n < letras {
				melhor, letras = i, n
			}
		}
		if melhor < 0 {
			return Achado{}, false
		}
		a.Letras += letras
		escritas = append(escritas, ps[melhor].escrita)
	}
	a.Escrito = strings.Join(escritas, " ")
	return a, len(t) > 0
}

// Igual diz se todas as palavras do nome estão no texto como foram escritas, sem ligar para acento, caixa e ordem.
func (t Termo) Igual(texto string) bool { return len(t) > 0 && len(t.Fora(texto)) == 0 }

// Fora são as palavras do nome que não estão no texto, como foram escritas, com a mesma comparação do Igual.
func (t Termo) Fora(texto string) []string {
	ps := palavras(texto)
	var fora []string
	for _, p := range t {
		if !slices.ContainsFunc(ps, func(q palavra) bool { return p.igual == q.igual }) {
			fora = append(fora, p.escrita)
		}
	}
	return fora
}

// Aviso diz que o nome não existe como foi escrito e qual é o mais parecido; mais de um vira pergunta. Sem saber o nome
// usado, diz só que o resultado é de nome parecido.
func Aviso(procurado string, parecidos []string) string {
	var ns []string
	for _, n := range parecidos {
		if !slices.ContainsFunc(ns, func(ja string) bool { return semAcento(ja) == semAcento(n) }) {
			ns = append(ns, n)
		}
	}
	switch len(ns) {
	case 0:
		return fmt.Sprintf("Não achei %q escrito assim; o que aparece é de nome parecido.", procurado)
	case 1:
		return fmt.Sprintf("Não achei %q; o nome mais parecido é %s.", procurado, ns[0])
	}
	mostra := min(len(ns)-1, maxNoAviso)
	ultimo := ns[len(ns)-1]
	if len(ns) > maxNoAviso+1 {
		ultimo = fmt.Sprintf("mais %d", len(ns)-maxNoAviso)
	}
	return fmt.Sprintf("Não achei %q; os nomes mais parecidos são %s e %s. Qual deles é o certo?", procurado,
		strings.Join(ns[:mostra], ", "), ultimo)
}

func palavras(s string) []palavra {
	campos := strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.Is(unicode.Mn, r)
	})
	ps := make([]palavra, 0, len(campos))
	for _, c := range campos {
		p := palavra{escrita: c, igual: semAcento(c)}
		if !strings.ContainsFunc(c, unicode.IsNumber) {
			p.som = somDe(c)
		}
		ps = append(ps, p)
	}
	return ps
}

// parecida compara duas palavras; letras é 0 quando são iguais ou soam igual e 1 quando diferem numa letra. Número só vale igual.
func (p palavra) parecida(q palavra) (letras int, ok bool) {
	switch {
	case p.igual == q.igual || p.som != "" && p.som == q.som:
		return 0, true
	case p.som == "" || q.som == "" || min(len(p.igual), len(q.igual)) < minLetras:
		return 0, false
	}
	return 1, umaLetra(p.igual, q.igual, true) || umaLetra(p.som, q.som, false)
}

// umaLetra diz se as palavras diferem numa letra só: trocada, a mais, a menos ou duas vizinhas invertidas. No som (livre falso)
// consoante trocada é outro nome (William e Vivian). O começo e o fim mudam a pessoa (Nilson e Wilson, Fernando e Fernanda,
// Rafael e Rafaela, Claudine e Claudinei): ali só vale a troca que o ouvido não separa.
func umaLetra(a, b string, livre bool) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	comeco, da, db := diferenca(a, b)
	switch {
	case final(a) != final(b):
		return false
	case len(da) == 2 && len(db) == 2:
		return da[0] == db[1] && da[1] == db[0]
	case len(db) != 1:
		return false
	case da == "":
		return comeco > 0 && (comeco < len(a) || !vogal(db[0]))
	}
	return livre && comeco > 0 || strings.Contains("eie ouo", da+db)
}

// diferenca é onde as palavras deixam de ser iguais e o que sobra de cada uma sem o começo e o fim comuns; a é a menor.
func diferenca(a, b string) (comeco int, da, db string) {
	for comeco < len(a) && a[comeco] == b[comeco] {
		comeco++
	}
	fim := 0
	for fim < len(a)-comeco && a[len(a)-1-fim] == b[len(b)-1-fim] {
		fim++
	}
	return comeco, a[comeco : len(a)-fim], b[comeco : len(b)-fim]
}

// final é a vogal em que a palavra termina, fora o s, com e e i iguais e o e u iguais; vazio quando termina em consoante.
func final(p string) string {
	p = strings.TrimSuffix(p, "s")
	switch {
	case strings.HasSuffix(p, "a"):
		return "a"
	case strings.HasSuffix(p, "e"), strings.HasSuffix(p, "i"):
		return "e"
	case strings.HasSuffix(p, "o"), strings.HasSuffix(p, "u"):
		return "o"
	}
	return ""
}
