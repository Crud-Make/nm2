package fatos

import "strings"

// Frases fixas de ausência do CACO (mesmo texto, letra por letra, de registros/ausencia.go, que passa a apontar para
// estas): o avaliador e a equipe as reconhecem, e o núcleo as escreve com a entidade e a origem do domínio.
const (
	PrefixoCampoInexistente = PrefixoSemInformacao + "o campo "
	FraseAcervo             = "Se esse dado estiver em algum documento, você pode perguntar ao acervo; não sei se ele está lá."
)

// FraseCampoInexistente diz que o campo não existe nos registros do domínio; origem é "do ClickUp" ou vazia.
func FraseCampoInexistente(campo, origem string) string {
	if origem != "" {
		origem = " " + origem
	}
	return PrefixoCampoInexistente + campo + " não existe nos registros" + origem + "."
}

// FraseCampoVazio diz que o registro existe, mas o campo está vazio. registro é "a tarefa c01"; campo, "prioridade" ou
// "o campo prioridade".
func FraseCampoVazio(registro, campo string) string {
	return PrefixoSemInformacao + registro + " não tem " + campo + " preenchido no registro."
}

// FraseNaoLocalizado vale para o registro inexistente e para o que a pessoa não vê: a frase não revela existência.
func FraseNaoLocalizado(registro string, feminino bool) string {
	loc := "localizado"
	if feminino {
		loc = "localizada"
	}
	return PrefixoSemInformacao + registro + " não foi " + loc + " nos registros que você pode ver."
}

// fechar põe as notas e o nome curto da base no fim da frase fixa, entre parênteses, como o caminho antigo:
// "... no registro (lista vazia, base atual)." Toda ausência diz onde se procurou.
func (f *formatador) fechar(frase string, notas ...string) string {
	if f.e.Base != "" {
		notas = append(notas, nomeBase(f.v, f.e.Base))
	}
	if len(notas) == 0 {
		return frase
	}
	return strings.TrimSuffix(frase, ".") + " (" + strings.Join(notas, ", ") + ")."
}

// nomeBase é o nome curto da base, do vocabulário; sem ele, "base <chave>", nunca omitida.
func nomeBase(v Vocabulario, chave string) string {
	if n := v.NomesBase[chave]; n != "" {
		return limpo(n, maxValor)
	}
	return "base " + limpo(chave, maxValor)
}
