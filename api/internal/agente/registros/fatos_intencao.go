package registros

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
)

// intencao é o que o fallback tira do texto que o modelo escreveu sem chamar responder: só o que foi pedido, nunca
// fato (decisão 036, condição 1). O estado de cada campo continua vindo da evidência.
type intencao struct {
	campos       []string // chaves de Item.Campos do vocabulário, na ordem em que aparecem
	inexistentes []string // nomes fora do vocabulário que o modelo disse não existir: só ligam o aviso do acervo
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

// emTitulo: o nome aparece no título de algum item devolvido; o texto do modelo pode só estar repetindo o título.
func emTitulo(evs []fatos.Evidencia, nome string) bool {
	return slices.ContainsFunc(evs, func(e fatos.Evidencia) bool {
		return slices.ContainsFunc(e.Itens, func(it fatos.Item) bool {
			return it.Titulo != nil && contemSeq(tokensDe(normalizar(*it.Titulo)), strings.Fields(nome))
		})
	})
}

// aplicarIntencao prepara o fallback: devolve os campos pedidos para o Formatar e se o aviso do acervo entra. O texto
// do modelo nunca cria lacuna nem estado (decisão 036, condição 1): o nome fora do vocabulário que ele disse não
// existir só liga o aviso, e a frase de campo inexistente sai apenas do que o módulo declarou na evidência. Nome que
// está num título não liga nada: o modelo pode estar só repetindo o título, que é dado da origem e pode ser injeção.
func aplicarIntencao(evs []fatos.Evidencia, texto string) ([]string, bool) {
	in := intencaoDe(texto)
	semTitulo := slices.ContainsFunc(in.inexistentes, func(n string) bool { return !emTitulo(evs, n) })
	return in.campos, in.acervo || semTitulo
}

// semRecorte: no fallback com o modelo remetendo ao acervo (o registro não tem o recorte pedido), a contagem ou a
// lista sem nenhum filtro nem agrupamento não responde ao recorte e não é mostrada (45#41: o total geral saía como
// resposta a "quantas tratam de auxílio-doença?").
func semRecorte(evs []fatos.Evidencia) []fatos.Evidencia {
	return slices.DeleteFunc(slices.Clone(evs), func(e fatos.Evidencia) bool {
		return e.Recusa == nil && (e.Tipo == fatos.TipoContagem || e.Tipo == fatos.TipoLista) && len(e.Filtros) == 0 && e.Agrupamento == ""
	})
}

// intencao: sem responder, ou com responder sem campos, o texto do modelo (o livre ou o da interpretação crua, que
// LerResposta descarta ao reprovar) diz só o que foi pedido; os fatos saem das evidências (fatos_intencao.go).
func (t *turnoFatos) intencao(resp *fatos.Resposta, entrada []byte, livre string) ([]string, bool) {
	if resp != nil && len(resp.Campos) > 0 {
		return nil, false
	}
	if resp != nil {
		var cru struct {
			Interpretacao struct {
				Texto string `json:"texto"`
			} `json:"interpretacao"`
		}
		_ = json.Unmarshal(entrada, &cru) // entrada já validada por LerResposta; falha só deixa a intenção vazia
		livre = cru.Interpretacao.Texto
	}
	return aplicarIntencao(t.evs, livre)
}
