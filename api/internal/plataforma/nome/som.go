package nome

import (
	"slices"
	"strings"
	"unicode"
)

var (
	acentos = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
		"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o", "ú", "u", "ù", "u", "û", "u",
		"ü", "u", "ñ", "n")
	// grafias junta as que se leem igual; a que depende da letra seguinte vem antes da letra sozinha. L e N são lh e nh, que
	// não são h mudo.
	grafias = strings.NewReplacer(
		"chr", "kr", "ch", "x", "sh", "x", // Christian e Cristian, Sheila e Cheila
		"ph", "f", "th", "t", "lh", "L", "nh", "N", "h", "",
		"ct", "t", "pt", "t", // Victor e Vitor, Baptista e Batista
		"ce", "se", "ci", "si", "cy", "si", "ç", "s", "c", "k",
		"que", "ke", "qui", "ki", "quy", "ki", "q", "k",
		"gue", "ge", "gui", "gi", "ge", "je", "gi", "ji", "gy", "ji", // Gerson e Jerson
		"z", "s", "y", "i", "w", "v")
)

func semAcento(p string) string { return strings.ReplaceAll(minuscula(p), "ç", "c") }

// minuscula tira o acento, junto ou separado da letra, e deixa o ç, que tem som próprio.
func minuscula(p string) string {
	return acentos.Replace(strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, p))
}

// somDe é a chave do som da palavra: sem letra dobrada, com m e n iguais no fim da sílaba (Umbuzeiro e Unbuzeiro, Miriam e
// Mirian), com o "e" que se ouve antes do s inicial (Stela e Estela) e depois do t final (Elizabeth e Elisabete).
func somDe(p string) string {
	letras := []rune(grafias.Replace(minuscula(p)))
	som := make([]rune, 0, len(letras)+2)
	for i, r := range letras {
		fim := i == len(letras)-1
		if !fim && letras[i+1] == r {
			continue
		}
		if r == 'm' && (fim || !vogal(letras[i+1])) {
			r = 'n'
		}
		som = append(som, r)
	}
	if len(som) > 1 && som[0] == 's' && !vogal(som[1]) {
		som = slices.Insert(som, 0, 'e')
	}
	if len(som) > 0 && som[len(som)-1] == 't' {
		som = append(som, 'e')
	}
	return string(som)
}

func vogal[L byte | rune](l L) bool { return strings.ContainsRune("aeiou", rune(l)) }
