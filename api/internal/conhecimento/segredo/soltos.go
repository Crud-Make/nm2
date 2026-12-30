package segredo

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	alcance    = 8               // palavras depois do rótulo em que o valor ainda é dele
	depoisDela = 3               // palavras depois de uma senha em que pode vir a segunda ("X ou Y")
	pontas     = "*_~:=.!?…-–—/" // pontuação e negrito que encostam na palavra
	simbolos   = "@#$!%&*_"
	digitos    = "0123456789"
)

var (
	// separador fica entre duas palavras; o "\n" e a aspa escapados dentro do JSON também separam.
	separador = regexp.MustCompile("(?:\\\\[nrt\"]|[\\s\"“”'‘’,;|<>{}()\\[\\]`])+")
	// rotulo tem no grupo 1 os nomes de senha, que alcançam o valor com palavras no meio; os outros só o valor ao lado.
	rotulo = regexp.MustCompile(`(?i)^(?:\S*/)?(?:(senhas?|password|passwd|pwd)|pass(?:code|key|phrase)?|pin|token|chave|2fa|otp)$`)
	// ligacao é a palavra, ou a pontuação no fim dela, que põe o valor logo depois.
	ligacao = regexp.MustCompile(`(?i)^(?:é|eh|e|era|foi|ser[áa]|fica|ficou|is|para|pra)$|[:=/→]$`)
	// endereco é link, e-mail ou arquivo: nunca é rótulo nem senha.
	endereco = regexp.MustCompile(`(?i)://|^www\.|@[\w-]+\.\w|\.(?:com|gov|jus|org|net|br|pdf|docx?|xlsx?|md|jsonl?|png|jpe?g)$`)
	// comum mistura número com letra ou símbolo e não é senha: hora, dinheiro, ordinal, ID do ClickUp, nome de sistema.
	comum = regexp.MustCompile(`(?i)^(?:\d{1,2}h\d{0,2}(?:min)?|(?:r|us)\$.*|\d+[ªº°].*|86[0-9a-z]{7}|17[a-z]{4}[0-9a-z]{5}|` +
		`(?:office|windows|microsoft|trt|trf|tj[a-z]{2}|pje|covid|cid|nr|lc|ec)-?\d+\w?)$`)
	// numerado é a palavra que diz de que é o número seguinte.
	numerado     = regexp.MustCompile(`(?i)^(?:processo|protocolo|requerimento|benef[íi]cio|nb|cpf|cnpj|rg|oab|pis|nit|ctps|cep|matr[íi]cula|inscri[çc][ãa]o|n[ºo°])$`)
	soNumeros    = regexp.MustCompile(`^\d+$`)
	letraENumero = regexp.MustCompile(`^[\pL\d.]+$`)
	// palavraDeSenha só tem o que cabe numa senha: "Rg:00.000" e "[link](x)" não têm.
	palavraDeSenha = regexp.MustCompile(`^[\pL\d.@#$!%&*_]+$`)
)

// rastro é o que já se leu na frase desde o rótulo.
type rastro struct {
	aberto   bool   // houve rótulo
	senha    bool   // rótulo de senha
	ligado   bool   // o valor pode ser a próxima palavra: rótulo, "é" ou ":" logo antes
	celula   bool   // já passou para a célula ao lado, na tabela
	palavras int    // lidas desde o rótulo
	anterior string // última palavra lida
}

// trocarSoltos troca pela Marca a senha anotada sem ":" ("a senha do INSS é X", "senha; X") e a palavra com cara de senha
// forte sem rótulo ("Abc@123" sozinha num comentário). Senha só de letras e sem ":" não dá para separar da frase.
func trocarSoltos(texto string) string {
	var r rastro
	comentario := false
	linhas := strings.Split(texto, "\n")
	for i, linha := range linhas {
		if strings.HasPrefix(strings.TrimSpace(linha), "```") {
			comentario = blocoDeTexto.MatchString(linha)
		}
		linhas[i] = r.linha(linha)
		if comentario {
			linhas[i] = sozinha.ReplaceAllString(linhas[i], "${1}"+Marca+"${2}")
		}
	}
	return strings.Join(linhas, "\n")
}

