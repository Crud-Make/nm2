package segredo

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	alcance      = 8  // palavras depois do rótulo em que um número ainda é a senha dele
	alcanceLongo = 20 // o mesmo para a palavra que tem cara de senha
	pertoDele    = 3  // palavras depois do rótulo em que o número curto é a senha ("senha do alarme 1234")
	depoisDela   = 3  // palavras depois de uma senha em que pode vir a segunda ("X ou Y")
	cadeado      = "🔐🔑🗝"
)

// classe é o que abriu o rastro.
type classe int

const (
	nenhuma   classe = iota
	daSenha          // "senha", ou o cadeado no lugar da palavra
	doToken          // token, PIN e chave: só a palavra ao lado
	daEntrada        // "entra no portal com X"
	doSistema        // "o gov dele é X"
)

var (
	// rotulo tem no grupo 1 os nomes de senha, que alcançam o valor com palavras no meio; os outros só o valor ao lado.
	rotulo = regexp.MustCompile(`(?i)^(?:\S*/)?(?:(` + nomeDeSenha + `|passcode)|pass(?:key|phrase)?|pin|puk|token|chave|2fa|otp|desbloqueio)$`)
	sigla  = regexp.MustCompile(`(?i)^s[hn]?[:=]$`) // "s: X"
	// siglaSolta, sem o ":", só vale em quem está entrando ("acesso gov sn X"); fora dali é "sem número".
	siglaSolta = regexp.MustCompile(`(?i)^s[hn]$`)
	// retomada é a senha de que já se falou: "a certa é X", "a nova é X".
	retomada = regexp.MustCompile(`(?i)^(?:cert|corret|nov|atual|antig|verdadeir)a?$`)
	artigo   = regexp.MustCompile(`(?i)^[ao]s?$`)
	// codigo só é rótulo em quem está entrando: "acesse o painel com o código X".
	codigo = regexp.MustCompile(`(?i)^c[óo]d(?:igo)?$`)
	// entrada é quem abre o sistema; comQue põe a senha logo depois.
	entrada = regexp.MustCompile(`(?i)^(?:(?:entr|acess|log|conect|digit|desbloque|destrav)(?:[aeo]|ar|ei|ou|ia|ando)|abr(?:e|ir|iu)|logue)$`)
	comQue  = regexp.MustCompile(`(?i)^(?:com|c/|(?:us|coloc|bot|digit)(?:a|ar|e|ei|ou|ando)|coloque|p[õo]e|e)$`)
	sistema = regexp.MustCompile(`(?i)^(?:gov(?:\.br)?|inss|pje|projudi|e-?saj|e-?proc|fgts|ctps|wi-?fi|e-?cac|e-?social|anydesk|teamviewer)$`)
	// ligacao é a palavra, ou a pontuação no fim dela, que põe o valor logo depois.
	ligacao = regexp.MustCompile(`(?i)^(?:` + verbo + `|e|is|para|pra)$|[:=/→]$`)
	eVerbo  = regexp.MustCompile(`(?i)^(?:` + verbo + `)$`)
	ehIsso  = regexp.MustCompile(`(?i)^(?:é|eh|era)$`)
	deQuem  = regexp.MustCompile(`(?i)^d[aeo]s?$`)
)

const verbo = `é|eh|era|foi|ser[áa]|fica|ficou`

// rastro é o que já se leu na frase desde o rótulo.
type rastro struct {
	classe   classe
	ligado   bool   // o valor pode ser a próxima palavra: rótulo, "é" ou ":" logo antes
	longe    bool   // já passou uma vírgula ou o alcance do número
	outra    bool   // depois de uma senha: "e a da impressora X" fala de outra
	celula   bool   // já passou para a célula ao lado, na tabela
	descrita bool   // "a senha é a placa do carro dele, X": o valor vem depois da descrição
	noFim    bool   // a palavra lida agora fecha a frase ou a oração
	retoma   bool   // aberto por "a certa": só continua se vier "é"
	palavras int    // lidas desde o rótulo
	anterior string // última palavra lida
	falada   int    // linhas em que ainda se está falando de senha
}

// recomeca abre outro rastro no lugar deste, sem esquecer que se falou de senha.
func (r *rastro) recomeca(novo rastro) {
	novo.falada = r.falada
	if novo.classe == daSenha {
		novo.falada = respostas
	}
	*r = novo
}

// linha lê uma linha; o rótulo que ficou sozinho no fim da de cima só vale para uma palavra também sozinha.
func (r *rastro) linha(linha string) string {
	if !r.ligado && r.falada == 0 && !strings.ContainsAny(linha, "@#$!*"+cadeado) && !temRotulo(strings.ToLower(linha)) {
		*r = rastro{}
		return linha
	}
	ps := palavras(linha)
	if len(ps) == 0 {
		return linha
	}
	if len(ps) > 1 || !r.ligado {
		r.recomeca(rastro{})
	}
	r.falada = max(r.falada-1, 0)
	r.desenho(linha[:ps[0][0]])
	var b strings.Builder
	copiado := 0
	for i, p := range ps {
		bruta, depois := linha[p[0]:p[1]], ""
		if i+1 < len(ps) {
			depois = linha[p[1]:ps[i+1][0]]
		}
		limpa := strings.Trim(bruta, pontas)
		r.noFim = i+1 == len(ps) || strings.ContainsAny(depois, ",;)") || strings.ContainsAny(bruta[len(bruta)-1:], ".!?")
		if r.guarda(limpa) || forte(limpa) {
			de := p[0] + strings.Index(bruta, limpa)
			b.WriteString(linha[copiado:de])
			b.WriteString(Marca)
			copiado, limpa = de+len(limpa), strings.Trim(Marca, "[]")
		}
		r.anda(bruta, limpa, depois)
		r.desenho(depois)
	}
	return b.String() + linha[copiado:]
}

