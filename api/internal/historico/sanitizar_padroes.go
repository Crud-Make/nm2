package historico

import "regexp"

// palavra é a lista de nomes de credencial nos textos; o \b de fora evita "passa", "opinião" e afins.
const palavra = `(?:senhas?|password|passwd|pwd|pw|pass|pin|tokens?|secret|segredo|api[-_ ]?key|apikey|key|chaves?|` +
	`credenciais|credencial|credentials?|login|2fa|otp|auth|authorization)`

// troca é um padrão de credencial e o texto que fica no lugar.
type troca struct {
	re   *regexp.Regexp
	troc string
}

// gatilho são os nomes de credencial que aceitam palavras entre eles e o valor ("a senha do certificado fica X").
const gatilho = `(?:senhas?|password|passwd|pass|pin|tokens?|chaves?|secret|segredo)`

// chavesServico vêm antes da máscara do acervo, cujo "chave ... - valor" partiria a chave no hífen ("AIzaSyD-...").
var chavesServico = []troca{
	{regexp.MustCompile(`(?s)-----BEGIN[A-Z ]*PRIVATE KEY-----.*?(?:-----END[A-Z ]*PRIVATE KEY-----|\z)`), removida},
	{regexp.MustCompile(`eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*`), removida},
	{regexp.MustCompile(`(?i)\b(Bearer)\s+[^\s\[]+`), "$1 " + removida},
	{regexp.MustCompile(`(?i)\b(Basic)\s+[A-Za-z0-9+/=]{8,}`), "$1 " + removida},
	{regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}`), removida},
	{regexp.MustCompile(`\b[spr]k_(?:live|test)_[A-Za-z0-9]+`), removida},
	{regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]+`), removida},
	{regexp.MustCompile(`(?:AKIA|ASIA)[0-9A-Z]{16}`), removida},
	{regexp.MustCompile(`\b(?:gh[pousr]_|github_pat_)[A-Za-z0-9_]{10,}`), removida},
	{regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`), removida},
	{regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}`), removida},
}

// padroes completam a máscara do acervo (conhecimento.MascararCredenciais) com o que aparece no ClickUp, em link e em
// metadado. A ordem conta: frase-senha e código partido antes das palavras soltas.
var padroes = []troca{
	{regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.-]*://)[^\s/:@\[]+:[^\s/@]+@`), "${1}" + removida + "@"},
	{regexp.MustCompile(`(?i)([?&;][\w.-]*(?:secret|token|key|sig|signature|senha|password|pass|pwd|auth|code|credential)[\w.-]*)=[^&\s#\[]+`), "$1=" + removida},
	{regexp.MustCompile(`(?i)\b(token|key|senha|api_key|apikey|access_token|password)=[^\s&\[]+`), "$1=" + removida},
	// frase-senha leva o resto da linha; código 2FA/OTP leva os grupos de dígitos ("123 456")
	{regexp.MustCompile(`(?i)\b(pass[ \t]*phrase|frase[- ]senha|frase secreta)[ \t]*[:=：][^\n]*`), "$1: " + removida},
	{regexp.MustCompile(`(?i)\b(2fa|otp|totp|mfa|pin|c[oó]digo de (?:verifica[cç][aã]o|seguran[cç]a|acesso))[ \t]*[:=：]?[ \t]*` +
		`\d{1,4}(?:[ .-]\d{1,4})+\b`), "$1: " + removida},
	// "a senha do certificado digital fica valor": até 4 palavras entre o nome e o verbo, valor com dígito ou símbolo
	{regexp.MustCompile(`(?i)\b(` + gatilho + `(?:[ \t]+[^\s:=：\[]{1,20}){1,4}?[ \t]+(?:fica|ficou|é|eh|era|foi|será|sera|is))` +
		`[ \t]+[^\s\[:：=]*[0-9@#$%&*!?+/_\-][^\s\[]*`), "$1 " + removida},
	// "senha: valor", "credenciais do INSS: joao | valor", "senha：valor": com separador, o valor (e o par) sai inteiro
	{regexp.MustCompile(`(?i)\b(` + palavra + `(?:\s+(?:d[oa]s?|de)\s+[\wÀ-ú.]{1,20})?)\s*[:=：]\s*[^\s\[]\S*(?:\s*[/|]\s*[^\s\[]\S*)?`), "$1: " + removida},
	// "a senha é valor", "PIN 1234": sem separador, só o valor com dígito ou símbolo ("senha incorreta" fica, vai à revisão)
	{regexp.MustCompile(`(?i)\b(` + palavra + `(?:\s+(?:é|eh|e|is|era|foi))?)\s+[^\s\[:：=]*[0-9@#$%&*!?+/_\-][^\s\[]*`), "$1 " + removida},
}

// palavraSensivel acha o nome de uma credencial sem valor reconhecido: o registro vai para a revisão do admin.
var palavraSensivel = regexp.MustCompile(`(?i)\b` + palavra + `\b`)

// hexLongo é um token ou hash hexadecimal de 32 caracteres ou mais, que fica abaixo do corte de entropia.
var hexLongo = regexp.MustCompile(`^[0-9A-Fa-f]{32,}$`)

// candidatoSegredo é uma palavra longa só de caracteres de chave (sem ponto nem dois-pontos: link e e-mail não entram).
var candidatoSegredo = regexp.MustCompile(`[A-Za-z0-9+/=_-]{32,}`)

// idSeguro é o formato de um ID do ClickUp (nativo ou personalizado): letras, dígitos, hífen e sublinhado.
var idSeguro = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// nomeSimples é um nome de chave só de letras e separadores: "senha" ou "token_api" ficam legíveis no caminho.
var nomeSimples = regexp.MustCompile(`^[\p{L}_ -]{1,40}$`)
