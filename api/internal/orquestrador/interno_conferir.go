package orquestrador

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/jurisprudencia"
	"github.com/Crud-Make/nm2/api/internal/agente/leis"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Tipos de citação que se conferem (spec 109, item 8).
const (
	citaArtigo   = "artigo"
	citaNorma    = "norma"
	citaSumula   = "sumula"
	citaTema     = "tema"
	citaProcesso = "processo"
)

// citada é uma citação do texto. Contexto é a norma do artigo ou o tribunal da súmula e do tema; vazio, o texto não diz.
type citada struct{ tipo, numero, contexto, texto string }

const (
	numeroCitado = `(?:\d[\d.]*\d|\d)`
	artigoCitado = numeroCitado + `(?:\s?[º°ª]|o\b)?(?:-[A-Za-z]\b)?`
	enesimo      = `(?:n[º°o.]{0,3}\s*)?`
	janelaCitada = 80 // letras depois do artigo em que a norma dele pode aparecer
)

var (
	reArtigoCitado = regexp.MustCompile(`(?i)\b(?:(?:arts\.?|artigos)\s*(` + artigoCitado + `(?:\s*(?:,|e|ou|a|ao)\s*` + artigoCitado + `)*)|art(?:igo|\.)?\s*(` + artigoCitado + `))`)
	reUmArtigo     = regexp.MustCompile(`(` + numeroCitado + `)(?:\s?[º°ª]|o\b)?(-[A-Za-z]\b)?`)
	reNormaCitada  = regexp.MustCompile(`(?i)\b(lei complementar|lei|decreto[- ]lei|decreto|medida provis[óo]ria|emenda constitucional|lc|dl|mp|ec)\s+(?:federal\s+)?` + enesimo + `(` + numeroCitado + `)(?:/\d{2,4}\b)?`)
	reURN          = regexp.MustCompile(`(?i)\b(lei\.complementar|lei|decreto\.lei|decreto|medida\.provisoria|emenda\.constitucional):\d{4}(?:-\d\d-\d\d)?;(\d+)`)
	reSumulaCitada = regexp.MustCompile(`(?i)\bs[úu]mulas?(?:\s+vinculantes?)?\s*` + enesimo + `(\d{1,4}(?:(?:\s*,\s*|\s+e\s+)\d{1,4})*)\b`)
	reTemaCitado   = regexp.MustCompile(`(?i)\btemas?\s*` + enesimo + `(\d\.\d{3}|\d{1,4})\b`)
	reDeTribunal   = regexp.MustCompile(`(?i)\b(stf|stj|tst|tnu)\b`)
	reTemaJuridico = regexp.MustCompile(`(?i)\b(stf|stj|tst|tnu)\b|repercuss|repetitiv`)
	reCNJ          = regexp.MustCompile(`\b\d{7}-?\d{2}\.?\d{4}\.?\d\.?\d{2}\.?\d{4}\b`)
	reRecurso      = regexp.MustCompile(`\b(?:REsp|AREsp|EREsp|EAREsp|RE|ARE|HC|RHC|ADI|ADPF|ADC|ADO|RR|AIRR|RMS|Rcl|PUIL)\s*` + enesimo + `(\d[\d.]+\d)`)
	reNumeroLido   = regexp.MustCompile(`\d[\d.\-]*\d|\d`)
	soDigitos      = regexp.MustCompile(`\D`)
)

