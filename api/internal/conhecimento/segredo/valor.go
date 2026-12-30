package segredo

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// guarda diz se a palavra, lida neste ponto da frase, é o valor do rótulo. Quanto mais longe dele, mais ela precisa ter
// cara de senha.
func (r *rastro) guarda(p string) bool {
	if r.classe == nenhuma || r.classe != daSenha && !r.ligado || conhecida(p) {
		return false
	}
	switch {
	case r.classe == doSistema:
		return deAcesso(p)
	case r.classe == daEntrada:
		return deAcesso(p) || comQue.MatchString(r.anterior) && digitada(p)
	case r.longe:
		return r.guardaLonge(p)
	case strings.ContainsAny(p, digitos):
		return r.guardaComNumero(p)
	}
	return r.ligado && r.guardaSemNumero(p)
}

// guardaSemNumero aceita o símbolo no meio e, na senha, as palavras juntas por hífen ou a palavra única que fecha a frase.
func (r *rastro) guardaSemNumero(p string) bool {
	if comSimboloDentro(p) || r.classe != daSenha {
		return comSimboloDentro(p)
	}
	return fraseComHifen.MatchString(p) || r.noFim && ehIsso.MatchString(r.anterior) && soLetras(p)
}

// guardaLonge só aceita a palavra com cara de senha, a data colada ("15031980") e o número logo depois de "é".
func (r *rastro) guardaLonge(p string) bool {
	switch dito := eVerbo.MatchString(r.anterior); {
	case numerado.MatchString(r.anterior):
		return false
	case seisAOito.MatchString(p):
		return dito || r.descrita || dataColada.MatchString(p)
	case r.descrita && misturada(strings.ToLower(p)): // a placa, a sigla
		return !ordinal.MatchString(p)
	case dito && fraseComHifen.MatchString(p):
		return true
	}
	return deAcesso(p)
}

// digitada é o que se escreve depois de "abre com", "entra com", "coloca".
func digitada(p string) bool {
	return quatroAOito.MatchString(p) && !ano.MatchString(p) || comSimboloDentro(p) || strings.Contains(p, "-") && deAcesso(strings.ReplaceAll(p, "-", ""))
}

func (r *rastro) guardaComNumero(p string) bool {
	n, letra := utf8.RuneCountInString(p), strings.ContainsFunc(p, unicode.IsLetter)
	switch {
	case strings.ContainsAny(p, simbolos):
		return n >= 5 && (letra || r.ligado)
	case numerado.MatchString(r.anterior):
		return false
	case letra:
		return n >= 6 && (r.ligado || letraENumero.MatchString(p))
	}
	return soNumeros.MatchString(p) && n >= 4 && r.guardaNumero(p, n)
}

// guardaNumero aceita de seis a oito números ao alcance do rótulo; com menos, ou no token comprido, só ao lado dele.
func (r *rastro) guardaNumero(p string, n int) bool {
	switch {
	case n > 8:
		return r.ligado && r.classe == doToken
	case n >= 6:
		return true
	case ano.MatchString(p):
		return r.ligado && r.classe == daSenha
	}
	return r.ligado || r.palavras <= pertoDele
}
