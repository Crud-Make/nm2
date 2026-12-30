package segredo

import (
	"regexp"
	"strings"
)

var (
	// valorAntes acha a senha escrita antes do rótulo: "X é a senha do gov", "X (senha do gov)".
	valorAntes = regexp.MustCompile(`(?im)(^|[\s(>:,;"'|])([^\s"'()<>|\[\]]{4,40})([*_"')]*[ \t]*(?:\(|<?[-–—=]+>?|←|[,:])?[ \t]*` +
		`(?:(?:ess[ae]|est[ae]|isso|é|eh|era|foi|[ao]|sua|nova|atual)[ \t]+){0,4})((?:` + nomeDeSenha + `)\b[^\n]{0,80})`)
	// ligaAntes é o que garante que a palavra de antes é a senha, e não o assunto anterior.
	ligaAntes = regexp.MustCompile(`(?i)[(<=←]|(?:^|\s)(?:ess[ae]|est[ae]|isso|é|eh|era|foi)\s`)
	// nomeDeLogin diz que a palavra seguinte é o usuário.
	nomeDeLogin = regexp.MustCompile(`(?i)^(?:login|usu[áa]rio|user|e-?mail|acesso)$`)
	// rotuloDoCodigo é o do número que chega pronto para digitar: código de acesso, do SMS, PIN, assinatura eletrônica do banco.
	rotuloDoCodigo = regexp.MustCompile(`(?i)\bc[óo]d(?:igo|\.)?\b[^\n]{0,40}?\b(?:acesso|recupera[çc][ãa]o|verifica[çc][ãa]o|seguran[çc]a|confirma[çc][ãa]o|autentica[çc][ãa]o|ativa[çc][ãa]o|desbloqueio|libera[çc][ãa]o|entrada|alarme|port[ãa]o|eletr[ôo]nico|sms|celular|whats(?:app)?|zap)\b|` +
		`\b(?:cheg|receb|mand)\w*[^\n]{0,20}\bc[óo]digo\b|\bp[iu][nk]\b|\bassinatura[ \t]+eletr[ôo]nica\b|\btoken\b[^\n]{0,60}\b(?:gerou|mostr\w+|deu)\b`)
	fimDoCodigo = regexp.MustCompile(`[\pL\d)]{4}[.!?;]\s|[\n\[]`) // a frase, a linha ou a Marca; "Dra. " segue
	numeroSolto = regexp.MustCompile(`\d{3}[ -]\d{3}\b|\d\d(?:[ -]\d\d){2}\b|[A-Za-z\d][A-Za-z\d./#-]*`)
	soDoCodigo  = regexp.MustCompile(`^(?:\d{3}[ -]\d{3}|\d\d(?:[ -]\d\d){2}|\d{4}-\d{4}|\d{4,12})$`)
	// codigoComLetra só vale logo depois de "é" ou de ":": "o código de acesso é 4KQ9ZD".
	codigoComLetra   = regexp.MustCompile(`^(?:[A-Za-z\d]+-)*[A-Za-z\d]*(?:[A-Za-z]\d|\d[A-Za-z])[A-Za-z\d]*(?:-[A-Za-z\d]+)*$`)
	ondeOCodigoChega = regexp.MustCompile(`(?i)\b(?:cel|celular|whats(?:app)?|zap|telefone)\b`)
)

// trocarAntes roda depois das outras: se o rótulo já tem a Marca adiante, a palavra de antes é o usuário.
func trocarAntes(texto string) string {
	var b strings.Builder
	for {
		m := valorAntes.FindStringSubmatchIndex(texto)
		if m == nil {
			return b.String() + texto
		}
		bruta := texto[m[4]:m[5]]
		p := strings.Trim(bruta, pontas)
		ate := m[8] // continua no rótulo, que pode ser o "antes" do próximo
		if !strings.Contains(texto[m[8]:m[9]], "["+strings.Trim(Marca, "[]")) && antesVale(p, texto[m[6]:m[7]], palavraAnterior(texto[:m[4]])) {
			b.WriteString(texto[:m[4]])
			b.WriteString(strings.Replace(bruta, p, Marca, 1))
			b.WriteString(texto[m[5]:ate])
		} else {
			b.WriteString(texto[:ate])
		}
		texto = texto[ate:]
	}
}

func antesVale(p, liga, anterior string) bool {
	if numerado.MatchString(anterior) || nomeDeLogin.MatchString(anterior) {
		return false
	}
	if ligaAntes.MatchString(liga) {
		return caraDeSenha(strings.ReplaceAll(p, "-", "")) || quatroAOito.MatchString(p) && !ano.MatchString(p)
	}
	return deAcesso(p) || seisAOito.MatchString(p)
}

func palavraAnterior(antes string) string {
	antes = antes[strings.LastIndex(antes, "\n")+1:]
	ps := palavras(antes)
	if len(ps) == 0 {
		return ""
	}
	return strings.Trim(antes[ps[len(ps)-1][0]:ps[len(ps)-1][1]], pontas)
}

const (
	pertoDoCodigo = 45 // letras do rótulo ao número sem "é" nem ":" no meio
	longeDoCodigo = 120
)

