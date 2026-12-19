package conhecimento

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// maxIDs limita quantos IDs de uma pergunta viram busca literal.
const maxIDs = 5

// palavraASCII separa a pergunta em blocos de letras e dígitos: a URL app.clickup.com/t/<id> já solta o ID.
var palavraASCII = regexp.MustCompile(`[0-9A-Za-z]+`)

// IDsDoClickUp devolve os termos da pergunta no formato de ID de tarefa do ClickUp (spec 091, item 1): 7 a 12
// letras minúsculas e dígitos, com ao menos uma letra e um dígito, sem repetir.
func IDsDoClickUp(pergunta string) []string {
	var ids []string
	for _, p := range palavraASCII.FindAllString(pergunta, -1) {
		if len(ids) == maxIDs {
			break
		}
		if ehIDDoClickUp(p) && !slices.Contains(ids, p) {
			ids = append(ids, p)
		}
	}
	return ids
}

func ehIDDoClickUp(p string) bool {
	if len(p) < 7 || len(p) > 12 || strings.ToLower(p) != p {
		return false
	}
	return strings.IndexFunc(p, unicode.IsDigit) >= 0 && strings.IndexFunc(p, unicode.IsLetter) >= 0
}

// padroesILIKE monta os padrões da BuscarTrechosLiteral; o ID só tem [0-9a-z], então não há % nem _ a escapar.
func padroesILIKE(ids []string) []string {
	ps := make([]string, len(ids))
	for i, id := range ids {
		ps[i] = "%" + id + "%"
	}
	return ps
}

// comMencoes põe no topo, com nota 1 e sem limiar, os trechos que citam o termo com formato de ID (marcados como
// menção); o resto da híbrida segue depois, sem repetir conteúdo (chaveDeConteudo), até o limite. A melhor nota passa
// a 1 quando houve menção, como antes da busca exata por ID.
func comMencoes(mencoes []Trecho, r Resultado, limite int) Resultado {
	if len(mencoes) == 0 {
		return r
	}
	todos := append(append(make([]Trecho, 0, len(mencoes)+len(r.Itens)), mencoes...), r.Itens...)
	r.Itens = semRepetir(todos)
	r.Itens = r.Itens[:min(len(r.Itens), limite)]
	um := 1.0
	r.MelhorNota = &um
	return r
}
