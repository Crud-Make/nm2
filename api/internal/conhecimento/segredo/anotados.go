package segredo

import (
	"regexp"
	"strings"
)

// Os padrões abaixo têm os mesmos grupos: antes (o que fica), janela (palavras entre o rótulo e o separador), separador,
// etiqueta (do HTML) e valor. A marca solta no meio ("- x", a cerca do bloco de código) sai junto com ele.
const (
	inicio = `(?i)(?P<antes>(?:^|[^\wÀ-ÿ-])`
	valor  = `(?P<etiqueta>(?:` + etiquetaHTML + `\s*)*)(?:[^\s\wÀ-ú"<]+\s+)*(?:\\*")?(?P<valor>` + ateAspa + `)`
	// prefixo é o da variável e o da chave do JSON: "SMTP_PASS", "banco_pin".
	prefixo = `(?:[a-z\d]{1,20}_){0,3}`
	// ateAspa é a palavra que para na aspa, na etiqueta e no "\n" escapado do JSON: o que vem depois fica.
	ateAspa = `(?:[^\s"\\<{}]|\\[^\snrtu"\\])+`
	// etiquetaHTML inclui a de bloco, que vale como fim de linha.
	etiquetaHTML    = `(?:` + blocoHTML + `|` + etiquetaDeLetra + `)`
	etiquetaDeLetra = `</?(?:[abiu]|em|strong|span|font|code|pre|mark|label|t[dh])\b[^<>\n]*>`
	blocoHTML       = `</?(?:p|div|tr|li|br|h[1-6]|[uo]l|table)\b[^<>\n]{0,120}>`
	// nomeDeSenha traz a abreviação e o erro de digitação que não são outra palavra ("sena" é sobrenome).
	nomeDeSenha = `senhas?|s[en]has?|senh|snh|snehas?|sehna|senah|esnha|semha|sennha|password|passwd|pwd|psw`
	// sinal é o ":" ou "=", ou o hífen com espaço ao lado: "e-mail" e "Wi-Fi" não separam rótulo de valor.
	sinal = `(?P<separador>[ \t]*(?:\\*")?[ \t]*[:=](?:\s|\\[nrt])*|[ \t]+[–-]\s*|[–-]\s+)`
)

// senhaAnotada acha "senha: valor", "Senha do INSS = valor" e "senha do gov - valor". No JSON, também o rótulo num campo
// com o valor no campo ao lado ("campo":"Senha GOV","valor":"x").
var senhaAnotada = regexp.MustCompile(inicio + prefixo + `(?:(?:senha|password)[\wÀ-ú]{0,20}|(?:` + nomeDeSenha + `)\b)` +
	`(?P<janela>(?:[^\n:=.,;"|\\<]|[.,;][^\s:="|.,;]|` + etiquetaDeLetra + `){0,30}?)(?:\\*"\s*,\s*\\*"(?:valor|value))?)` + sinal + valor)

// chaveAnotada acha token, PIN, chave e código de acesso. Eles valem como palavra inteira ou com número ou "_", contando a
// letra com acento: "polo passivo:", "Passé -" e "palavra-chave:" ficam. "Chaves" é também sobrenome.
var chaveAnotada = regexp.MustCompile(inicio + prefixo + `(?:(?:token|pass(?:code|key|phrase)?|p[iu][nk]|chave|(?:api|access|secret|client|license)[ _-]?(?:key|secret)|secret|c[óo]d(?:igo|\.)?[ \t]+de[ \t]+(?:acesso|verifica[çc][ãa]o|seguran[çc]a))` +
	`(?:[\d_]\w{0,20})?(?P<janela>(?:[ \t]+d[oae])?[ \t]+[\wÀ-ú.-]{1,20})?|chaves))` + sinal + valor)

// loginESenha tira os dois valores de "login / senha: usuário / senha"; a senhaAnotada, sozinha, tiraria só o usuário.
var loginESenha = regexp.MustCompile(inicio + `(?:login|usu[áa]rio|user|acesso|cpf|e-?mail)\s*(?:/|e)\s*senha(?P<janela>\b[^\n:=]{0,60}?))` +
	sinal + `(?P<etiqueta>)[^\s/]+\s*/\s*(?P<valor>` + ateAspa + `)`)

// senhaGov acha a anotação "gov.br: <cpf> / <senha>": o CPF fica, o acervo busca por ele. O "[" de fora poupa a Marca.
var senhaGov = regexp.MustCompile(`(?i)(\bgov\.?br\s*[:=–-]\s*)([^\s/"]+)(\s*/\s*)([^\s\["\\]` + ateAspa + `)`)

