package registros

import (
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
)

// intencao é o que o fallback tira do texto que o modelo escreveu sem chamar responder: só o que foi pedido, nunca
// fato (decisão 036, condição 1). O estado de cada campo continua vindo da evidência.
type intencao struct {
	campos       []string // chaves de Item.Campos do vocabulário, na ordem em que aparecem
	inexistentes []string // nomes fora do vocabulário que o modelo disse não existir, ainda não provados
	acervo       bool
}

var (
	negacoes      = []string{"nao", "sem", "nenhum", "nenhuma"}
	fimDeNome     = []string{"nao", "nem", "e", "nos", "no", "na", "nas", "existe", "existem", "esta", "consta"}
	artigosDeNome = []string{"o", "a", "de", "do", "da", "chamado"}
)

const (
	maxPalavrasNome = 4
	janelaNegacao   = 4
)

// intencaoDe lê, frase a frase, os campos do vocabulário citados numa frase de negação, os nomes que o modelo disse
// não existir ("campo X não existe", "o registro não traz X") e a menção ao acervo. Sem expressão regular: tokens.
func intencaoDe(texto string) intencao {
	var in intencao
	for _, frase := range strings.FieldsFunc(normalizar(texto), func(r rune) bool { return strings.ContainsRune(".!?\n:;", r) }) {
		ts := tokensDe(frase)
		in.acervo = in.acervo || slices.Contains(ts, "acervo") || slices.Contains(ts, "documento") || slices.Contains(ts, "documentos")
		if nome := nomeInexistente(ts); nome != "" {
			if _, ok := chaveDoCampo(nome); !ok {
				in.inexistentes = juntar(in.inexistentes, []string{nome})
			}
			continue // o nome inexistente pode conter palavra do vocabulário ("valor da causa"): não é pedido do campo
		}
		for k, t := range ts {
			if slices.Contains(negacoes, t) { // só o campo logo depois da negação: "sem prazo", "não tem responsável"
				in.campos = juntar(in.campos, camposCitados(ts[k+1:min(len(ts), k+1+janelaNegacao)]))
			}
		}
	}
	return in
}