// normasPeloNome leva o nome ou a sigla da norma ao número dela: a fonte oficial traz um, e a resposta costuma trazer o outro.
var normasPeloNome = []struct {
	re    *regexp.Regexp
	chave string
}{
	{regexp.MustCompile(`(?i)c[óo]digo de processo civil|\bcpc\b`), "lei 13105"},
	{regexp.MustCompile(`(?i)c[óo]digo de processo penal|\bcpp\b`), "decreto-lei 3689"},
	{regexp.MustCompile(`(?i)c[óo]digo de defesa do consumidor|\bcdc\b`), "lei 8078"},
	{regexp.MustCompile(`(?i:c[óo]digo civil)|\bCC\b`), "lei 10406"},
	{regexp.MustCompile(`(?i:c[óo]digo penal)|\bCP\b`), "decreto-lei 2848"},
	{regexp.MustCompile(`(?i)consolida[çc][ãa]o das leis do trabalho|\bclt\b`), "decreto-lei 5452"},
	{regexp.MustCompile(`(?i:constitui[çc][ãa]o)|\bCF\b|\bCRFB\b`), "constituicao"},
	{regexp.MustCompile(`(?i)estatuto da crian[çc]a|\bECA\b`), "lei 8069"},
	{regexp.MustCompile(`(?i)c[óo]digo tribut[áa]rio nacional|\bCTN\b`), "lei 5172"},
	{regexp.MustCompile(`(?i)lei de execu[çc][ãa]o penal|\bLEP\b`), "lei 7210"},
	{regexp.MustCompile(`(?i)lei do inquilinato`), "lei 8245"},
	{regexp.MustCompile(`(?i)lei dos juizados especiais`), "lei 9099"},
}

var tiposDeNorma = map[string]string{"lc": "lei complementar", "dl": "decreto-lei", "mp": "medida provisoria", "ec": "emenda constitucional"}

func chaveDaNorma(tipo, numero string) string {
	tipo = semAcento.Replace(strings.ToLower(strings.ReplaceAll(tipo, ".", " ")))
	if inteiro, sigla := tiposDeNorma[tipo]; sigla {
		tipo = inteiro
	}
	if tipo == "decreto lei" {
		tipo = "decreto-lei"
	}
	return tipo + " " + soDigitos.ReplaceAllString(numero, "")
}

// normaEm acha a primeira norma do trecho (ou a última) e onde ela termina.
func normaEm(trecho string, ultima bool) (chave string, fim int) {
	inicio := -1
	ver := func(l []int, c string) {
		if l != nil && (inicio < 0 || !ultima && l[0] < inicio || ultima && l[0] > inicio) {
			inicio, fim, chave = l[0], l[1], c
		}
	}
	for _, n := range normasPeloNome {
		ls := n.re.FindAllStringIndex(trecho, -1)
		for _, l := range ls {
			ver(l, n.chave)
		}
	}
	for _, l := range reNormaCitada.FindAllStringSubmatchIndex(trecho, -1) {
		ver(l, chaveDaNorma(trecho[l[2]:l[3]], trecho[l[4]:l[5]]))
	}
	return chave, fim
}

// citacoesDe acha as citações do texto, na ordem de tipo; a mesma citação aparece uma vez.
func citacoesDe(texto string) []citada {
	var cs []citada
	por := func(c citada) {
		c.texto = strings.Join(strings.Fields(strings.NewReplacer("*", "", "_", "", "`", "").Replace(c.texto)), " ")
		if !slices.ContainsFunc(cs, func(o citada) bool { return o.tipo == c.tipo && o.numero == c.numero && o.contexto == c.contexto }) {
			cs = append(cs, c)
		}
	}
	artigosDe(texto, por)
	for _, l := range reNormaCitada.FindAllStringSubmatchIndex(texto, -1) {
		if chave := chaveDaNorma(texto[l[2]:l[3]], texto[l[4]:l[5]]); len(soDigitos.ReplaceAllString(chave, "")) > 1 {
			por(citada{citaNorma, chave, "", texto[l[0]:l[1]]})
		}
	}
	for _, l := range reSumulaCitada.FindAllStringSubmatchIndex(texto, -1) {
		tribunal := strings.ToLower(reDeTribunal.FindString(linha(texto[l[1]:min(len(texto), l[1]+25)])))
		for _, num := range reNumeroLido.FindAllString(texto[l[2]:l[3]], -1) {
			por(citada{citaSumula, num, tribunal, "Súmula " + num + comTribunal(tribunal)})
		}
	}
	for _, l := range reTemaCitado.FindAllStringSubmatchIndex(texto, -1) {
		perto := texto[max(0, l[0]-60):min(len(texto), l[1]+60)]
		if num := soDigitos.ReplaceAllString(texto[l[2]:l[3]], ""); reTemaJuridico.MatchString(perto) { // "Tema 1" de uma lista não é tese
			tribunal := strings.ToLower(reDeTribunal.FindString(linha(texto[l[1]:min(len(texto), l[1]+60)])))
			por(citada{citaTema, num, tribunal, "Tema " + num + comTribunal(tribunal)})
		}
	}
	for _, s := range reCNJ.FindAllString(texto, -1) {
		por(citada{citaProcesso, soDigitos.ReplaceAllString(s, ""), "", "processo " + s})
	}
	for _, l := range reRecurso.FindAllStringSubmatchIndex(texto, -1) {
		if num := soDigitos.ReplaceAllString(texto[l[2]:l[3]], ""); len(num) > 2 {
			por(citada{citaProcesso, num, "", texto[l[0]:l[1]]})
		}
	}
	return cs
}