var (
	// vazio é o que se escreve depois de "senha:" quando ela não está ali.
	vazio = regexp.MustCompile(`(?i)^(?:n[ãa]o|sem|nenhuma?|null|true|false|ok|sim|pendente|aguard\w*|solicit\w*|pedi\w*|pegar|perguntar|` +
		`inform\w*|verificar|conferir|confirmar|buscar|entrar|entre|acess(?:ar|e)|cli(?:car|que)|abr(?:ir|a)|tocar|toque|ligar|ligue|baixar|baixe|digit(?:ar|e)|` +
		`escolher|escolha|us(?:ar|e)|segu(?:ir|e)|envi(?:ar|e)|mand(?:ar|e)|trocar|redefinir|recuperar|gerar|criar|levar|fazer|fa[çc]a|cliente|el[ae]|[aeo]s?|ou|d[aeo]s?|com|para|por|ver|em|n[ao]|uma?|qual|que|se)$`)
	comAcento = regexp.MustCompile(`[À-ÖØ-öø-ÿ]`)
	// outraCoisa na janela quer dizer que o ":" já não é da senha ("senha pelo banco: Caixa", "senha e prazo: hoje").
	outraCoisa = regexp.MustCompile(`(?i)^\s+e\s|(?:^|\s)(?:pel[oa]s?|aos?|para|pra|com|por|que|foi|est[áa])\s`)
	// numeroComum é data, hora, CPF, processo, telefone ou quantidade.
	numeroComum = regexp.MustCompile(`^(?:\d{1,3}|\d{1,2}/\d{2,4}|\d{1,2}/\d{1,2}(?:/\d{2,4})?|\d{1,2}[h:]\d{0,2}(?:min)?|\d{3}\.\d{3}\.\d{3}-\d{2}|` +
		`\d{7}-\d{2}\.\S*|\d{4,5}-\d{4})$`)
	ano = regexp.MustCompile(`^(?:19|20)\d\d$`)
	// senhaDeFila é a do guichê, que não abre nada.
	senhaDeFila = regexp.MustCompile(`(?i)^\s+(?:d[aeo]\s+)?(?:atendimento|guich[êe]|fila|chamada|painel|retirada|espera|triagem)`)
	fimDeLinha  = regexp.MustCompile(`(?i)\n|` + blocoHTML)
	// sistemaEResto é o nome do sistema no lugar do valor: em "Senhas: Meu INSS abc2030", a senha vem depois dele.
	sistemaEResto = regexp.MustCompile(`(?i)^(?:` + sistemas + `)[ \t:–-]+[^\s:–-]`)
	etiqueta      = regexp.MustCompile(`(?i)` + etiquetaHTML)
)

// NomeDeCredencial diz se o nome de um campo anuncia um segredo ("Senha do INSS", "Token"): aí o valor inteiro é dele.
func NomeDeCredencial(nome string) bool {
	sonda := nome + ": abc123"
	return trocarAnotados(senhaAnotada, sonda, true) != sonda || trocarAnotados(chaveAnotada, sonda, false) != sonda
}

// DizQueFalta diz se o que está escrito no campo da senha é só a notícia dela ("Sim", "Pendente desde maio").
func DizQueFalta(valor string) bool {
	ps := strings.Fields(valor)
	return len(ps) == 0 || vazio.MatchString(strings.Trim(ps[0], pontas+","))
}

// trocarAnotados troca o valor de cada achado de re. Se ele não vale como senha, a busca continua logo depois do rótulo: a
// janela ou o próprio valor pode trazer o rótulo certo ("falta a senha e a senha do INSS: x").
func trocarAnotados(re *regexp.Regexp, texto string, senha bool) string {
	var b strings.Builder
	for {
		m := re.FindStringSubmatchIndex(texto)
		if m == nil {
			return b.String() + texto
		}
		grupo := func(nome string) string {
			if i := 2 * re.SubexpIndex(nome); m[i] >= 0 {
				return texto[m[i]:m[i+1]]
			}
			return ""
		}
		separador, etiquetas := grupo("separador"), grupo("etiqueta")
		outraLinha := strings.ContainsAny(separador, "\n\\") || fimDeLinha.MatchString(etiquetas)
		if sistemaEResto.MatchString(texto[m[2*re.SubexpIndex("valor")]:]) || !vale(senha, grupo("janela"), separador, grupo("valor"), outraLinha && temResto(texto[m[1]:])) {
			de := m[2*re.SubexpIndex("janela")]
			if de < 0 {
				de = m[2*re.SubexpIndex("valor")]
			}
			b.WriteString(texto[:de])
			texto = texto[de:]
			continue
		}
		for _, parte := range []string{texto[:m[0]], grupo("antes"), separar(separador), etiquetas, Marca} {
			b.WriteString(parte)
		}
		texto = texto[m[1]:]
	}
}

// temResto diz se a linha tem mais texto depois do valor.
func temResto(depois string) bool {
	if i := fimDeLinha.FindStringIndex(depois); i != nil {
		depois = depois[:i[0]]
	}
	return strings.Trim(etiqueta.ReplaceAllString(depois, ""), pontas+" \t\r|`") != ""
}

// separar deixa um só jeito de separar o rótulo da Marca; o do JSON fica como está.
func separar(separador string) string {
	if strings.Contains(separador, `"`) {
		return strings.TrimSpace(separador)
	}
	return ": "
}

// vale diz se o valor anotado é uma senha. Depois de "senha:" serve qualquer palavra, menos a que diz que ela não está
// ali; depois de hífen, de "chave:", de outro assunto ou na linha de baixo com mais texto, só a que tem cara de senha.
func vale(senha bool, janela, separador, valor string, solto bool) bool {
	hifen := !strings.ContainsAny(separador, ":=")
	v := strings.Trim(valor, pontas+"()[],;'`")
	if naoEhValor(valor, v) || janela != "" && numeroComum.MatchString(v) || hifen && ano.MatchString(v) ||
		strings.EqualFold(strings.TrimSpace(janela), "pix") || senhaDeFila.MatchString(janela) {
		return false
	}
	if !senha || hifen || outraCoisa.MatchString(janela) || solto {
		r := rastro{classe: doToken, ligado: true}
		if senha {
			r.classe = daSenha
		}
		return r.guarda(v)
	}
	return true
}

// naoEhValor reconhece, no lugar da senha, a palavra que diz que ela falta, o link, a palavra com acento e outro rótulo:
// em "wifi: senha X", trocar "senha" esconderia do resto da busca de quem é o X.
func naoEhValor(valor, v string) bool {
	if v == "" || v == strings.Trim(Marca, "[]") || vazio.MatchString(v) || endereco.MatchString(v) || rotulo.MatchString(v) || strings.HasPrefix(valor, "//") {
		return true
	}
	return !strings.ContainsAny(v, digitos) && (comAcento.MatchString(v) || strings.HasSuffix(valor, ":"))
}