func tokensDe(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// nomeInexistente acha "campo <nome> não existe" e "registro não traz <nome>"; nome vazio quando nenhum dos dois.
func nomeInexistente(ts []string) string {
	for i, t := range ts {
		switch {
		case t == "campo" && contemSeq(ts[i+1:], []string{"nao", "existe"}):
			return nomeAte(ts[i+1:])
		case t == "registro" && i+2 < len(ts) && ts[i+1] == "nao" && ts[i+2] == "traz":
			return nomeAte(ts[i+3:])
		}
	}
	return ""
}

// nomeAte junta as palavras até a primeira que fecha o nome; nome longo demais não é nome de campo.
func nomeAte(ts []string) string {
	for len(ts) > 0 && slices.Contains(artigosDeNome, ts[0]) {
		ts = ts[1:]
	}
	fim := slices.IndexFunc(ts, func(t string) bool { return slices.Contains(fimDeNome, t) })
	if fim < 0 {
		fim = len(ts)
	}
	if fim == 0 || fim > maxPalavrasNome {
		return ""
	}
	return strings.Join(ts[:fim], " ")
}

func contemSeq(ts, seq []string) bool {
	for i := 0; i+len(seq) <= len(ts); i++ {
		if slices.Equal(ts[i:i+len(seq)], seq) {
			return true
		}
	}
	return false
}

// camposCitados são as chaves do vocabulário cujo nome (chave, singular ou plural) aparece nos tokens.
func camposCitados(ts []string) []string {
	var out []string
	for i := range ts {
		for n := min(maxPalavrasNome, len(ts)-i); n >= 1; n-- {
			if k, ok := chaveDoCampo(strings.Join(ts[i:i+n], " ")); ok {
				out = juntar(out, []string{k})
				break
			}
		}
	}
	return out
}

// chaveDoCampo diz se o nome normalizado é do vocabulário (campo, dimensão, ID ou título) e devolve a chave de
// Item.Campos dele; dimensão sem campo de mesmo nome, ID e título voltam com chave vazia.
func chaveDoCampo(nome string) (string, bool) {
	if slices.ContainsFunc(camposDoItem, func(c string) bool { return normalizar(c) == nome }) {
		return "", true
	}
	for k, n := range camposRegistros {
		if nomeIgual(k, n, nome) {
			return k, true
		}
	}
	for k, n := range dimensoesRegistros {
		if nomeIgual(k, n, nome) {
			for kc, nc := range camposRegistros {
				if nc == n {
					return kc, true
				}
			}
			return "", true
		}
	}
	return "", false
}

func nomeIgual(chave string, n fatos.Nome, nome string) bool {
	return normalizar(chave) == nome || normalizar(n.Singular) == nome || normalizar(n.Plural) == nome
}

// provarInexistentes: um nome que o modelo disse não existir só vira campo inexistente com um registro devolvido a
// que ele se refira (o único devolvido, ou o citado pelo ID) e sem aparecer em título nenhum (título é dado da origem
// e pode ser injeção). Marca o estado no item e a lacuna na evidência; devolve os nomes provados.
func provarInexistentes(evs []fatos.Evidencia, nomes []string, texto string) []string {
	ts := tokensDe(normalizar(texto))
	var provados []string
	for _, bruto := range nomes {
		nome := ecoado(bruto, "pedido")
		i, j := registroCitado(evs, ts)
		if i < 0 || emTitulo(evs, bruto) {
			continue
		}
		it := &evs[i].Itens[j]
		it.Campos = maps.Clone(it.Campos) // o mapa pode ser o mesmo de outra evidência: não mexer no de lá
		if it.Campos == nil {
			it.Campos = map[string]fatos.Campo{}
		}
		it.Campos[nome] = fatos.Campo{Estado: fatos.EstadoInexistente}
		evs[i].Lacunas = append(slices.Clone(evs[i].Lacunas), fatos.Lacuna{Classe: fatos.LacunaCampoInexistente, Campo: nome, ID: it.ID})
		provados = append(provados, nome)
	}
	return provados
}

// registroCitado acha o item a que o texto se refere entre as evidências com resultado: o citado pelo ID ou, sem ID
// citado, o único item devolvido no turno. (-1, -1) quando não há como saber.
func registroCitado(evs []fatos.Evidencia, ts []string) (int, int) {
	ei, ej, itens := -1, -1, 0
	for i, e := range evs {
		if e.Recusa != nil || e.Tipo != fatos.TipoLista {
			continue
		}
		for j, it := range e.Itens {
			if slices.Contains(ts, normalizar(it.ID)) {
				return i, j
			}
			ei, ej, itens = i, j, itens+1
		}
	}
	if itens != 1 {
		return -1, -1
	}
	return ei, ej
}

// emTitulo: o nome aparece no título de algum item devolvido; o texto do modelo pode só estar repetindo o título.
func emTitulo(evs []fatos.Evidencia, nome string) bool {
	return slices.ContainsFunc(evs, func(e fatos.Evidencia) bool {
		return slices.ContainsFunc(e.Itens, func(it fatos.Item) bool {
			return it.Titulo != nil && contemSeq(tokensDe(normalizar(*it.Titulo)), strings.Fields(nome))
		})
	})
}

// aplicarIntencao prepara o fallback: prova os campos inexistentes e devolve os campos pedidos para o Formatar e se
// o aviso do acervo entra.
func aplicarIntencao(evs []fatos.Evidencia, texto string) ([]string, bool) {
	in := intencaoDe(texto)
	provados := provarInexistentes(evs, in.inexistentes, texto)
	return juntar(in.campos, provados), in.acervo || len(provados) > 0
}