func temRotulo(minusculas string) bool {
	return tem(minusculas, falaDeSenha) || tem(minusculas, falaDeChave) || tem(minusculas, falaDeAcesso) || strings.HasPrefix(minusculas, "s")
}

// desenho abre o rastro de quem põe o cadeado no lugar da palavra "senha".
func (r *rastro) desenho(entre string) {
	if strings.ContainsAny(entre, cadeado) {
		r.recomeca(rastro{classe: daSenha, ligado: true})
	}
}

// anda registra a palavra lida e fecha o rastro quando a frase, a célula ou o alcance do rótulo acaba.
func (r *rastro) anda(bruta, limpa, depois string) {
	if nova := r.abre(bruta, limpa); nova != nenhuma || r.classe == nenhuma {
		retoma := nova == daSenha && retomada.MatchString(limpa)
		r.recomeca(rastro{classe: nova, ligado: nova == daSenha || nova == doToken || ligacao.MatchString(bruta), retoma: retoma, anterior: limpa})
	} else {
		r.segue(bruta, limpa)
	}
	r.fecha(fimDeFrase(bruta, limpa), strings.HasSuffix(bruta, "?"), depois)
}

// fecha encerra o rastro no fim da frase, na segunda célula ou quando o rótulo já ficou longe demais.
func (r *rastro) fecha(fim, pergunta bool, depois string) {
	virgula := !r.ligado && strings.ContainsAny(depois, ",;")
	r.longe = r.longe || virgula || r.palavras > alcance
	switch {
	case fim && pergunta && r.classe == daSenha: // a resposta vem na mesma linha: "a senha? é X"
		r.recomeca(rastro{classe: daSenha, palavras: alcance - depoisDela})
	case fim || r.palavras > alcanceLongo || r.celula && strings.Contains(depois, "|") || virgula && r.classe == doToken:
		r.recomeca(rastro{anterior: r.anterior})
	}
	r.celula = r.celula || strings.Contains(depois, "|")
}

// segue anda uma palavra dentro do rastro.
func (r *rastro) segue(bruta, limpa string) {
	switch {
	case r.outra && artigo.MatchString(r.anterior) && deQuem.MatchString(limpa):
		r.recomeca(rastro{classe: daSenha, anterior: limpa})
	case strings.EqualFold(limpa, "pix") || r.retoma && r.palavras == 0 && !eVerbo.MatchString(limpa): // a chave Pix serve para receber, não é segredo
		r.recomeca(rastro{anterior: limpa})
	case strings.Contains(Marca, "["+limpa+"]") || limpa == "protegida":
		r.recomeca(rastro{classe: daSenha, outra: true, ligado: ligacao.MatchString(bruta), palavras: alcance - depoisDela})
	default:
		r.ligado = r.liga(bruta, limpa)
		r.descrita = r.descrita || r.classe == daSenha && eVerbo.MatchString(r.anterior) && artigo.MatchString(limpa)
		if limpa != "" {
			r.palavras++
			r.anterior = limpa
		}
	}
}

// liga diz se a palavra seguinte pode ser o valor; em "token de verificação X", o "de" e o que ele nomeia não separam, nem o
// sistema em "senha do INSS X".
func (r *rastro) liga(bruta, limpa string) bool {
	if (r.classe == daSenha || r.classe == doToken) && sistema.MatchString(limpa) {
		return true
	}
	nomeia := r.classe == doToken && (r.palavras == 0 && deQuem.MatchString(limpa) || r.palavras == 1 && deQuem.MatchString(r.anterior))
	return (nomeia || ligacao.MatchString(bruta) || r.classe == daEntrada && comQue.MatchString(bruta)) && !endereco.MatchString(limpa)
}

// abre diz que rastro a palavra começa: o da senha e o do token valem sempre; os outros, só sem um mais forte aberto.
func (r *rastro) abre(bruta, p string) classe {
	if m := rotulo.FindStringSubmatch(p); m != nil && !endereco.MatchString(p) {
		if m[1] != "" {
			return daSenha
		}
		return doToken
	}
	return r.abreSemNome(bruta, p)
}

// abreSemNome vê o que faz as vezes do rótulo: a abreviação, a retomada, o verbo de entrar e o nome do sistema.
func (r *rastro) abreSemNome(bruta, p string) classe {
	switch {
	case sigla.MatchString(bruta) || r.classe == daEntrada && (codigo.MatchString(p) || siglaSolta.MatchString(p)):
		return doToken
	case r.falada > 0 && r.classe == nenhuma && strings.EqualFold(r.anterior, "a") && retomada.MatchString(p):
		return daSenha
	case entrada.MatchString(p) && (r.classe == nenhuma || r.classe == doSistema):
		return daEntrada
	case sistema.MatchString(p) && r.classe == nenhuma:
		return doSistema
	}
	return nenhuma
}

// fimDeFrase não se engana com a abreviação ("Dra.", "art.").
func fimDeFrase(bruta, limpa string) bool {
	return strings.ContainsAny(bruta[len(bruta)-1:], ".!?") && (limpa == "" || utf8.RuneCountInString(limpa) > 3)
}
