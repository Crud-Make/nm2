package contato

import (
	"regexp"
	"strings"
)

// Nivel do pedido de parar de receber; só o inequívoco bloqueia (quem desfaz é uma pessoa).
type Nivel int

// Os níveis da detecção.
const (
	NaoPede    Nivel = iota
	Provavel         // "me deixa em paz", "chega": a IA para e passa ao humano
	Inequivoco       // palavra isolada, ou verbo de parar com objeto de comunicação
)

// MotivoPediuParaParar é o motivo gravado no bloqueio.
const MotivoPediuParaParar = "pediu_para_parar"

// Detectar classifica o texto de uma mensagem recebida.
func Detectar(texto string) Nivel {
	t := normalizar(strings.TrimSpace(texto))
	if t == "" {
		return NaoPede
	}
	if palavrasDeSaida[soLetras(t)] || pedeNaoMeMais(t) {
		return Inequivoco
	}
	for _, r := range regras {
		if r.pede(t) {
			return Inequivoco
		}
	}
	for _, a := range ambiguas {
		if a.MatchString(t) {
			return Provavel
		}
	}
	return NaoPede
}

type regra struct {
	re    *regexp.Regexp
	barra func(resto string) bool // nil: sem freio
}

// pede é verdadeiro se algum trecho casa e o que vem depois dele não o desfaz.
func (r regra) pede(t string) bool {
	for _, loc := range r.re.FindAllStringIndex(t, -1) {
		if r.barra == nil || !r.barra(t[loc[1]:]) {
			return true
		}
	}
	return false
}

var tiraAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n",
)

func normalizar(t string) string { return tiraAcento.Replace(strings.ToLower(t)) }

func soLetras(t string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r
		}
		return -1
	}, t)
}

var (
	naoMeMais          = re(`\bnao\s+me\s+(` + verbosDeComunicacao + `)\s+mais\b`)
	formasDescritivas  = map[string]bool{"recebe": true, "escreve": true, "perturba": true, "enche": true, "insiste": true, "contacta": true}
	formasAmbiguas     = map[string]bool{"manda": true, "chama": true, "liga": true, "envia": true}
	pronomesDeSujeito  = setDe("ele ela eles elas aquele aquela aqueles aquelas")
	determinantesSuj   = setDe("o a os as meu minha meus minhas seu sua seus suas esse essa esses essas nesse nessa do da dos das nosso nossa nossos nossas dele dela deles delas")
	naoAbremSujeito    = setDe("de da do das dos em no na nos nas que para pra pro ate desde partir apartir partindo com por pelo pela ao aos e mas ja quando como se sem entao apos logo porque senhor senhora sr sra deus amor querido querida moco moca")
	fimDeFrase         = regexp.MustCompile(`[.!?,;:]`)
	soLetrasMinusculas = regexp.MustCompile(`^[a-z]+$`)
)

func setDe(palavras string) map[string]bool {
	m := map[string]bool{}
	for _, p := range strings.Fields(palavras) {
		m[p] = true
	}
	return m
}

// pedeNaoMeMais cobre "não me mande mais X", sem pegar relato de terceiro ("meu filho não me liga mais").
func pedeNaoMeMais(t string) bool {
	for _, m := range naoMeMais.FindAllStringSubmatchIndex(t, -1) {
		verbo := t[m[2]:m[3]]
		if formasDescritivas[verbo] {
			continue
		}
		if formasAmbiguas[verbo] && temSujeitoDeTerceira(t[:m[0]]) {
			continue
		}
		if objetoNaoComunicativo.MatchString(t[m[1]:]) {
			continue
		}
		return true
	}
	return false
}

// temSujeitoDeTerceira lê a frase antes do "não me": pronome (+0 a 2 palavras) ou determinante (+1 a 2 palavras).
func temSujeitoDeTerceira(antes string) bool {
	if locs := fimDeFrase.FindAllStringIndex(antes, -1); len(locs) > 0 {
		antes = antes[locs[len(locs)-1][1]:]
	}
	palavras := strings.Fields(antes)
	if len(palavras) == 0 {
		return false
	}
	resto, minimo := palavras[1:], 0
	switch {
	case pronomesDeSujeito[palavras[0]]:
	case determinantesSuj[palavras[0]]:
		minimo = 1
	default:
		return false
	}
	if len(resto) < minimo || len(resto) > 2 {
		return false
	}
	for _, p := range resto {
		if !soLetrasMinusculas.MatchString(p) || naoAbremSujeito[p] {
			return false
		}
	}
	return true
}
