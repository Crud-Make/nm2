package citado

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

const minLetrasDoCurto = 3 // menor que isso é sigla ou apelido

// dita é uma palavra ou sinal do texto. comeco = começo de frase, onde a maiúscula não prova nome.
type dita struct {
	palavra                  string
	maiuscula, sinal, comeco bool
}

func partir(texto string) []dita {
	semCaixa := texto == strings.ToUpper(texto) // tudo em maiúscula não prova nada
	var out []dita
	fim, comeco := 0, true
	for _, p := range palavraOuSinal.FindAllStringIndex(texto, -1) {
		esta := texto[p[0]:p[1]]
		r, _ := utf8.DecodeRuneInString(esta)
		sinal := !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
		comeco = comeco || strings.Contains(texto[fim:p[0]], "\n")
		out = append(out, dita{simples([]string{esta})[0], unicode.IsUpper(r) && !semCaixa, sinal, comeco})
		fim, comeco = p[1], sinal && esta != ","
	}
	return out
}

// Curto é um primeiro nome de cliente dito sozinho no texto (spec 116, item 6).
type Curto struct {
	Palavra string
	IDs     []pgtype.UUID // mais de um = não identifica ninguém
	Tratado bool          // "seu", "dona" ou "cliente" na frente em alguma vez
}

// Curtos acha o primeiro nome dito sozinho. O que uma vez mostrou ser de outra pessoa ("Osvaldo Silva ligou, retorno pro
// Osvaldo?") não vale em ponto nenhum do texto.
func Curtos(texto string, clientes []Cliente) []Curto {
	ds := partir(texto)
	var out []Curto
	outraPessoa := map[string]bool{}
	for i, d := range ds {
		var donos []Cliente
		for _, c := range clientes {
			if !c.semPrimeiroNome && len(c.palavras) > 0 && c.palavras[0] == d.palavra && len(d.palavra) >= minLetrasDoCurto {
				donos = append(donos, c)
			}
		}
		if len(donos) == 0 {
			continue
		}
		outraPessoa[d.palavra] = outraPessoa[d.palavra] || deOutro(ds, i, donos)
		vale, tratado := valeSozinho(ds, i)
		j := slices.IndexFunc(out, func(c Curto) bool { return c.Palavra == d.palavra })
		if vale && j < 0 {
			novo := Curto{Palavra: d.palavra}
			for _, c := range donos {
				novo.IDs = append(novo.IDs, c.id)
			}
			out, j = append(out, novo), len(out)
		}
		if vale && tratado {
			out[j].Tratado = true
		}
	}
	return slices.DeleteFunc(out, func(c Curto) bool { return outraPessoa[c.Palavra] })
}

// deOutro diz se o que vem depois ou antes do primeiro nome mostra outra pessoa: "Osvaldo Silva", "Maria Clara".
func deOutro(ds []dita, i int, donos []Cliente) bool {
	if outroSobrenome(ds[i+1:], donos) {
		return true
	}
	ant := anterior(ds, i)
	if particula[ant.palavra] {
		return ant.palavra != "e" && i > 1 && palavraComum[ds[i].palavra] && prenomeComum[ds[i-2].palavra] // "Maria da Penha"
	}
	return prenomeComum[ant.palavra] || ant.maiuscula && !ant.comeco && !tratamento[ant.palavra] && !cargoOuLugar[ant.palavra]
}

// outroSobrenome olha a palavra depois do primeiro nome, pulando "de" e "da"; o nome certo já teria casado em Inteiros.
func outroSobrenome(depois []dita, donos []Cliente) bool {
	for _, d := range depois {
		if d.sinal || d.comeco || d.palavra == "e" {
			return false
		}
		if !particula[d.palavra] {
			return d.maiuscula || sobrenomeComum[d.palavra] || prenomeComum[d.palavra] ||
				slices.ContainsFunc(donos, func(c Cliente) bool { return slices.Contains(c.palavras[1:], d.palavra) })
		}
	}
	return false
}

// valeSozinho diz se ali o primeiro nome é de gente, e não a palavra comum, o lugar ou a autoridade.
func valeSozinho(ds []dita, i int) (vale, tratado bool) {
	d, ant, antes := ds[i], anterior(ds, i), dita{}
	if i > 1 {
		antes = ds[i-2]
	}
	switch {
	case tratamento[ant.palavra]:
		return ant.palavra != "senhora" || antes.palavra != "nossa", true
	case cargoOuLugar[ant.palavra] || festaOuCidade[d.palavra]:
		return false, false
	case !palavraComum[d.palavra]:
		return true, false
	}
	lugar := slices.Contains([]string{"em", "no", "na", "nos", "nas"}, ant.palavra) || particula[ant.palavra] && cargoOuLugar[antes.palavra]
	return d.maiuscula && !d.comeco && !lugar, false
}

// anterior é a palavra antes da i, pulando o ponto da abreviação ("Sr. Osvaldo") e os dois-pontos ("cliente: Osvaldo").
func anterior(ds []dita, i int) dita {
	if i == 0 {
		return dita{}
	}
	ant := ds[i-1]
	if i > 1 && (ant.palavra == ":" || ant.palavra == "." && slices.Contains([]string{"sr", "sra", "dr", "dra"}, ds[i-2].palavra)) {
		return ds[i-2]
	}
	if ant.sinal || ds[i].comeco {
		return dita{}
	}
	return ant
}
