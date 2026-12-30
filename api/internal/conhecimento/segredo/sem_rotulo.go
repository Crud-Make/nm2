package segredo

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// sistemas são os lugares em que o escritório entra com senha.
	sistemas = `gov(?:\.?br)?|(?:meu[ \t]+)?inss|pje|projudi|e-?saj|e-?proc|ctps(?:[ \t]+digital)?|wi-?fi|anydesk|teamviewer|e-?cac|e-?social|simples[ \t]+nacional`
	// logins são o CPF, o CNPJ e o e-mail.
	logins = `\b\d{3}\.\d{3}\.\d{3}-\d{2}|\b\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}|[\w.+-]+@[\w-]+(?:\.[\w-]+)+`
)

var (
	// comSimbolo e nomeENumero são a senha reconhecível em qualquer lugar: "Abc#12x", "Abc2030@" e "nome@123".
	comSimbolo  = regexp.MustCompile(`^[\pL\d]+[@#$!*][\pL\d@#$!*&%]*$`)
	nomeENumero = regexp.MustCompile(`^\pL+@\d{3,}$`)
	// aoLadoDoLogin e aoLadoDoSistema acham o que vem logo depois: "000.000.000-00 / abc2030", "Meu INSS: abc2030".
	aoLadoDoLogin   = regexp.MustCompile(`(?i)((?:` + logins + `)[ \t]*(?:[/|–-]|\n(?:>[ \t]*)?|<br[ \t]*/?>)?[ \t]*\(?)([^\s()\[\\"<,;|]+)`)
	aoLadoDoSistema = regexp.MustCompile(`(?i)(\b(?:` + sistemas + `)(?:(?:\\*")?[ \t]*[:=–-][ \t]*(?:\\*")?|[ \t]+))([^\s()\[\\"<,;|]+)`)
	// parDeAcesso acha o segundo de "rede / senha" e "usuário / senha" onde se fala de acesso.
	parDeAcesso = regexp.MustCompile(`(?i)(\b(?:login|acesso|rede|usu[áa]rio|user|` + sistemas + `)\b[^\n/]{0,60}[ \t]/[ \t]+)([^\s()\[\\"<,;|]+)`)
	// linhaDeAcesso é a que diz como se entra, com ou sem a palavra senha: "Acessos: Portal do banco abc2030".
	linhaDeAcesso = regexp.MustCompile(`(?i)\bacessos?[ \t]*:[^\n]*`)
	// sozinha é a linha de um comentário que só tem uma palavra, com letras e três números ou mais ("fulano123").
	sozinha = regexp.MustCompile(`^([ \t>*_-]*)\pL*\p{Ll}\pL*\d{3,}(\.?\s*)$`)
	// blocoDeTexto abre o corpo de cada comentário no export do ClickUp; a cerca sem nome fecha.
	blocoDeTexto = regexp.MustCompile("^\\s*```\\w")
	// idDeDocumento é o do PJe: "id5f3a2b1", "5f3a2b1", "9f8a7b6c".
	idDeDocumento = regexp.MustCompile(`(?i)^(?:id[.:]?)?(?:[0-9a-f]{7}|(?:\d+[a-f]+){3,}\d*)$`)
	seisAOito     = regexp.MustCompile(`^\d{6,8}$`)
	dataColada    = regexp.MustCompile(`^(?:0[1-9]|[12]\d|3[01])(?:0[1-9]|1[0-2])(?:19|20)?\d\d$`)
	teclado       = regexp.MustCompile(`^\d{4,8}#$`) // "8146#", que se digita na porta
	// depoisDoVerbo acha a senha que a conversa retoma sem dizer o nome: "a certa é fulano2020".
	depoisDoVerbo = regexp.MustCompile(`(?i)((?:^|\s)(?:é|eh|era|ficou|foi)[ \t]+)(\pL{4,}\d{2,})`)
	acessoSocial  = regexp.MustCompile(`(?i)(\b(?:meu[ \t]+inss|gov(?:\.?br)?)[ \t]*[:=][ \t]*)(\d{6,8})(\W|$)`)
	quatroAOito   = regexp.MustCompile(`^\d{4,8}$`)
	// ordinal é a palavra comum com o número dela: "anexo1", "recurso2".
	ordinal = regexp.MustCompile(`(?i)^(?:anexos?|recurso|parte|fase|etapa|passo|grau|n[íi]vel|item|grupo|bloco|quadro|tabela|tipo|modelo|vers[ãa]o|v|turma|vara|tema|` +
		`doc|documento|arquivo|foto|imagem|print|v[íi]deo|[áa]udio|p[áa]gina|folha|aba|linha|coluna|cliente|teste|lote|nota|cap[íi]tulo|se[çc][ãa]o|cen[áa]rio|tarefa|semana|m[êe]s|dia|ano|dose|quesito|testemunha)\d$`)
	// fraseComHifen junta palavras: "sol-mar-azul-47", "cafe.com.leite".
	fraseComHifen = regexp.MustCompile(`^\pL+(?:[-.][\pL\d]+){2,}$`)
	// palavraHifenNumero é "abacate-123"; com ano não se separa de "reforma-2019".
	palavraHifenNumero = regexp.MustCompile(`^(\pL{4,})-(\d{3,8})$`)
	// deFrase é o fim das palavras que se dizem de uma senha: "é pessoal", "foi trocada", "é obrigatória", "é importante".
	deFrase = regexp.MustCompile(`(?i)(?:[ai]d[ao]s?|[çs][ãa]o|mente|[áa]ri[ao]|[óo]ri[ao]|[áaií]vel|[ea]nte|al|iv[ao]|ic[ao]|ost[ao]|cula|dade|inh[ao]|eir[ao]|quer|elas?|ples|gredo|forme)$`)
)