// artigosDe acha cada artigo com a norma dele: a que vem logo depois ("art. 335 do CPC") ou logo antes ("CPC, art. 335").
func artigosDe(texto string, por func(citada)) {
	ls := reArtigoCitado.FindAllStringSubmatchIndex(texto, -1)
	for i, l := range ls {
		fim := min(len(texto), l[1]+janelaCitada)
		if i+1 < len(ls) {
			fim = min(fim, ls[i+1][0])
		}
		depois := linha(texto[l[1]:fim])
		norma, ate := normaEm(depois, false)
		cauda := depois[:ate]
		if norma == "" {
			antes := texto[max(0, l[0]-40):l[0]]
			norma, _ = normaEm(antes[strings.LastIndexAny(antes, "\n;")+1:], true)
			cauda = ""
		}
		lista := texto[max(l[2], l[4]):max(l[3], l[5])]
		for _, a := range reUmArtigo.FindAllStringSubmatch(lista, -1) {
			num := soDigitos.ReplaceAllString(a[1], "") + strings.ToUpper(a[2])
			por(citada{citaArtigo, num, norma, "art. " + strings.TrimSpace(a[0]) + cauda})
		}
	}
}

// linha é o trecho até a quebra ou o ponto e vírgula, sem letra cortada no meio.
func linha(s string) string {
	if i := strings.IndexAny(s, "\n;"); i >= 0 {
		s = s[:i]
	}
	return strings.ToValidUTF8(s, "")
}

func comTribunal(t string) string {
	if t == "" {
		return ""
	}
	return " do " + strings.ToUpper(t)
}

var (
	reEscapeUnicode = regexp.MustCompile(`\\+u([0-9a-fA-F]{4})`)
	reEscapeJSON    = regexp.MustCompile(`\\+[nrt]`)
	reNaoAchou      = regexp.MustCompile(`(?i)n[ãa]o (?:foi |foram )?(?:encontrad|localizad|ach)|nenhum(?:a)? (?:resultado|norma|artigo|s[úu]mula|tema)|not found`)
)

// lido é uma leitura pronta para comparar.
type lido struct {
	citadas  []citada
	normas   map[string]bool // todas as que o texto ou o pedido citam: a página do artigo traz a norma no título
	numeros  map[string]bool
	contexto string
	origem   string
	dias     map[int]bool
}

