package segredo

import (
	"regexp"
	"slices"
	"strings"
)

// espacos põe o espaço comum no lugar do que vem colado do WhatsApp, do navegador e do editor do ClickUp (o que não quebra
// linha e o de largura zero), e o fim de linha do Windows: com eles o rótulo encosta no valor.
var espacos = strings.NewReplacer("\r\n", "\n", "\u00a0", " ", "\u202f", " ", "\u2007", " ", "\u200b", "", "\u2060", "", "\ufeff", "", `\u00a0`, " ")

// resto é o fim da senha que a máscara de quem exportou o texto deixou colado: "[CREDENCIAL_REMOVIDA — senha]*12".
var resto = regexp.MustCompile(`(\[CREDENCIAL_REMOVIDA[^\]\n]{1,20}\])[*@#$!%&_]*[\pL\d][^\s"'<>|,;)\]\\]*`)

// As pistas são pedaços, em minúsculas, de que cada etapa precisa: sem nenhum deles no texto, a expressão nem roda.
var (
	falaDeSenha  = []string{"senh", "seha", "snh", "sneh", "sehn", "senah", "semha", "passw", "pwd", "psw"}
	falaDeChave  = []string{"token", "pass", "pin", "puk", "chave", "key", "secret", "cód", "cod"}
	falaDeAcesso = []string{"gov", "inss", "pje", "projudi", "saj", "proc", "ctps", "fi", "fgts", "cac", "social", "anydesk", "teamviewer", "simples",
		"login", "acess", "rede", "usu", "user", "entr", "log", "conect", "digit", "desbloque", "destrav", "abr", "2fa", "otp", " s:", " sh:"}
	falaDoLogin = regexp.MustCompile(`@|\d-\d\d|(?:^|\s)[eé]h?\s|\s(?:era|ficou|foi)\s`)
)

// etapas são as trocas, na ordem em que uma prepara a outra.
var etapas = []struct {
	pistas []string
	troca  func(string) string
}{
	{nil, TrocarChaves},
	{slices.Concat(falaDeSenha, falaDeChave, []string{"frase", "palavra", "resposta", "api", "credencia", "combina", "segredo", "cofre", "serial", "ativa"}), trocarGrupos},
	{[]string{`"value`, `"valor`}, trocarCampos},
	{slices.Concat(falaDeSenha, falaDeChave, []string{"acesso"}), trocarCSV},
	{falaDeSenha, func(t string) string { return trocarAnotados(senhaAnotada, trocarAnotados(loginESenha, t, true), true) }},
	{falaDeChave, func(t string) string { return trocarAnotados(chaveAnotada, t, false) }},
	{falaDeAcesso, trocarDoAcesso},
	{nil, trocarDoLogin},
	{[]string{"cód", "cod", "pin", "puk", "assinatura", "token"}, trocarCodigos},
	{nil, trocarSoltos},
	{falaDeSenha, trocarAntes},
	{[]string{"credencial_removida"}, func(t string) string { return resto.ReplaceAllString(t, "$1") }},
}

// Trocar põe a Marca no lugar de toda senha, chave e token do texto; é idempotente. Sem nada a trocar, o texto volta igual.
func Trocar(texto string) string {
	simples := espacos.Replace(texto)
	limpo := simples
	if strings.Contains(simples, `\`) {
		limpo = trocarNoJSON(simples)
	}
	minusculas := strings.ToLower(limpo)
	for _, e := range etapas {
		if e.pistas != nil && !tem(minusculas, e.pistas) {
			continue
		}
		if novo := e.troca(limpo); novo != limpo {
			limpo, minusculas = novo, strings.ToLower(novo)
		}
	}
	if limpo == simples {
		return texto
	}
	return limpo
}

// TrocarResposta é o Trocar do texto que responde a uma pergunta: quem responde "qual a senha?" costuma escrever só ela, e é a
// pergunta, na linha de cima, que diz o que aquilo é.
func TrocarResposta(pergunta, resposta string) string {
	feita := strings.TrimRight(strings.Join(strings.Fields(pergunta), " "), " ?:=.-") + "?"
	_, limpa, _ := strings.Cut(Trocar(feita+"\n"+resposta), "\n")
	return limpa
}

func tem(minusculas string, pistas []string) bool {
	return slices.ContainsFunc(pistas, func(p string) bool { return strings.Contains(minusculas, p) })
}
