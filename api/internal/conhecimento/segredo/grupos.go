package segredo

import (
	"regexp"
	"strings"
)

// emGrupos é o segredo escrito em pedaços: "4 8 1 5 1 6", "JBSW Y3DP EHPK 3PXP", a senha de aplicativo do Google.
const emGrupos = `(?:\d[ \t-]){3,11}\d|(?:[a-z\d]{4}[ \t-]){3,7}[a-z\d]{4}|\d{3}[ \t-]\d{3}`

var (
	grupoDepois = regexp.MustCompile(`(?i)((?:\b|_)(?:` + nomeDeSenha + `|pass|pin|token|chave|c[óo]digo|secret)\b[^\n:="]{0,60}(?:\\*"?\s*[:=]|\s(?:é|eh|s[ãa]o|foi)\s)\s*(?:\\*")?)(` + emGrupos + `)(\W[^\n]{0,8}|$)`)
	grupoAntes  = regexp.MustCompile(`(?i)(^|[\s(:])(` + emGrupos + `)([ \t]+(?:(?:é|eh|e|[ao]|sua|minha)[ \t]+){0,3}(?:` + nomeDeSenha + `)\b)`)
	// doCofre é a combinação: "segredo 10-20-30".
	doCofre = regexp.MustCompile(`(?i)(\b(?:combina[çc][ãa]o|segredo|cofre)\b[^\n\d]{0,30})(\d{1,2}(?:[ -]\d{1,2}){2,3})(\D|$)`)
	// maisGrupos são os números de documento em blocos, como a chave de acesso da nota fiscal, que tem 44 dígitos.
	maisGrupos = regexp.MustCompile(`^[ \t-]\w{4}\b`)
	// fraseSecreta é a que tem espaço: "frase de segurança: girassol azul 42".
	fraseSecreta = regexp.MustCompile(`(?i)(\b(?:frase|palavra|resposta)[ \t-](?:de[ \t]+(?:seguran[çc]a|desbloqueio|recupera[çc][ãa]o|acesso)|(?:para|pra)[ \t]+(?:abrir|acessar|entrar|desbloquear|recuperar)|secreta|passe|senha)\b[^\n:="]{0,80}(?:\\*"[ \t]*)?[:=][ \t]*(?:\\*")?)([^\s\[][^\n.;"<]{2,60})`)
	// comprida é a chave de um serviço que não está na lista de formatos, com o rótulo longe: "Chave de API do gateway: x".
	comprida = regexp.MustCompile(`(?i)(\b(?:chave|token|api|secret|key|credencia\w+)\b[^\n"{}|]{0,80}[:=][ \t]*)([a-z\d_-]{20,})`)
	// colada é a mesma, sem ":" no meio: "a api key 9f3a…".
	colada = regexp.MustCompile(`(?i)(\b(?:(?:api|access|secret)[ \t_-]?key|chave|token|secret)\b[^\n"{}|:=]{0,40}[ \t])([a-z\d]{24,})\b`)
	// emBlocos é a chave de recuperação e a de ativação: "ABCD-1234-EFGH-5678".
	emBlocos = regexp.MustCompile(`((?i:\b(?:chave|serial|ativa[çc][ãa]o)\b)[^\n"{}|]{0,60}?)\b([A-Z\d]{4,8}(?:-[A-Z\d]{4,12}){2,})\b`)
	uuid     = regexp.MustCompile(`(?i)^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$`)
)

func trocarGrupos(texto string) string {
	texto = grupoDepois.ReplaceAllStringFunc(texto, func(achado string) string {
		m := grupoDepois.FindStringSubmatch(achado)
		if maisGrupos.MatchString(m[3]) {
			return achado
		}
		return m[1] + Marca + m[3]
	})
	texto = doCofre.ReplaceAllString(texto, "${1}"+Marca+"${3}")
	texto = grupoAntes.ReplaceAllString(texto, "${1}"+Marca+"${3}")
	texto = emBlocos.ReplaceAllStringFunc(texto, func(achado string) string {
		if m := emBlocos.FindStringSubmatch(achado); !uuid.MatchString(m[2]) && !strings.Contains(strings.ToLower(m[1]), "pix") {
			return m[1] + Marca
		}
		return achado
	})
	texto = fraseSecreta.ReplaceAllString(texto, "${1}"+Marca)
	return trocarCompridas(colada, trocarCompridas(comprida, texto))
}

// trocarCompridas troca a palavra longa com letra e número misturados; o identificador comum (UUID) e o número ficam.
func trocarCompridas(re *regexp.Regexp, texto string) string {
	return re.ReplaceAllStringFunc(texto, func(achado string) string {
		m := re.FindStringSubmatch(achado)
		if n := contaDigitos(m[2]); uuid.MatchString(m[2]) || n < 4 || len(m[2])-n < 4 || strings.Contains(strings.ToLower(m[1]), "pix") {
			return achado
		}
		return m[1] + Marca
	})
}

func contaDigitos(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n++
		}
	}
	return n
}
