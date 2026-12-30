package segredo

import (
	"regexp"
	"strings"
)

// Os padrões abaixo têm os mesmos grupos: antes (o que fica), janela (palavras entre o rótulo e o separador), separador e
// valor. O valor para na aspa e no "\n" escapado do JSON, senão levaria o campo seguinte; a marca solta no meio ("- x", a
// cerca do bloco de código) sai junto com ele.
const (
	inicio = `(?i)(?P<antes>(?:^|[^\wÀ-ÿ-])`
	valor  = `(?:[^\s\wÀ-ú]+\s+)*(?:\\?")?(?P<valor>(?:[^\s"\\]|\\[^\snrt"])+)`
	// sinal é o ":" ou "=", ou o hífen com espaço ao lado: "e-mail" e "Wi-Fi" não separam rótulo de valor.
	sinal = `(?P<separador>[ \t]*"?[ \t]*[:=]\s*|[ \t]+[–-]\s*|[–-]\s+)`
)

// senhaAnotada acha "senha: valor", "Senha do INSS = valor" e "senha do gov - valor". No JSON, também o rótulo num campo
// com o valor no campo ao lado ("campo":"Senha GOV","valor":"x").
var senhaAnotada = regexp.MustCompile(inicio + `(?:(?:senha|password)[\wÀ-ú]{0,20}|passwd|pwd)` +
	`(?P<janela>(?:[^\n:=.,;"]|[.,;][^\s:="]){0,30}?)(?:"\s*,\s*"(?:valor|value))?)` + sinal + valor)

// chaveAnotada acha token, PIN, chave e código de acesso. Eles valem como palavra inteira ou com número ou "_", contando a
// letra com acento: "polo passivo:", "Passé -" e "palavra-chave:" ficam. "Chaves" é também sobrenome.
var chaveAnotada = regexp.MustCompile(inicio + `(?:(?:token|pass(?:code|key|phrase)?|pin|chave|c[óo]digo de (?:acesso|verifica[çc][ãa]o|seguran[çc]a))` +
	`(?:[\d_]\w{0,20})?(?P<janela>(?:[ \t]+d[oae])?[ \t]+[\wÀ-ú.-]{1,20})?|chaves))` + sinal + valor)

// loginESenha tira os dois valores de "login / senha: usuário / senha"; a senhaAnotada, sozinha, tiraria só o usuário.
var loginESenha = regexp.MustCompile(inicio + `(?:login|usu[áa]rio|user|acesso|cpf|e-?mail)\s*(?:/|e)\s*senha(?P<janela>\b[^\n:=]{0,60}?))` +
	sinal + `[^\s/]+\s*/\s*(?P<valor>\S+)`)

// senhaGov acha a anotação "gov.br: <cpf> / <senha>": o CPF fica, o acervo busca por ele. O "[" de fora poupa a Marca.
var senhaGov = regexp.MustCompile(`(?i)(\bgov\.?br\s*[:=–-]\s*[^\s/]+\s*/\s*)[^\s\[]\S*`)

var (
	// vazio é o que se escreve depois de "senha:" quando ela não está ali.
	vazio = regexp.MustCompile(`(?i)^(?:n[ãa]o|sem|nenhuma?|null|true|false|ok|sim|pendente|aguard\w*|solicit\w*|pedi\w*|pegar|perguntar|` +
		`inform\w*|verificar|conferir|confirmar|buscar|cliente|el[ae]|[aeo]s?|ou|d[aeo]s?|com|para|por|ver|em|n[ao]|uma?|qual|que|se)$`)
	comAcento = regexp.MustCompile(`[À-ÖØ-öø-ÿ]`)
	// outraCoisa na janela quer dizer que o ":" já não é da senha ("senha pelo banco: Caixa", "senha e prazo: hoje").
	outraCoisa = regexp.MustCompile(`(?i)^\s+e\s|(?:^|\s)(?:pel[oa]s?|aos?|para|pra|com|por|que|foi|est[áa])\s`)
	// numeroComum é data, hora, CPF, processo, telefone ou quantidade.
	numeroComum = regexp.MustCompile(`^(?:\d{1,3}|\d{1,2}/\d{2,4}|\d{1,2}/\d{1,2}(?:/\d{2,4})?|\d{1,2}[h:]\d{0,2}(?:min)?|\d{3}\.\d{3}\.\d{3}-\d{2}|` +
		`\d{7}-\d{2}\.\S*|\d{4,5}-\d{4})$`)
	ano = regexp.MustCompile(`^(?:19|20)\d\d$`)
)

// Trocar põe a Marca no lugar de toda senha, chave e token do texto; é idempotente.
func Trocar(texto string) string {
	texto = trocarAnotados(loginESenha, TrocarChaves(texto), true)
	texto = trocarAnotados(senhaAnotada, texto, true)
	texto = trocarAnotados(chaveAnotada, texto, false)
	return trocarSoltos(trocarDoLogin(senhaGov.ReplaceAllString(texto, "${1}"+Marca)))
}

// NomeDeCredencial diz se o nome de um campo anuncia um segredo ("Senha do INSS", "Token"): aí o valor inteiro é dele.
func NomeDeCredencial(nome string) bool {
	sonda := nome + ": abc123"
	return trocarAnotados(senhaAnotada, sonda, true) != sonda || trocarAnotados(chaveAnotada, sonda, false) != sonda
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
		resto, _, _ := strings.Cut(texto[m[1]:], "\n")
		if !vale(senha, grupo("janela"), grupo("separador"), grupo("valor"), strings.Trim(resto, pontas+" \t\r|`")) {
			de := m[2*re.SubexpIndex("janela")]
			if de < 0 {
				de = m[2*re.SubexpIndex("valor")]
			}
			b.WriteString(texto[:de])
			texto = texto[de:]
			continue
		}
		for _, parte := range []string{texto[:m[0]], grupo("antes"), separar(grupo("separador")), Marca} {
			b.WriteString(parte)
		}
		texto = texto[m[1]:]
	}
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
func vale(senha bool, janela, separador, valor, resto string) bool {
	hifen := !strings.ContainsAny(separador, ":=")
	v := strings.Trim(valor, pontas+`()[],;'`)
	if naoEhValor(valor, v) || janela != "" && numeroComum.MatchString(v) || hifen && ano.MatchString(v) ||
		strings.EqualFold(strings.TrimSpace(janela), "pix") {
		return false
	}
	if !senha || hifen || outraCoisa.MatchString(janela) || resto != "" && strings.Contains(separador, "\n") {
		return (&rastro{aberto: true, ligado: true, senha: senha}).guarda(v)
	}
	return true
}

// naoEhValor reconhece, no lugar da senha, a palavra que diz que ela falta, o link, a palavra com acento e outro rótulo.
func naoEhValor(valor, v string) bool {
	if v == "" || vazio.MatchString(v) || endereco.MatchString(v) || strings.HasPrefix(valor, "//") {
		return true
	}
	return !strings.ContainsAny(v, digitos) && (comAcento.MatchString(v) || strings.HasSuffix(valor, ":"))
}