// lerLido desfaz o escape do JSON das ferramentas. O pedido do modelo só diz de que norma ou tribunal é o resultado: número
// que está nele e não no resultado não foi lido, e resposta curta de "não encontrado" não prova nada.
func lerLido(l equipe.Lido) (lido, bool) {
	texto := reEscapeUnicode.ReplaceAllStringFunc(l.Texto, func(s string) string {
		n, _ := strconv.ParseUint(s[len(s)-4:], 16, 32) // a expressão só casa hexadecimal
		return string(rune(n))
	})
	texto = strings.ReplaceAll(reEscapeJSON.ReplaceAllString(texto, "\n"), `\`, "")
	if len(texto) < 400 && reNaoAchou.MatchString(texto) {
		return lido{}, false
	}
	out := lido{citadas: citacoesDe(texto), normas: map[string]bool{}, numeros: map[string]bool{}, origem: l.Ferramenta,
		contexto: strings.ToLower(texto + " " + l.Entrada), dias: map[int]bool{}}
	for _, n := range normasPeloNome {
		if n.re.MatchString(texto) || n.re.MatchString(l.Entrada) {
			out.normas[n.chave] = true
		}
	}
	for _, m := range slices.Concat(reNormaCitada.FindAllStringSubmatch(texto+"\n"+l.Entrada, -1), reURN.FindAllStringSubmatch(texto, -1)) {
		out.normas[chaveDaNorma(m[1], m[2])] = true
	}
	for _, m := range reURN.FindAllStringSubmatch(texto, -1) {
		out.citadas = append(out.citadas, citada{tipo: citaNorma, numero: chaveDaNorma(m[1], m[2])})
	}
	for _, s := range reNumeroLido.FindAllString(texto, -1) {
		out.numeros[soDigitos.ReplaceAllString(s, "")] = true
	}
	for _, d := range diasDe(texto) {
		out.dias[d.n] = true
	}
	return out, true
}

// tem diz se a citação está no que foi lido.
func (l lido) tem(c citada) bool {
	switch c.tipo {
	case citaProcesso:
		return l.numeros[c.numero]
	case citaNorma:
		return slices.ContainsFunc(l.citadas, func(o citada) bool { return o.tipo == citaNorma && o.numero == c.numero }) ||
			slices.ContainsFunc(normasPeloNome, func(n struct {
				re    *regexp.Regexp
				chave string
			}) bool {
				return n.chave == c.numero && n.re.MatchString(l.contexto)
			})
	case citaArtigo:
		return slices.ContainsFunc(l.citadas, func(o citada) bool {
			return o.tipo == citaArtigo && o.numero == c.numero &&
				(c.contexto == "" || o.contexto == c.contexto || o.contexto == "" && l.normas[c.contexto])
		})
	}
	// a tabela de súmulas e temas do servidor traz o número solto
	solta := (l.origem == nomeBuscarSumulas && c.tipo == citaSumula || l.origem == nomeBuscarTemas && c.tipo == citaTema) &&
		l.numeros[c.numero] && (c.contexto == "" || c.contexto == "stf")
	return solta || slices.ContainsFunc(l.citadas, func(o citada) bool {
		return o.tipo == c.tipo && o.numero == c.numero &&
			(c.contexto == "" || o.contexto == c.contexto || o.contexto == "" && strings.Contains(l.contexto, c.contexto))
	})
}

const (
	nomeBuscarSumulas = "buscar_sumulas"
	nomeBuscarTemas   = "buscar_repercussao_geral"
)

// fonteJuridica diz se a leitura é de lei, de julgado, da internet ou de material que cita norma ou julgado.
func (l lido) fonteJuridica() bool {
	daArea := func(f ia.Ferramenta) bool { return f.Nome == l.origem }
	return slices.ContainsFunc(leis.Ferramentas, daArea) || slices.ContainsFunc(jurisprudencia.Ferramentas, daArea) ||
		l.origem == ferramentaDaInternet || l.origem == acervo.ConsultarAcervo.Nome && len(l.citadas) > 0
}

var (
	reDias = regexp.MustCompile(`(?i)\b(\d{1,3}|cinco|oito|dez|quinze|vinte|trinta|sessenta|noventa|quarenta e cinco|cento e vinte|cento e oitenta)\s*(?:\([^)\n]{1,30}\)\s*)?dias?\b(?:\s+(?:[úu]teis|corridos))?`)
	// diasPorExtenso são os prazos que a lei costuma escrever.
	diasPorExtenso = map[string]int{"cinco": 5, "oito": 8, "dez": 10, "quinze": 15, "vinte": 20, "trinta": 30, "quarenta e cinco": 45,
		"sessenta": 60, "noventa": 90, "cento e vinte": 120, "cento e oitenta": 180}
	reFalaDePrazo = regexp.MustCompile(`(?i)\bprazos?\b|recorr|recurso|contest|embarg|agrav|apela|impugna|manifesta|intima|[úu]teis|corridos`)
	reJaCorreu    = regexp.MustCompile(`(?i)\bfaltam?\b|\bh[áa]\s+\S+\s+dias|atras`) // conta de data, não regra
	reFimDaFrase  = regexp.MustCompile(`[.!?;]\s|\n`)
)

type diasCitados struct {
	n     int
	texto string
}

func diasDe(texto string) []diasCitados {
	var ds []diasCitados
	for _, m := range reDias.FindAllStringSubmatch(texto, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			n = diasPorExtenso[strings.ToLower(m[1])]
		}
		ds = append(ds, diasCitados{n, m[0]})
	}
	return ds
}

// prazosSemFonte são os prazos em dias que a resposta afirma sem que a pergunta tenha lido fonte jurídica alguma, nem o
// número esteja no que se leu ou no que a pessoa escreveu.
func prazosSemFonte(resposta string, ls []lido) []string {
	if slices.ContainsFunc(ls, lido.fonteJuridica) {
		return nil
	}
	var out []string
	for _, frase := range reFimDaFrase.Split(resposta, -1) {
		if !reFalaDePrazo.MatchString(frase) || reJaCorreu.MatchString(frase) {
			continue
		}
		for _, d := range diasDe(frase) {
			// o cálculo de prazo repete os dias que o modelo mandou: não os confirma
			if texto := "prazo de " + strings.ToLower(d.texto); !slices.Contains(out, texto) &&
				!slices.ContainsFunc(ls, func(l lido) bool { return l.dias[d.n] && l.origem != processos.CalcularPrazo.Nome }) {
				out = append(out, texto)
			}
		}
	}
	return out
}

// semFonteLida devolve as citações da resposta que não estão no que as ferramentas trouxeram nem no que a pessoa escreveu.
// shortcut: não confere parágrafo, inciso nem o que a norma diz; se a troca de inciso aparecer, comparar o dispositivo inteiro.
func semFonteLida(resposta, dito string, lidos []equipe.Lido) []string {
	ls := make([]lido, 0, len(lidos)+1)
	for _, l := range append(slices.Clone(lidos), equipe.Lido{Texto: dito}) {
		if pronto, ok := lerLido(l); ok {
			ls = append(ls, pronto)
		}
	}
	var out []string
	for _, c := range citacoesDe(resposta) {
		if !slices.ContainsFunc(ls, func(l lido) bool { return l.tem(c) }) && !slices.Contains(out, c.texto) {
			out = append(out, c.texto)
		}
	}
	return append(out, prazosSemFonte(resposta, ls)...)
}

const avisoNaoConfirmado = "**Não confirmado na fonte oficial:** "

// conferir põe no fim da resposta, antes do rodapé das fontes, o que ela cita sem ter sido lido nesta pergunta.
func conferir(texto string, conversa []ia.Mensagem, lidos []equipe.Lido) string {
	corpo, rodape := texto, ""
	if i := strings.LastIndex(texto, equipe.RodapeFontes); i >= 0 {
		corpo, rodape = strings.TrimSpace(texto[:i]), "\n\n"+texto[i:]
	}
	var dito []string
	for _, m := range conversa {
		if m.Papel == ia.PapelUsuario {
			dito = append(dito, m.Texto)
		}
	}
	faltam := semFonteLida(corpo, strings.Join(dito, "\n"), lidos)
	if len(faltam) == 0 {
		return texto
	}
	return corpo + "\n\n" + avisoNaoConfirmado + strings.Join(faltam, "; ") + ". Confira antes de usar." + rodape
}

// conferida é a saída com as citações conferidas; o texto fixo de falha não cita nada.
func (s saida) conferida(conversa []ia.Mensagem, l *equipe.Leitura) saida {
	s.texto = conferir(s.texto, conversa, l.Lidos())
	return s
}