// linha lê uma linha; o rótulo que ficou sozinho no fim da de cima só vale para uma palavra também sozinha.
func (r *rastro) linha(linha string) string {
	ps := palavras(linha)
	if len(ps) == 0 {
		return linha
	}
	if len(ps) > 1 || !r.ligado {
		*r = rastro{}
	}
	var b strings.Builder
	copiado := 0
	for i, p := range ps {
		bruta, depois := linha[p[0]:p[1]], ""
		if i+1 < len(ps) {
			depois = linha[p[1]:ps[i+1][0]]
		}
		limpa := strings.Trim(bruta, pontas)
		if r.guarda(limpa) || forte(limpa) {
			de := p[0] + strings.Index(bruta, limpa)
			b.WriteString(linha[copiado:de])
			b.WriteString(Marca)
			copiado, limpa = de+len(limpa), strings.Trim(Marca, "[]")
		}
		r.anda(bruta, limpa, depois)
	}
	return b.String() + linha[copiado:]
}

// palavras devolve o começo e o fim de cada palavra da linha.
func palavras(linha string) [][2]int {
	var ps [][2]int
	ini := 0
	for _, s := range append(separador.FindAllStringIndex(linha, -1), []int{len(linha), len(linha)}) {
		if s[0] > ini {
			ps = append(ps, [2]int{ini, s[0]})
		}
		ini = s[1]
	}
	return ps
}

// anda registra a palavra lida e fecha o rastro quando a frase, a célula ou o alcance do rótulo acaba.
func (r *rastro) anda(bruta, limpa, depois string) {
	m := rotulo.FindStringSubmatch(limpa)
	switch {
	case m != nil && !endereco.MatchString(limpa):
		*r = rastro{aberto: true, ligado: true, senha: m[1] != "", anterior: limpa}
	case !r.aberto:
		return
	case strings.EqualFold(limpa, "pix"): // a chave Pix serve para receber, não é segredo
		*r = rastro{}
		return
	case strings.Contains(Marca, "["+limpa+"]") || limpa == "protegida":
		*r = rastro{aberto: true, ligado: ligacao.MatchString(bruta), senha: true, palavras: alcance - depoisDela}
	default:
		r.ligado = ligacao.MatchString(bruta) && !endereco.MatchString(limpa)
		if limpa != "" {
			r.palavras++
			r.anterior = limpa
		}
	}
	if r.acaba(bruta, limpa, depois) {
		*r = rastro{}
	}
	r.celula = r.celula || strings.Contains(depois, "|")
}

// acaba diz se o que o rótulo alcança termina nesta palavra.
func (r *rastro) acaba(bruta, limpa, depois string) bool {
	return r.palavras > alcance || fimDeFrase(bruta, limpa) || r.celula && strings.Contains(depois, "|") ||
		!r.ligado && strings.ContainsAny(depois, ",;")
}

// fimDeFrase não se engana com a abreviação ("Dra.", "art.").
func fimDeFrase(bruta, limpa string) bool {
	return strings.ContainsAny(bruta[len(bruta)-1:], ".!?") && (limpa == "" || utf8.RuneCountInString(limpa) > 3)
}

// guarda diz se a palavra, lida neste ponto da frase, é o valor do rótulo.
func (r *rastro) guarda(p string) bool {
	if !r.aberto || !r.senha && !r.ligado || conhecida(p) {
		return false
	}
	if strings.ContainsAny(p, digitos) {
		return r.guardaComNumero(p)
	}
	return r.ligado && utf8.RuneCountInString(p) >= 6 && comSimbolo.MatchString(p)
}

func (r *rastro) guardaComNumero(p string) bool {
	n, letra := utf8.RuneCountInString(p), strings.ContainsFunc(p, unicode.IsLetter)
	switch {
	case strings.ContainsAny(p, simbolos):
		return n >= 5 && (letra || r.ligado)
	case numerado.MatchString(r.anterior):
		return false
	case soNumeros.MatchString(p):
		return n >= 6 && n <= 8 || r.ligado && n >= 4 && (n <= 8 || !r.senha)
	}
	return letra && n >= 6 && (r.ligado || letraENumero.MatchString(p))
}

// conhecida é a palavra que mistura letra, número e símbolo e que se sabe não ser senha.
func conhecida(p string) bool { return comum.MatchString(p) || endereco.MatchString(p) }