// trocarDoAcesso troca a senha escrita sem rótulo ao lado do sistema.
func trocarDoAcesso(texto string) string {
	texto = senhaGov.ReplaceAllStringFunc(texto, trocarDoGov)
	texto = trocarAoLado(aoLadoDoLogin, texto, encostada) // antes do sistema: "INSS: <cpf> <senha>"
	texto = acessoSocial.ReplaceAllString(texto, "${1}"+Marca+"${3}")
	texto = trocarAoLado(parDeAcesso, texto, func(p string) bool { return misturada(p) && !ordinal.MatchString(p) || gerada(p) })
	texto = trocarAoLado(aoLadoDoSistema, texto, func(p string) bool { return encostada(p) && !ordinal.MatchString(p) })
	return linhaDeAcesso.ReplaceAllStringFunc(texto, func(linha string) string {
		limpa := linha
		for _, p := range palavras(linha) {
			if v := strings.Trim(linha[p[0]:p[1]], pontas); deAcesso(v) {
				limpa = strings.Replace(limpa, v, Marca, 1)
			}
		}
		return limpa
	})
}

// trocarDoGov poupa o link ("gov.br: www.gov.br/meuinss"), que tem a mesma barra, e "ligar / confirmar".
func trocarDoGov(achado string) string {
	m := senhaGov.FindStringSubmatch(achado)
	link := strings.HasSuffix(m[2], ":") || !strings.Contains(m[2], "@") && (strings.HasPrefix(strings.ToLower(m[2]), "www.") || endereco.MatchString(m[2]))
	if link || DizQueFalta(m[4]) {
		return achado
	}
	return m[1] + m[2] + m[3] + Marca
}

// trocarDoLogin troca a que vem depois do CPF, do CNPJ ou do e-mail, ou de "é".
func trocarDoLogin(texto string) string {
	if !falaDoLogin.MatchString(texto) {
		return texto
	}
	return trocarAoLado(depoisDoVerbo, trocarAoLado(aoLadoDoLogin, texto, encostada), caraDeSenha)
}

func trocarAoLado(re *regexp.Regexp, texto string, vale func(string) bool) string {
	return re.ReplaceAllStringFunc(texto, func(achado string) string {
		m := re.FindStringSubmatch(achado)
		if p := strings.Trim(m[2], pontas); vale(p) {
			return m[1] + strings.Replace(m[2], p, Marca, 1)
		}
		return achado
	})
}

// encostada é a senha logo depois do sistema ou do login: ali vale também "abacate-123".
func encostada(p string) bool {
	if m := palavraHifenNumero.FindStringSubmatch(p); m != nil {
		return !numerado.MatchString(m[1]) && !ano.MatchString(m[2])
	}
	return caraDeSenha(p)
}

// caraDeSenha é a palavra que, num acesso, só pode ser a senha: a misturada que não é documento ("nb1234567", "sala1234").
func caraDeSenha(p string) bool {
	return misturada(p) && (strings.ContainsAny(strings.Trim(p, "_"), simbolos) || !numerado.MatchString(strings.TrimRight(p, digitos)))
}

// deAcesso é a caraDeSenha onde a frase também pode trazer "anexo1".
func deAcesso(p string) bool { return caraDeSenha(p) && !ordinal.MatchString(p) }

// comSimboloDentro é a senha sem número: "Flor#Azul".
func comSimboloDentro(p string) bool {
	return utf8.RuneCountInString(p) >= 6 && comSimbolo.MatchString(p)
}

// soLetras é a senha que é uma palavra só, dita depois de "é": "a senha é mariaejose".
func soLetras(p string) bool {
	n := utf8.RuneCountInString(p)
	return n >= 7 && n == len(p) && !strings.ContainsFunc(p, func(c rune) bool { return !unicode.IsLetter(c) }) && !deFrase.MatchString(p)
}

// misturada tem letra com número ou com símbolo; sem símbolo, só vale com minúscula.
func misturada(p string) bool {
	if utf8.RuneCountInString(p) < 6 || conhecida(p) || idDeDocumento.MatchString(p) || !palavraDeSenha.MatchString(p) ||
		!strings.ContainsAny(p, digitos) || !strings.ContainsFunc(p, unicode.IsLetter) {
		return false
	}
	if strings.ContainsAny(strings.Trim(p, "_"), simbolos) {
		return true
	}
	return strings.ContainsFunc(p, unicode.IsLower)
}

// gerada é a senha de gerador, em blocos com hífen: "k9Lm-22xQ-7pRt".
func gerada(p string) bool {
	junta := strings.ReplaceAll(p, "-", "")
	return junta != p && caraDeSenha(junta) && strings.ContainsFunc(p, unicode.IsUpper) && len(junta)-len(strings.Trim(junta, digitos)) < 4
}

// forte reconhece a senha sem rótulo: maiúscula, minúscula, número e um símbolo, ou "nome@123".
func forte(p string) bool {
	if !strings.ContainsAny(p, "@#$!*") || conhecida(p) {
		return false
	}
	return nomeENumero.MatchString(p) || teclado.MatchString(p) || utf8.RuneCountInString(p) >= 6 && comSimbolo.MatchString(p) && strings.ContainsAny(p, digitos) &&
		strings.ContainsFunc(p, unicode.IsUpper) && strings.ContainsFunc(p, unicode.IsLower)
}
