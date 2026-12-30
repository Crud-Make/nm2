package pesquisas

import (
	"regexp"
	"strings"
)

// Partes de PedeInternet. O pedido está no começo de uma frase, com ou sem vocativo e cortesia: no meio dela, "não precisa pesquisar" e
// "a cliente pesquisa" ficam de fora sem lista de negação.
const (
	comecoDoPedido = `(?i)(?:^|[.!?;,]|[ \t](?:e|ou|mas)[ \t])[ \t]*(?:(?:oi|ol[aá]|bom dia|boa tarde|boa noite|caco|por favor|por gentileza|favor|pfv|ent[aã]o|agora|depois|a[ií]|me)[ \t,]+)*` +
		`(?:(?:voc[eê]|vc)[ \t]+)?(?:(?:pode|poderia|podia|consegue|conseguiria|tem como|d[aá] pr?a|d[aá] para|quero|queria|gostaria|preciso|tent[ae])[ \t]+(?:que[ \t]+)?(?:(?:voc[eê]|vc)[ \t]+)?(?:me[ \t]+)?)?`
	mandaBuscar = `(?:pesquis(?:e|a|ar)|procur(?:e|a|ar)|busque|busca|buscar|(?:fa[cç]a|faz|fazer)[ \t]+uma[ \t]+(?:pesquisa|busca))`
	mandaOlhar  = `(?:veja|v[eê]|ver|olh(?:e|a|ar)|consult(?:e|a|ar)|(?:d[eê]|d[aá]|dar)[ \t]+uma[ \t]+(?:olhada|pesquisada|procurada))`
	recheio     = `(?:[ \t]+(?:isso|isto|a[ií]|l[aá]|tamb[eé]m|agora|direto|melhor|mais|de novo|por favor|pfv|pr?a mim|para mim|pr?a gente|sobre (?:isso|isto|ele|ela)|(?:o|a) dele|(?:o|a) dela))*`
	naInternet  = `[ \t]+(?:na[ \t]+(?:internet|web)|no[ \t]+google)\b`
	noSite      = `[ \t]+(?:n[oa]s?[ \t]+sites?|em[ \t]+sites?|on-?line)\b`
)

var (
	pedeInternet = regexp.MustCompile(comecoDoPedido + `(?:` + mandaBuscar + `|` + mandaOlhar + `)` + recheio + `(?:` + naInternet + `|` + noSite + `)`)
	// pedeAlgo é o pedido que diz o que buscar antes do lugar ("procure o telefone do cartório no google").
	pedeAlgo = regexp.MustCompile(comecoDoPedido + mandaBuscar + `((?:[ \t]+[^\s.,;:!?]+){1,10}?)` + naInternet)
	// doEscritorio é o que se busca no NM, onde a internet é o assunto ("busque os processos de golpe na internet"), e a negação que vem
	// antes do lugar ("procure na base e não na internet").
	doEscritorio = regexp.MustCompile(`(?i)^[ \t]*(?:(?:o|a|os|as|um|uma|no|na|nos|nas|todos|todas|meus?|minhas?|nossos?|nossas?)[ \t]+)*(?:process|casos?\b|a[cç](?:[aã]o|[oõ]es)\b|tarefa|conversa|mensage|contrato|documento|arquivo|modelo|pe[cç]as?\b|peti[cç]|julgad|jurisprud|precedente|ac[oó]rd|s[uú]mula)|\b(?:n[aã]o|nem|sem)\b`)
)

// PedeInternet diz se a pessoa pede claramente para pesquisar na internet (spec 116, item 15). Só olha a primeira e a última linha: o que
// vem colado no meio, como um e-mail com "consulte no site", não é pedido dela.
func PedeInternet(fala string) bool {
	linhas := strings.Split(strings.TrimSpace(fala), "\n")
	for _, l := range []string{linhas[0], linhas[len(linhas)-1]} {
		if pedeInternet.MatchString(l) {
			return true
		}
		for _, m := range pedeAlgo.FindAllStringSubmatch(l, -1) {
			if !doEscritorio.MatchString(m[1]) {
				return true
			}
		}
	}
	return false
}