func trocarCodigos(texto string) string {
	var b strings.Builder
	for {
		r := rotuloDoCodigo.FindStringIndex(texto)
		if r == nil {
			return b.String() + texto
		}
		b.WriteString(texto[:r[1]])
		texto = texto[r[1]:]
		linha := texto[:min(len(texto), longeDoCodigo)]
		if f := fimDoCodigo.FindStringIndex(linha); f != nil {
			linha = linha[:f[1]-1]
		}
		for _, n := range numeroSolto.FindAllStringIndex(linha, -1) {
			if numero := strings.TrimRight(linha[n[0]:n[1]], "./-"); doCodigo(numero, linha[:n[0]]) {
				b.WriteString(texto[:n[0]])
				b.WriteString(Marca)
				texto = texto[n[0]+len(numero):]
				break
			}
		}
	}
}

// doCodigo diz se o número é o do código: o que tem outro nome antes ("processo 1234567") não é.
func doCodigo(numero, antes string) bool {
	anterior, telefone := palavraAnterior(antes), ondeOCodigoChega.MatchString(antes)
	ligado := strings.HasSuffix(strings.TrimSpace(antes), ":") || eVerbo.MatchString(anterior)
	if codigoComLetra.MatchString(numero) {
		sorteado := strings.ToLower(numero) != numero && strings.ToUpper(numero) != numero // "Zk48Tm"
		return (ligado || sorteado) && len(numero) >= 5 && !conhecida(numero)
	}
	if !soDoCodigo.MatchString(numero) || ano.MatchString(numero) || telefone && len(numero) > 7 || !telefone && numerado.MatchString(anterior) {
		return false
	}
	return ligado || len(antes) <= pertoDoCodigo
}

// conversa lembra que alguém pediu a senha: a resposta, nas linhas de baixo, costuma trazer só ela.
type conversa struct {
	faltam int  // linhas em que a resposta ainda pode vir
	senha  bool // pediram a senha, e não o código que chegou no celular
}

var (
	pedeSenha = regexp.MustCompile(`(?i)\b(?:qual|mand[ae]r?|envi[ae]r?|pass[ae]r?|inform[ae]r?|dig[ao]|diz|precis(?:o|a|amos)|me d[êea]|lembra|sabe|tent[ae]r?)(?:\s[^\n]{0,50})?\s(?:` +
		nomeDeSenha + `|pin)\b|\b(?:` + nomeDeSenha + `|pin)\b(?:[^\n]{0,60}\?|(?:\s+\S+)?$)|^\W*(?:` + nomeDeSenha + `)\b[^\n\d:;|]{0,60}$`)
	comHora    = regexp.MustCompile(`^\s*(?:>\s*)?(?:\[|\d{1,2}/)`)
	pedeCodigo = regexp.MustCompile(`(?i)\bc[óo]digo\b[^\n]{0,60}\?`)
	// soUmaPalavra é a mensagem com uma palavra só, depois da hora, do nome de quem fala e do "é" ("É X", "agora é X, tudo junto").
	soUmaPalavra = regexp.MustCompile(`^(\s*(?:>\s*)?(\[[^\]\n]{5,40}\]\s*|\d{1,2}/\d{1,2}[^\n-]{0,20}-\s*)?(?:[^:\n]{1,40}:\s+)?` +
		`(?i:(?:agora\s+)?(?:` + verbo + `)\s+)?)([^\s"{}<>()\[\]\\;|,]{4,40})(\)?(?:,[^\n]*)?\s*)$`)
)

// respostas é em quantas linhas, depois do pedido, a senha ainda pode vir.
const respostas = 3

// linha troca a resposta: a palavra sozinha ou a que tem cara de senha. No export do WhatsApp, que tem a hora na frente, a
// mensagem que é só uma palavra assim nem precisa do pedido: quem manda "fulano1980" sozinho está mandando a senha.
func (c *conversa) linha(linha string) string {
	pedida := c.faltam > 0
	c.faltam = max(c.faltam-1, 0)
	if !pedida && !comHora.MatchString(linha) {
		return c.pede(linha)
	}
	if m := soUmaPalavra.FindStringSubmatch(linha); m != nil {
		p := strings.Trim(m[3], pontas)
		if pedida && !numeroComum.MatchString(p) && (&rastro{classe: daSenha, ligado: true}).guarda(p) || m[2] != "" && deAcesso(p) {
			return m[1] + strings.Replace(m[3], p, Marca, 1) + m[4]
		}
	} else if pedida && c.senha {
		for _, p := range palavras(linha) {
			if v := strings.Trim(linha[p[0]:p[1]], pontas); deAcesso(v) {
				linha = strings.Replace(linha, v, Marca, 1)
				break
			}
		}
	}
	return c.pede(linha)
}

func (c *conversa) pede(linha string) string {
	if minusculas := strings.ToLower(linha); tem(minusculas, falaDeSenha) || tem(minusculas, falaDeChave) {
		if senha := pedeSenha.MatchString(linha); senha || pedeCodigo.MatchString(linha) {
			c.faltam, c.senha = respostas, senha
		}
	}
	return linha
}
